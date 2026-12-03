package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type AppointmentInfo struct {
	ID        int64
	PatientID int64
	DoctorID  int64
	Status    string
}

type AppointmentLookupRepository interface {
	FindByID(ctx context.Context, id int64) (AppointmentInfo, error)
}

type appointmentLookupPostgresRepository struct {
	db DBTX
}

func NewAppointmentLookupRepository(db DBTX) AppointmentLookupRepository {
	return &appointmentLookupPostgresRepository{db: db}
}

func (r *appointmentLookupPostgresRepository) FindByID(ctx context.Context, id int64) (AppointmentInfo, error) {
	var info AppointmentInfo
	err := r.db.QueryRow(ctx, `
		SELECT a.id, a.patient_id, ds.doctor_id, a.status
		FROM appointments a
		JOIN doctor_schedules ds ON ds.id = a.schedule_id
		WHERE a.id = $1`, id,
	).Scan(&info.ID, &info.PatientID, &info.DoctorID, &info.Status)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return AppointmentInfo{}, ErrNotFound
		}
		var pgErr *pgconn.PgError
		// 42P01 = undefined_table saat tabel appointments belum dimigrasi.
		if errors.As(err, &pgErr) && pgErr.Code == "42P01" {
			return AppointmentInfo{}, ErrDependencyUnavailable
		}
		return AppointmentInfo{}, fmt.Errorf("mencari appointment: %w", err)
	}
	return info, nil
}
