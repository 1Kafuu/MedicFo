# MedicFo — Sistem Manajemen & Rekam Medis Rumah Sakit (E-Healthcare Backend)

**MedicFo Backend API** (*Hospital Management & Electronic Health Record System*) adalah sistem backend layanan kesehatan berbasis **Go (Fiber)** dengan prinsip **Clean Architecture**. Sistem menangani dua aspek krusial operasional rumah sakit: transaksi pendaftaran antrean berkonkurensi tinggi (anti-overbooking) dan pengelolaan rekam medis elektronik (RME) yang dinamis.

Polyglot Persistence: **PostgreSQL** untuk data transaksional ACID (akun, jadwal, antrean, RBAC, outbox), **MongoDB** untuk dokumen fleksibel (RME, ulasan dokter), dan **Redis + Asynq** untuk background job notifikasi.

## Fitur Sistem

| ID | Fitur | Role Pengakses |
| --- | --- | --- |
| FT-01 | Autentikasi & Token Rotation (JWT access 15m, refresh 7d, Bcrypt) | Publik, semua role |
| FT-02 | Keamanan Endpoint & Rate Limiting | Publik |
| FT-03 | Manajemen Dokter & Spesialisasi (keyset cursor pagination) | Admin (tulis), semua (baca) |
| FT-04 | Jadwal & Kuota Praktik (optimistic locking) | Admin |
| FT-05 | Booking Antrean (pessimistic locking, anti-overbooking) | Pasien |
| FT-06 | Transactional Outbox Event | Internal |
| FT-07 | Worker & Notifikasi (Asynq, idempoten) | Internal |
| FT-08 | Rekam Medis Elektronik (MongoDB, ownership check) | Dokter (tulis), pasien (baca milik) |
| FT-09 | Ulasan & Rating Dokter (unique index, nested replies) | Pasien, dokter, publik |
| FT-10 | Agregasi Analytics Kesehatan (Mongo pipeline) | Dokter, admin |
| FT-11 | Ekspor Laporan CSV/JSON (content negotiation) | Admin, resepsionis |
| FT-12 | Monitoring Queue & Health Check | Admin |
| FT-13 | Dokumentasi API Swagger | Publik, developer |
| FT-14 | Containerized Deployment (Docker Compose) | DevOps |

Detail mekanisme tiap fitur → bagian "Fitur Sistem" di atas.

## Role & Hak Akses (RBAC)

| Role | Hak Akses Utama |
| --- | --- |
| `admin` | Kelola akun dokter, jadwal & kuota, laporan, monitoring sistem |
| `doctor` | Antrean pasiennya, isi RME, balas ulasan, lihat laporan analytics |
| `receptionist` | Verifikasi kedatangan, update status antrean, ekspor rekap harian |
| `patient` | Booking & batalkan antrean, baca RME miliknya, buat ulasan |

## Rancangan Database

