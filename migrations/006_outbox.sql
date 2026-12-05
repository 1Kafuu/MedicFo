-- FT-06: event domain yang ditulis dalam transaksi yang sama dengan perubahan data.
-- published_at NULL berarti event belum diteruskan ke background worker.
CREATE TABLE IF NOT EXISTS outbox (
    id           BIGSERIAL    PRIMARY KEY,
    event_type   VARCHAR(100) NOT NULL,
    payload      JSONB        NOT NULL,
    created_at   TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    published_at TIMESTAMPTZ  NULL
);

-- Hanya event yang belum terkirim yang perlu dicari oleh relay.
CREATE INDEX IF NOT EXISTS outbox_pub_idx ON outbox (published_at) WHERE published_at IS NULL;
