package repository

import (
	"context"
	"fmt"
	"time"

	"medicfo/app/model"
)

// OutboxRelayRepository membaca dan menandai event outbox. Penulisan event tetap dimiliki producer domain lewat repository outbox-nya sendiri.
type OutboxRelayRepository interface {
	WithTx(tx DBTX) OutboxRelayRepository
	// FetchUnpublished mengunci baris yang diambil sampai transaction selesai.
	// Pemanggilnya wajib berada di dalam transaction.
	FetchUnpublished(ctx context.Context, limit int) ([]model.OutboxEvent, error)
	MarkPublished(ctx context.Context, ids []int64) error
	// Stats mengembalikan jumlah outbox pending/published dan umur event pending tertua.
	Stats(ctx context.Context) (pending int, published int, oldestPending time.Duration, err error)
}

type outboxRelayPostgresRepository struct{ db DBTX }

func NewOutboxRelayRepository(db DBTX) OutboxRelayRepository {
	return &outboxRelayPostgresRepository{db: db}
}

func (r *outboxRelayPostgresRepository) WithTx(tx DBTX) OutboxRelayRepository {
	return &outboxRelayPostgresRepository{db: tx}
}

// FetchUnpublished memakai FOR UPDATE SKIP LOCKED agar dua relay yang jalan
// bersamaan membagi baris, bukan saling menunggu atau mengambil baris yang sama.
func (r *outboxRelayPostgresRepository) FetchUnpublished(ctx context.Context, limit int) ([]model.OutboxEvent, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, event_type, payload, created_at
		FROM outbox
		WHERE published_at IS NULL
		ORDER BY id
		LIMIT $1
		FOR UPDATE SKIP LOCKED`, limit)
	if err != nil {
		return nil, fmt.Errorf("mengambil outbox: %w", err)
	}
	defer rows.Close()

	events := []model.OutboxEvent{}
	for rows.Next() {
		var e model.OutboxEvent
		if err := rows.Scan(&e.ID, &e.EventType, &e.Payload, &e.CreatedAt); err != nil {
			return nil, fmt.Errorf("membaca row outbox: %w", err)
		}
		events = append(events, e)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("membaca row outbox: %w", err)
	}
	return events, nil
}

func (r *outboxRelayPostgresRepository) MarkPublished(ctx context.Context, ids []int64) error {
	if len(ids) == 0 {
		return nil
	}
	_, err := r.db.Exec(ctx,
		`UPDATE outbox SET published_at = NOW() WHERE id = ANY($1)`, ids)
	if err != nil {
		return fmt.Errorf("menandai outbox: %w", err)
	}
	return nil
}

// Stats membaca agregat outbox untuk monitoring. Umur pending dihitung di SQL
// agar tidak bergantung pada jam aplikasi.
func (r *outboxRelayPostgresRepository) Stats(ctx context.Context) (int, int, time.Duration, error) {
	var pending, published int
	var oldestSeconds *float64
	err := r.db.QueryRow(ctx, `
		SELECT
			COUNT(*) FILTER (WHERE published_at IS NULL),
			COUNT(*) FILTER (WHERE published_at IS NOT NULL),
			EXTRACT(EPOCH FROM (NOW() - MIN(created_at) FILTER (WHERE published_at IS NULL)))
		FROM outbox`).Scan(&pending, &published, &oldestSeconds)
	if err != nil {
		return 0, 0, 0, fmt.Errorf("membaca statistik outbox: %w", err)
	}
	if oldestSeconds == nil {
		return pending, published, 0, nil
	}
	return pending, published, time.Duration(*oldestSeconds * float64(time.Second)), nil
}