```mermaid
erDiagram
    ROLES ||--o{ USERS : has
    USERS ||--o{ REFRESH_TOKENS : owns
    USERS ||--o| DOCTORS : profiles
    ROLES ||--o{ ROLE_PERMISSIONS : grants
    PERMISSIONS ||--o{ ROLE_PERMISSIONS : contains
    DOCTORS ||--o{ DOCTOR_SCHEDULES : defines
    DOCTOR_SCHEDULES ||--o{ SCHEDULE_COUNTERS : tracks
    USERS ||--o{ APPOINTMENTS : books
    DOCTOR_SCHEDULES ||--o{ APPOINTMENTS : receives
    OUTBOX ||--o| NOTIFICATIONS : produces
    USERS ||--o{ NOTIFICATIONS : receives

    ROLES {
        varchar name PK
        varchar description
        timestamptz created_at
    }

    USERS {
        bigint id PK
        varchar username UK
        varchar email UK
        varchar password
        varchar role FK
        boolean is_active
        timestamptz created_at
    }

    REFRESH_TOKENS {
        bigint id PK
        bigint user_id FK
        text token_hash UK
        timestamptz expires_at
        timestamptz revoked_at
        timestamptz created_at
    }

    PERMISSIONS {
        varchar name PK
        varchar description
    }

    ROLE_PERMISSIONS {
        varchar role_name PK, FK
        varchar permission_name PK, FK
    }

    DOCTORS {
        int id PK
        bigint user_id FK, UK
        varchar name
        varchar specialization
        varchar phone
        timestamptz created_at
    }

    DOCTOR_SCHEDULES {
        int id PK
        bigint doctor_id FK
        smallint day_of_week
        time start_time
        time end_time
        int quota
        int version
        timestamptz created_at
    }

    SCHEDULE_COUNTERS {
        bigint schedule_id PK, FK
        date schedule_date PK
        int booked_count
    }

    APPOINTMENTS {
        bigint id PK
        bigint patient_id FK
        bigint schedule_id FK
        date appointment_date
        int queue_number
        varchar status
        timestamptz checked_in_at
        timestamptz created_at
    }

    OUTBOX {
        bigint id PK
        varchar event_type
        jsonb payload
        timestamptz created_at
        timestamptz published_at
    }

    NOTIFICATIONS {
        bigint id PK
        bigint outbox_id FK, UK
        bigint user_id FK
        varchar channel
        varchar subject
        text body
        timestamptz sent_at
    }
```

```mermaid
erDiagram
    APPOINTMENTS ||..o{ MEDICAL_RECORDS : appointment_id
    USERS ||..o{ MEDICAL_RECORDS : patient_id
    DOCTORS ||..o{ MEDICAL_RECORDS : doctor_id
    DOCTORS ||..o{ DOCTOR_REVIEWS : doctor_id
    USERS ||..o{ DOCTOR_REVIEWS : patient_id
    MEDICAL_RECORDS ||--|| VITAL_SIGNS : embeds
    MEDICAL_RECORDS ||--o{ PRESCRIPTIONS : embeds
    MEDICAL_RECORDS ||--o{ LAB_RESULTS : embeds
    DOCTOR_REVIEWS ||--o{ REVIEW_REPLIES : embeds

    APPOINTMENTS {
        bigint id PK
    }

    USERS {
        bigint id PK
    }

    DOCTORS {
        bigint id PK
    }

    MEDICAL_RECORDS {
        ObjectId id PK
        bigint appointment_id UK
        bigint patient_id
        bigint doctor_id
        string doctor_name
        string diagnosis
        datetime created_at
    }

    VITAL_SIGNS {
        string blood_pressure
        float temp
        int heart_rate
    }

    PRESCRIPTIONS {
        string medicine_name
        string dosage
        string notes
    }

    LAB_RESULTS {
        string test_name
        string result
        string file_url
    }

    DOCTOR_REVIEWS {
        ObjectId id PK
        bigint doctor_id
        bigint patient_id
        string patient_username
        int rating
        string comment
        int helpful_count
        datetime created_at
    }

    REVIEW_REPLIES {
        ObjectId id PK
        bigint user_id
        string body
        datetime created_at
    }
```


### PostgreSQL

#### `roles`

| Kolom | Tipe | Constraint/catatan |
| --- | --- | --- |
| `name` | `VARCHAR(20)` | Primary key; `admin`, `doctor`, `receptionist`, `patient` |
| `description` | `VARCHAR(150)` | Deskripsi role |
| `created_at` | `TIMESTAMPTZ` | Default `NOW()` |

#### `users`

| Kolom | Tipe | Constraint/catatan |
| --- | --- | --- |
| `id` | `BIGSERIAL` | Primary key |
| `username` | `VARCHAR(50)` | `NOT NULL`, unique |
| `email` | `VARCHAR(255)` | `NOT NULL`, unique |
| `password` | `VARCHAR(255)` | Hash bcrypt cost 12 |
| `role` | `VARCHAR(20)` | Foreign key ke `roles.name` |
| `is_active` | `BOOLEAN` | Default `TRUE` |
| `created_at` | `TIMESTAMPTZ` | Default `NOW()` |

#### `permissions`

