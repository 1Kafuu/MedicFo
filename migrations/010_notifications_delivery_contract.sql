-- Delivery state is pending until external mail provider confirms success.
ALTER TABLE notifications
    ALTER COLUMN sent_at DROP NOT NULL,
    ALTER COLUMN sent_at DROP DEFAULT;

-- Preserve source-event integrity after outbox migration is available.
DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1
        FROM pg_constraint
        WHERE conname = 'notifications_outbox_fk'
          AND conrelid = 'notifications'::regclass
    ) THEN
        ALTER TABLE notifications
            ADD CONSTRAINT notifications_outbox_fk
            FOREIGN KEY (outbox_id) REFERENCES outbox(id) ON DELETE RESTRICT;
    END IF;
END $$;
