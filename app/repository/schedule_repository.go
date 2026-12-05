package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"medicfo/app/model"
)

// to_char dipakai agar TIME kembali sebagai "HH:MM", bukan "HH:MM:SS".
const scheduleColumns = `
	id, doctor_id, day_of_week,
	to_char(start_time, 'HH24:MI'), to_char(end_time, 'HH24:MI'),
	quota, version, created_at`

type ScheduleRepository interface {
	Create(ctx context.Context, schedule model.Schedule) (model.Schedule, error)
	FindByID(ctx context.Context, id int64) (model.Schedule, error)
	List(ctx context.Context, doctorID *int64, dayOfWeek *int) ([]model.Schedule, error)
	Update(ctx context.Context, id int64, req model.UpdateScheduleRequest) (model.Schedule, error)
}

type schedulePostgresRepository struct {
	db DBTX
}

func NewScheduleRepository(db DBTX) ScheduleRepository {
	return &schedulePostgresRepository{db: db}
}

func scanSchedule(row pgx.Row) (model.Schedule, error) {
	var schedule model.Schedule
	err := row.Scan(
		&schedule.ID,
		&schedule.DoctorID,
		&schedule.DayOfWeek,
		&schedule.StartTime,
		&schedule.EndTime,
		&schedule.Quota,
		&schedule.Version,
		&schedule.CreatedAt,
	)
	return schedule, err
}

func (r *schedulePostgresRepository) Create(ctx context.Context, schedule model.Schedule) (model.Schedule, error) {
	created, err := scanSchedule(r.db.QueryRow(ctx, `
		INSERT INTO doctor_schedules
			(doctor_id, day_of_week, start_time, end_time, quota)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING `+scheduleColumns,
		schedule.DoctorID,
		schedule.DayOfWeek,
		schedule.StartTime,
		schedule.EndTime,
		schedule.Quota,
	))
	if err != nil {
		return model.Schedule{}, fmt.Errorf("menyimpan jadwal: %w", err)
	}
	return created, nil
}

func (r *schedulePostgresRepository) FindByID(ctx context.Context, id int64) (model.Schedule, error) {
	schedule, err := scanSchedule(r.db.QueryRow(ctx,
		`SELECT `+scheduleColumns+` FROM doctor_schedules WHERE id = $1`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return model.Schedule{}, ErrNotFound
	}
	if err != nil {
		return model.Schedule{}, fmt.Errorf("mencari jadwal: %w", err)
	}
	return schedule, nil
}

func (r *schedulePostgresRepository) List(ctx context.Context, doctorID *int64, dayOfWeek *int) ([]model.Schedule, error) {
	const query = `
		SELECT ` + scheduleColumns + `
		FROM doctor_schedules
		WHERE ($1::bigint IS NULL OR doctor_id = $1)
		  AND ($2::smallint IS NULL OR day_of_week = $2)
		ORDER BY doctor_id, day_of_week, start_time, id`

	rows, err := r.db.Query(ctx, query, doctorID, dayOfWeek)
	if err != nil {
		return nil, fmt.Errorf("mengambil jadwal: %w", err)
	}
	defer rows.Close()

	result := make([]model.Schedule, 0)
	for rows.Next() {
		var schedule model.Schedule
		if err := rows.Scan(
			&schedule.ID,
			&schedule.DoctorID,
			&schedule.DayOfWeek,
			&schedule.StartTime,
			&schedule.EndTime,
			&schedule.Quota,
			&schedule.Version,
			&schedule.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("membaca jadwal: %w", err)
		}
		result = append(result, schedule)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterasi jadwal: %w", err)
	}
	return result, nil
}

func (r *schedulePostgresRepository) Update(ctx context.Context, id int64, req model.UpdateScheduleRequest) (model.Schedule, error) {
	updated, err := scanSchedule(r.db.QueryRow(ctx, `
		UPDATE doctor_schedules
		SET day_of_week = $2,
			start_time = $3,
			end_time = $4,
			quota = $5,
			version = version + 1
		WHERE id = $1
		  AND version = $6
		  AND NOT EXISTS (
		      SELECT 1 FROM schedule_counters c
		      WHERE c.schedule_id = doctor_schedules.id
		        AND c.booked_count > $5
		  )
		RETURNING `+scheduleColumns,
		id, req.DayOfWeek, req.StartTime, req.EndTime, req.Quota, req.Version,
	))
	if err == nil {
		return updated, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return model.Schedule{}, fmt.Errorf("mengubah jadwal: %w", err)
	}

	current, findErr := r.FindByID(ctx, id)
	if errors.Is(findErr, ErrNotFound) {
		return model.Schedule{}, ErrNotFound
	}
	if findErr != nil {
		return model.Schedule{}, findErr
	}
	if current.Version != req.Version {
		return model.Schedule{}, ErrVersionConflict
	}
	return model.Schedule{}, ErrQuotaExceeded
}
