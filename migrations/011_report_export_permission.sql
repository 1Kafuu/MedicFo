-- Ekspor laporan antrean dipisahkan dari izin baca laporan analytics.
-- Migration lama tidak diedit; perubahan hak akses dilakukan lewat migration baru.
INSERT INTO permissions (name, description) VALUES
    ('report:export', 'mengekspor laporan antrean harian')
ON CONFLICT (name) DO NOTHING;

-- Admin dan receptionist boleh mengekspor laporan antrean.
INSERT INTO role_permissions (role_name, permission_name) VALUES
    ('admin', 'report:export'),
    ('receptionist', 'report:export')
ON CONFLICT DO NOTHING;

-- Receptionist hanya mengekspor antrean, tidak membaca laporan analytics.
DELETE FROM role_permissions
WHERE role_name = 'receptionist'
  AND permission_name = 'report:read';
