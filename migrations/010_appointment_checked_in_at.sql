-- FT-11: laporan antrean membutuhkan waktu check-in pasien.
-- Kolom nullable agar appointment lama tetap valid; baris lama akan kosong
-- sampai statusnya berpindah ke checked_in setelah migration ini diterapkan.
ALTER TABLE appointments
    ADD COLUMN IF NOT EXISTS checked_in_at TIMESTAMPTZ;
