package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"medicfo/app/model"
)

// to_char dipakai agar DATE kembali sebagai "YYYY-MM-DD".
const appointmentColumns = `
	id, patient_id, schedule_id, to_char(appointment_date, 'YYYY-MM-DD'),
	queue_number, status, created_at`

const (
	listPatientLimit  = 100
	listScheduleLimit = 200
)

type AppointmentRepository interface {
	WithTx(tx DBTX) AppointmentRepository
	// NextQueueNumber mengembalikan nomor antrean berikutnya untuk jadwal dan tanggal.
	// Antrean yang dibatalkan tetap dihitung agar nomor tidak pernah dipakai ulang.
	NextQueueNumber(ctx context.Context, scheduleID int64, date time.Time) (int, error)
	Create(ctx context.Context, patientID, scheduleID int64, date time.Time, queueNumber int) (model.Appointment, error)
	FindByID(ctx context.Context, id int64) (model.Appointment, error)
	// FindByDoctor hanya mengembalikan appointment pada schedule milik doctor.
	FindByDoctor(ctx context.Context, id, doctorUserID int64) (model.Appointment, error)
	// TransitionStatus mengubah status hanya bila status saat ini sama dengan from.
	// doctorUserID non-nil membatasi perubahan ke appointment doctor tersebut.
	TransitionStatus(ctx context.Context, id int64, from, to string, doctorUserID *int64) (model.Appointment, error)
	ListByPatient(ctx context.Context, patientID int64) ([]model.Appointment, error)
	// doctorUserID nil berarti tanpa filter doctor.
	ListBySchedule(ctx context.Context, scheduleID *int64, date *time.Time, doctorUserID *int64) ([]model.Appointment, error)
}

type appointmentPostgresRepository struct{ db DBTX }

func NewAppointmentRepository(db DBTX) AppointmentRepository {
	return &appointmentPostgresRepository{db: db}
}

func (r *appointmentPostgresRepository) WithTx(tx DBTX) AppointmentRepository {
	return &appointmentPostgresRepository{db: tx}
}

func scanAppointment(row pgx.Row) (model.Appointment, error) {
	var a model.Appointment
	err := row.Scan(
		&a.ID,
		&a.PatientID,
		&a.ScheduleID,
		&a.AppointmentDate,
		&a.QueueNumber,
		&a.Status,
		&a.CreatedAt,
	)
	return a, err
}

func (r *appointmentPostgresRepository) NextQueueNumber(ctx context.Context, scheduleID int64, date time.Time) (int, error) {
	var next int
	err := r.db.QueryRow(ctx,
		`SELECT COALESCE(MAX(queue_number), 0) + 1
		 FROM appointments
		 WHERE schedule_id = $1 AND appointment_date = $2`,
		scheduleID, date).Scan(&next)
	if err != nil {
		return 0, fmt.Errorf("menghitung nomor antrean: %w", err)
	}
	return next, nil
}

func (r *appointmentPostgresRepository) Create(ctx context.Context, patientID, scheduleID int64, date time.Time, queueNumber int) (model.Appointment, error) {
	created, err := scanAppointment(r.db.QueryRow(ctx,
		`INSERT INTO appointments (patient_id, schedule_id, appointment_date, queue_number)
		 VALUES ($1, $2, $3, $4)
		 RETURNING `+appointmentColumns,
		patientID, scheduleID, date, queueNumber))
	if err != nil {
		var pgErr *pgconn.PgError
		// 23505 = unique_violation. Hanya indeks antrean aktif milik pasien yang
		// dianggap duplikat; pelanggaran lain adalah error internal.
		if errors.As(err, &pgErr) && pgErr.Code == "23505" &&
			pgErr.ConstraintName == "appointments_active_patient_unique" {
			return model.Appointment{}, ErrDuplicate
		}
		return model.Appointment{}, fmt.Errorf("menyimpan antrean: %w", err)
	}
	return created, nil
}

func (r *appointmentPostgresRepository) FindByID(ctx context.Context, id int64) (model.Appointment, error) {
	a, err := scanAppointment(r.db.QueryRow(ctx,
		`SELECT `+appointmentColumns+` FROM appointments WHERE id = $1`, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.Appointment{}, ErrNotFound
		}
		return model.Appointment{}, fmt.Errorf("mencari antrean by id: %w", err)
	}
	return a, nil
}

