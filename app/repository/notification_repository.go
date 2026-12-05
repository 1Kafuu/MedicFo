package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"medicfo/app/model"
)

type NotificationRepository interface {
	WithTx(tx DBTX) NotificationRepository
	// Claim mengembalikan claimed=true untuk row baru. sent=true berarti delivery sudah sukses.
	Claim(ctx context.Context, n model.Notification) (claimed bool, sent bool, err error)
	MarkSent(ctx context.Context, outboxID int64) error
	FindByUser(ctx context.Context, userID int64, limit int) ([]model.Notification, error)
	Count(ctx context.Context) (int, error)
}

type notificationPostgresRepository struct{ db DBTX }

func NewNotificationRepository(db DBTX) NotificationRepository {
	return &notificationPostgresRepository{db: db}
}

func (r *notificationPostgresRepository) WithTx(tx DBTX) NotificationRepository {
	return &notificationPostgresRepository{db: tx}
}

// Claim memakai ON CONFLICT DO NOTHING, bukan cek-then-insert: dua salinan task yang datang bersamaan tetap menghasilkan satu baris notifikasi.
func (r *notificationPostgresRepository) Claim(ctx context.Context, n model.Notification) (bool, bool, error) {
	var id int64
	err := r.db.QueryRow(ctx, `
		INSERT INTO notifications (outbox_id, user_id, channel, subject, body, sent_at)
		VALUES ($1, $2, $3, $4, $5, NULL)
		ON CONFLICT (outbox_id) DO NOTHING
		RETURNING id`,
		n.OutboxID, n.UserID, n.Channel, n.Subject, n.Body,
	).Scan(&id)
	if err == nil {
		return true, false, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return false, false, fmt.Errorf("mencatat notifikasi: %w", err)
	}

	var sentAt *time.Time
	if err := r.db.QueryRow(ctx, `SELECT sent_at FROM notifications WHERE outbox_id = $1`, n.OutboxID).Scan(&sentAt); err != nil {
		return false, false, fmt.Errorf("memeriksa status notifikasi: %w", err)
	}
	return false, sentAt != nil, nil
}

func (r *notificationPostgresRepository) MarkSent(ctx context.Context, outboxID int64) error {
	if _, err := r.db.Exec(ctx,
		`UPDATE notifications SET sent_at = NOW() WHERE outbox_id = $1 AND sent_at IS NULL`, outboxID); err != nil {
		return fmt.Errorf("menandai notifikasi terkirim: %w", err)
	}
	return nil
}

// FindByUser mengurutkan berdasarkan outbox_id, bukan id notifikasi, agar urutan yang dilihat user mengikuti urutan event.
func (r *notificationPostgresRepository) FindByUser(ctx context.Context, userID int64, limit int) ([]model.Notification, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, outbox_id, user_id, channel, subject, body, sent_at
		FROM notifications
		WHERE user_id = $1
		ORDER BY outbox_id DESC
		LIMIT $2`, userID, limit)
	if err != nil {
		return nil, fmt.Errorf("mengambil notifikasi: %w", err)
	}
	defer rows.Close()

	result := []model.Notification{}
	for rows.Next() {
		var n model.Notification
		if err := rows.Scan(&n.ID, &n.OutboxID, &n.UserID, &n.Channel,
			&n.Subject, &n.Body, &n.SentAt); err != nil {
			return nil, fmt.Errorf("membaca row notifikasi: %w", err)
		}
		result = append(result, n)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("membaca row notifikasi: %w", err)
	}
	return result, nil
}

// Count menghitung total notifikasi yang sudah tercatat.
func (r *notificationPostgresRepository) Count(ctx context.Context) (int, error) {
	var total int
	if err := r.db.QueryRow(ctx, `SELECT COUNT(*) FROM notifications`).Scan(&total); err != nil {
		return 0, fmt.Errorf("menghitung notifikasi: %w", err)
	}
	return total, nil
}
