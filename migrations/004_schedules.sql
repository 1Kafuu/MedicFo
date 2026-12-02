-- Template jadwal dokter per hari dalam minggu. Baris di sini tidak menyimpan
-- jumlah booking: kuota ditegakkan per tanggal lewat schedule_counters.
CREATE TABLE IF NOT EXISTS doctor_schedules (
    id           SERIAL PRIMARY KEY,
    doctor_id    BIGINT NOT NULL REFERENCES doctors(id) ON DELETE CASCADE,
    day_of_week  SMALLINT NOT NULL CHECK (day_of_week BETWEEN 0 AND 6),
    start_time   TIME NOT NULL,
    end_time     TIME NOT NULL,
    quota        INT NOT NULL CHECK (quota > 0),
    version      INT NOT NULL DEFAULT 0 CHECK (version >= 0),
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT doctor_schedules_time_order CHECK (end_time > start_time),
    CONSTRAINT doctor_schedules_time_not_24 CHECK (start_time < TIME '24:00' AND end_time < TIME '24:00')
);

CREATE INDEX IF NOT EXISTS doctor_schedules_doctor_day_idx
    ON doctor_schedules (doctor_id, day_of_week);

-- Satu baris per (jadwal, tanggal) yang benar-benar dipakai booking. Baris
-- dibuat oleh FT-05 saat booking pertama pada tanggal tersebut, sehingga
-- kuota berlaku per tanggal, bukan per hari-dalam-minggu.
CREATE TABLE IF NOT EXISTS schedule_counters (
    schedule_id   BIGINT NOT NULL REFERENCES doctor_schedules(id) ON DELETE CASCADE,
    schedule_date DATE   NOT NULL,
    booked_count  INT    NOT NULL DEFAULT 0 CHECK (booked_count >= 0),
    PRIMARY KEY (schedule_id, schedule_date)
);
