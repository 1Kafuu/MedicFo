package repository

import (
	"context"
	"fmt"
)

type OutboxRepository interface {
	WithTx(tx DBTX) OutboxRepository
	// Insert menulis event baru; dipanggil di dalam transaksi yang sama dengan perubahan datanya.
	Insert(ctx context.Context, eventType string, payload []byte) (int64, error)
}

type outboxPostgresRepository struct{ db DBTX }

func NewOutboxRepository(db DBTX) OutboxRepository {
	return &outboxPostgresRepository{db: db}
}

func (r *outboxPostgresRepository) WithTx(tx DBTX) OutboxRepository {
	return &outboxPostgresRepository{db: tx}
}

func (r *outboxPostgresRepository) Insert(ctx context.Context, eventType string, payload []byte) (int64, error) {
	var id int64
	err := r.db.QueryRow(ctx,
		`INSERT INTO outbox (event_type, payload) VALUES ($1, $2) RETURNING id`,
		eventType, payload).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("menulis event outbox: %w", err)
	}
	return id, nil
}
