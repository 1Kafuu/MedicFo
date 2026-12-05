package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"medicfo/app/model"
)

// ScheduleCounterRepository mengelola kuota per (jadwal, tanggal).
type ScheduleCounterRepository interface {
	WithTx(tx DBTX) ScheduleCounterRepository
	// LockSchedule membaca jadwal dengan FOR SHARE: perubahan jadwal oleh admin
	// menunggu transaksi booking selesai, sehingga kuota yang dibaca tidak basi.
	LockSchedule(ctx context.Context, scheduleID int64) (model.Schedule, error)
	// Reserve menambah booked_count secara atomik; ErrQuotaExceeded bila sudah penuh.
	Reserve(ctx context.Context, scheduleID int64, date time.Time, quota int) error
	// Release mengurangi booked_count saat antrean dibatalkan.
	Release(ctx context.Context, scheduleID int64, date time.Time) error
}

type scheduleCounterPostgresRepository struct{ db DBTX }

func NewScheduleCounterRepository(db DBTX) ScheduleCounterRepository {
	return &scheduleCounterPostgresRepository{db: db}
}

func (r *scheduleCounterPostgresRepository) WithTx(tx DBTX) ScheduleCounterRepository {
	return &scheduleCounterPostgresRepository{db: tx}
}

func (r *scheduleCounterPostgresRepository) LockSchedule(ctx context.Context, scheduleID int64) (model.Schedule, error) {
	schedule, err := scanSchedule(r.db.QueryRow(ctx,
		`SELECT `+scheduleColumns+` FROM doctor_schedules WHERE id = $1 FOR SHARE`, scheduleID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.Schedule{}, ErrNotFound
		}
		return model.Schedule{}, fmt.Errorf("mengunci jadwal: %w", err)
	}
	return schedule, nil
}

func (r *scheduleCounterPostgresRepository) Reserve(ctx context.Context, scheduleID int64, date time.Time, quota int) error {
	// Baris counter dibuat saat booking pertama pada tanggal tersebut.
	if _, err := r.db.Exec(ctx,
		`INSERT INTO schedule_counters (schedule_id, schedule_date)
		 VALUES ($1, $2)
		 ON CONFLICT DO NOTHING`, scheduleID, date); err != nil {
		return fmt.Errorf("menyiapkan counter jadwal: %w", err)
	}

	// UPDATE bersyarat mengunci baris counter: booking serentak mengantre di sini,
	// dan syarat booked_count < quota dievaluasi ulang setelah giliran masing-masing.
	tag, err := r.db.Exec(ctx,
		`UPDATE schedule_counters
		 SET booked_count = booked_count + 1
		 WHERE schedule_id = $1 AND schedule_date = $2 AND booked_count < $3`,
		scheduleID, date, quota)
	if err != nil {
		return fmt.Errorf("menambah booked_count: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrQuotaExceeded
	}
	return nil
}

func (r *scheduleCounterPostgresRepository) Release(ctx context.Context, scheduleID int64, date time.Time) error {
	if _, err := r.db.Exec(ctx,
		`UPDATE schedule_counters
		 SET booked_count = booked_count - 1
		 WHERE schedule_id = $1 AND schedule_date = $2 AND booked_count > 0`,
		scheduleID, date); err != nil {
		return fmt.Errorf("mengurangi booked_count: %w", err)
	}
	return nil
}