| Kolom | Tipe | Constraint/catatan |
| --- | --- | --- |
| `name` | `VARCHAR(100)` | Primary key |
| `description` | `VARCHAR(200)` | Deskripsi permission |
| `created_at` | `TIMESTAMPTZ` | Default `NOW()` |

#### `role_permissions`

| Kolom | Tipe | Constraint/catatan |
| --- | --- | --- |
| `role_name` | `VARCHAR(20)` | Foreign key ke `roles.name` |
| `permission_name` | `VARCHAR(100)` | Foreign key ke `permissions.name` |
| — | — | Composite primary key `(role_name, permission_name)` |

#### `refresh_tokens`

| Kolom | Tipe | Constraint/catatan |
| --- | --- | --- |
| `id` | `BIGSERIAL` | Primary key |
| `user_id` | `BIGINT` | Foreign key ke `users.id`, `ON DELETE CASCADE` |
| `token_hash` | `TEXT` | Unique; hash SHA-256 |
| `expires_at` | `TIMESTAMPTZ` | TTL default 7 hari |
| `revoked_at` | `TIMESTAMPTZ` | Nullable |
| `created_at` | `TIMESTAMPTZ` | Default `NOW()` |

#### `doctors`

| Kolom | Tipe | Constraint/catatan |
| --- | --- | --- |
| `id` | `SERIAL` | Primary key |
| `user_id` | `BIGINT` | Unique foreign key ke `users.id`, `ON DELETE CASCADE` |
| `name` | `VARCHAR(100)` | `NOT NULL` |
| `specialization` | `VARCHAR(100)` | `NOT NULL` |
| `phone` | `VARCHAR(20)` | `NOT NULL` |
| `created_at` | `TIMESTAMPTZ` | Default `NOW()` |

#### `doctor_schedules`

| Kolom | Tipe | Constraint/catatan |
| --- | --- | --- |
| `id` | `SERIAL` | Primary key |
| `doctor_id` | `BIGINT` | Foreign key ke `doctors.id`, `ON DELETE CASCADE` |
| `day_of_week` | `SMALLINT` | `0` = Minggu sampai `6` = Sabtu |
| `start_time` | `TIME` | Sebelum `end_time` |
| `end_time` | `TIME` | Setelah `start_time` |
| `quota` | `INT` | `CHECK (quota > 0)` |
| `version` | `INT` | Default `0`, optimistic locking |
| `created_at` | `TIMESTAMPTZ` | Default `NOW()` |

#### `schedule_counters`

| Kolom | Tipe | Constraint/catatan |
| --- | --- | --- |
| `schedule_id` | `BIGINT` | Bagian primary key; foreign key ke `doctor_schedules.id` |
| `schedule_date` | `DATE` | Bagian primary key |
| `booked_count` | `INT` | Default `0`, `CHECK (booked_count >= 0)` |

#### `appointments`

| Kolom | Tipe | Constraint/catatan |
| --- | --- | --- |
| `id` | `BIGSERIAL` | Primary key |
| `patient_id` | `BIGINT` | Foreign key ke `users.id` |
| `schedule_id` | `BIGINT` | Foreign key ke `doctor_schedules.id` |
| `appointment_date` | `DATE` | Tanggal kunjungan |
| `queue_number` | `INT` | `CHECK (queue_number > 0)` |
| `status` | `VARCHAR(20)` | `booked`, `checked_in`, `completed`, `cancelled` |
| `checked_in_at` | `TIMESTAMPTZ` | Nullable |
| `created_at` | `TIMESTAMPTZ` | Default `NOW()` |
| — | — | Unique `(schedule_id, appointment_date, queue_number)` |

#### `outbox`

| Kolom | Tipe | Constraint/catatan |
| --- | --- | --- |
| `id` | `BIGSERIAL` | Primary key |
| `event_type` | `VARCHAR(100)` | `appointment.created` |
| `payload` | `JSONB` | Payload event |
| `created_at` | `TIMESTAMPTZ` | Default `NOW()` |
| `published_at` | `TIMESTAMPTZ` | Nullable |

