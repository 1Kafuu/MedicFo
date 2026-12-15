-- DEV SEED: akun admin & receptionist untuk pengujian lokal/kolaborasi.
-- Migration ini hanya berisi hash bcrypt (bukan password mentah).
-- JANGAN dipakai di produksi: ganti atau hapus akun ini sebelum deploy.
-- Kredensial pengembangan dicatat di dokumen kolaborasi tim, bukan di repo.
-- ON CONFLICT DO NOTHING membuat migration aman dijalankan berulang.
INSERT INTO users (username, email, password, role, is_active) VALUES
    (
        'admin',
        'admin@medicfo.local',
        '$2a$12$WiPJyC53NrtSbf7bxcVos.GajdQ60qoqobipnNCIqx6v7iXmtGtra',
        'admin',
        TRUE
    ),
    (
        'receptionist',
        'receptionist@medicfo.local',
        '$2a$12$Rz.MpQBlL8FoKUcrCMxF8ufHtGWUrqH6S.TG.mfhUno.czQux22.S',
        'receptionist',
        TRUE
    )
ON CONFLICT DO NOTHING;