func (r *appointmentPostgresRepository) FindByDoctor(ctx context.Context, id, doctorUserID int64) (model.Appointment, error) {
	const columns = `a.id, a.patient_id, a.schedule_id, to_char(a.appointment_date, 'YYYY-MM-DD'),
		a.queue_number, a.status, a.created_at`

	a, err := scanAppointment(r.db.QueryRow(ctx,
		`SELECT `+columns+`
		 FROM appointments a
		 JOIN doctor_schedules s ON s.id = a.schedule_id
		 JOIN doctors d ON d.id = s.doctor_id
		 WHERE a.id = $1 AND d.user_id = $2`, id, doctorUserID))
	if err == nil {
		return a, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return model.Appointment{}, fmt.Errorf("mencari kepemilikan antrean: %w", err)
	}

	var exists bool
	if err := r.db.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM appointments WHERE id = $1)`, id).Scan(&exists); err != nil {
		return model.Appointment{}, fmt.Errorf("memeriksa antrean: %w", err)
	}
	if exists {
		return model.Appointment{}, ErrForbidden
	}
	return model.Appointment{}, ErrNotFound
}

func (r *appointmentPostgresRepository) TransitionStatus(ctx context.Context, id int64, from, to string, doctorUserID *int64) (model.Appointment, error) {
	a, err := scanAppointment(r.db.QueryRow(ctx,
		`UPDATE appointments AS a
		 SET status = $3::varchar,
		     checked_in_at = CASE WHEN $3::varchar = 'checked_in' THEN NOW() ELSE a.checked_in_at END
		 WHERE a.id = $1 AND a.status = $2
		   AND ($4::bigint IS NULL OR EXISTS (
				SELECT 1 FROM doctor_schedules s
				JOIN doctors d ON d.id = s.doctor_id
				WHERE s.id = a.schedule_id AND d.user_id = $4
		   ))
		 RETURNING `+appointmentColumns,
		id, from, to, doctorUserID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.Appointment{}, ErrNotFound
		}
		return model.Appointment{}, fmt.Errorf("mengubah status antrean: %w", err)
	}
	return a, nil
}

func (r *appointmentPostgresRepository) ListByPatient(ctx context.Context, patientID int64) ([]model.Appointment, error) {
	rows, err := r.db.Query(ctx,
		`SELECT `+appointmentColumns+`
		 FROM appointments
		 WHERE patient_id = $1
		 ORDER BY created_at DESC, id DESC
		 LIMIT $2`, patientID, listPatientLimit)
	if err != nil {
		return nil, fmt.Errorf("mengambil antrean pasien: %w", err)
	}
	return collectAppointments(rows)
}

func (r *appointmentPostgresRepository) ListBySchedule(ctx context.Context, scheduleID *int64, date *time.Time, doctorUserID *int64) ([]model.Appointment, error) {
	const columns = `a.id, a.patient_id, a.schedule_id, to_char(a.appointment_date, 'YYYY-MM-DD'),
		a.queue_number, a.status, a.created_at`

	rows, err := r.db.Query(ctx,
		`SELECT `+columns+`
		 FROM appointments a
		 WHERE ($1::bigint IS NULL OR a.schedule_id = $1)
		   AND ($2::date IS NULL OR a.appointment_date = $2)
		   AND ($3::bigint IS NULL OR EXISTS (
				SELECT 1
				FROM doctor_schedules s
				JOIN doctors d ON d.id = s.doctor_id
				WHERE s.id = a.schedule_id AND d.user_id = $3
		   ))
		 ORDER BY a.appointment_date, a.schedule_id, a.queue_number
		 LIMIT $4`, scheduleID, date, doctorUserID, listScheduleLimit)
	if err != nil {
		return nil, fmt.Errorf("mengambil antrean jadwal: %w", err)
	}
	return collectAppointments(rows)
}

func collectAppointments(rows pgx.Rows) ([]model.Appointment, error) {
	defer rows.Close()

	result := make([]model.Appointment, 0)
	for rows.Next() {
		a, err := scanAppointment(rows)
		if err != nil {
			return nil, fmt.Errorf("membaca baris antrean: %w", err)
		}
		result = append(result, a)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterasi antrean: %w", err)
	}
	return result, nil
}