#### `notifications`

| Kolom | Tipe | Constraint/catatan |
| --- | --- | --- |
| `id` | `BIGSERIAL` | Primary key |
| `outbox_id` | `BIGINT` | Unique foreign key ke `outbox.id` |
| `user_id` | `BIGINT` | Foreign key ke `users.id`, `ON DELETE CASCADE` |
| `channel` | `VARCHAR(20)` | `email` atau `sms` |
| `subject` | `VARCHAR(200)` | Subjek notification |
| `body` | `TEXT` | Isi notification |
| `sent_at` | `TIMESTAMPTZ` | Nullable |

### MongoDB

#### `medical_records`

| Field BSON | Tipe | Constraint/catatan |
| --- | --- | --- |
| `_id` | `ObjectId` | Primary document ID |
| `appointment_id` | Number | Unique |
| `patient_id` | Number | ID patient |
| `doctor_id` | Number | ID doctor |
| `doctor_name` | String | Nama dokter |
| `diagnosis` | String | Diagnosis |
| `symptoms` | Array of String | Gejala |
| `vital_signs` | Object | `blood_pressure`, `temp`, `heart_rate` |
| `prescriptions` | Array of Object | `medicine_name`, `dosage`, `notes` |
| `lab_results` | Array of Object | `test_name`, `result`, `file_url` |
| `created_at` | Date | Waktu dibuat |

#### `doctor_reviews`

| Field BSON | Tipe | Constraint/catatan |
| --- | --- | --- |
| `_id` | `ObjectId` | Primary document ID |
| `doctor_id` | Number | ID doctor |
| `patient_id` | Number | ID patient |
| `patient_username` | String | Username patient |
| `rating` | Number | Nilai 1–5 |
| `comment` | String | Isi review |
| `tags` | Array of String | Tag review |
| `replies` | Array of Object | `_id`, `user_id`, `body`, `created_at` |
| `helpful_count` | Number | Jumlah helpful |
| `helpful_by` | Array of Number | User yang memberi helpful |
| `created_at` | Date | Waktu dibuat |

## Anggota & Peran

| Anggota | Peran |
| --- | --- |
| Vicky | Git Master — fondasi, auth & security, merge semua PR |
| Via | Fitur dokter, jadwal & kuota, booking antrean, outbox |
| Cindy | Worker Asynq, monitoring, ekspor laporan, Docker |
| Nadine | RME & ulasan (MongoDB), agregasi, Swagger |


## Cara Menjalankan

### Docker Compose

```bash
# 1. Salin env lalu isi minimal DB_PASSWORD dan JWT_SECRET (minimal 32 karakter)
cp .env.example .env

# 2. Build image dan jalankan API, worker, PostgreSQL, MongoDB, dan Redis
docker compose up -d --build

# 3. Cek status container dan health API
docker compose ps
curl http://localhost:8080/api/v1/health
```

API dan worker memakai image yang sama; worker dijalankan dengan `APP_ROLE=worker`. Migration di folder `migrations/` dijalankan otomatis saat volume PostgreSQL dibuat pertama kali. Hanya API yang membuka port ke host; database dan Redis tetap berada di dalam network Compose. Log API dan worker disimpan pada volume terpisah (`api_logs`, `worker_logs`). Swagger dapat diaktifkan dengan `SWAGGER_ENABLED=true` di `.env`.

### Tanpa Docker Compose

```bash
cp .env.example .env   # isi DSN PostgreSQL, URI MongoDB, Redis addr, JWT secret

for f in migrations/*.sql; do
  psql -U postgres -d medicfo_backend -f "$f"
done

go run .               # API (bawaan)
go run . -role=worker  # worker relay + Asynq
```

API tersedia di `http://localhost:3000/api/v1` saat dijalankan langsung, atau `http://localhost:8080/api/v1` lewat Compose.

## Teknologi

Go 1.26+ · Fiber · PostgreSQL (pgx) · MongoDB · Redis + Asynq · JWT · Bcrypt · Docker Compose · Swagger (swaggo)
