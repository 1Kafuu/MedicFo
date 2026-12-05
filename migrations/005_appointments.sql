-- FT-05: pendaftaran antrean pasien ke jadwal dokter pada tanggal tertentu.
CREATE TABLE IF NOT EXISTS appointments (
    id               BIGSERIAL    PRIMARY KEY,
    patient_id       BIGINT       NOT NULL REFERENCES users(id),
    schedule_id      BIGINT       NOT NULL REFERENCES doctor_schedules(id),
    appointment_date DATE         NOT NULL,
    queue_number     INT          NOT NULL CHECK (queue_number > 0),
    status           VARCHAR(20)  NOT NULL DEFAULT 'booked'
        CHECK (status IN ('booked', 'checked_in', 'completed', 'cancelled')),
    created_at       TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    CONSTRAINT appointments_queue_unique UNIQUE (schedule_id, appointment_date, queue_number)
);

-- Satu pasien hanya boleh punya satu antrean aktif per jadwal per tanggal.
-- Antrean yang dibatalkan tidak dihitung, sehingga pasien boleh mendaftar lagi.
CREATE UNIQUE INDEX IF NOT EXISTS appointments_active_patient_unique
    ON appointments (patient_id, schedule_id, appointment_date)
    WHERE status <> 'cancelled';

CREATE INDEX IF NOT EXISTS appointments_patient_idx
    ON appointments (patient_id, created_at DESC);

CREATE INDEX IF NOT EXISTS appointments_schedule_date_idx
    ON appointments (schedule_id, appointment_date);
