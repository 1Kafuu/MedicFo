//go:build integration

package integration

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"

	"medicfo/app/model"
	"medicfo/app/repository"
	"medicfo/app/service"
	"medicfo/database"
	"medicfo/helper"
)

var testPool *pgxpool.Pool

func TestMain(m *testing.M) {
	ctx := context.Background()
	if err := loadTestEnv(); err != nil {
		fmt.Fprintf(os.Stderr, "load .env.test: %v\n", err)
		os.Exit(1)
	}
	if os.Getenv("DB_NAME") != "medicfo_test" {
		fmt.Fprintf(os.Stderr, "refusing database %q; want medicfo_test\n", os.Getenv("DB_NAME"))
		os.Exit(1)
	}

	pool, err := database.NewPool(ctx)
	if err != nil {
		fmt.Fprintf(os.Stderr, "connect test database: %v\n", err)
		os.Exit(1)
	}
	testPool = pool
	if err := applyMigrations(ctx, pool); err != nil {
		pool.Close()
		fmt.Fprintf(os.Stderr, "apply migrations: %v\n", err)
		os.Exit(1)
	}
	if err := cleanDatabase(ctx); err != nil {
		pool.Close()
		fmt.Fprintf(os.Stderr, "clean test database: %v\n", err)
		os.Exit(1)
	}

	code := m.Run()
	_ = cleanDatabase(ctx)
	pool.Close()
	os.Exit(code)
}

func loadTestEnv() error {
	cwd, err := os.Getwd()
	if err != nil {
		return err
	}
	for dir := cwd; ; dir = filepath.Dir(dir) {
		path := filepath.Join(dir, ".env.test")
		if _, err := os.Stat(path); err == nil {
			return godotenv.Overload(path)
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return fmt.Errorf(".env.test not found from %s", cwd)
		}
	}
}

func applyMigrations(ctx context.Context, pool *pgxpool.Pool) error {
	root, err := repoRoot()
	if err != nil {
		return err
	}
	entries, err := os.ReadDir(filepath.Join(root, "migrations"))
	if err != nil {
		return err
	}
	paths := make([]string, 0, len(entries))
	for _, entry := range entries {
		if filepath.Ext(entry.Name()) == ".sql" {
			paths = append(paths, filepath.Join(root, "migrations", entry.Name()))
		}
	}
	sort.Strings(paths)
	for _, path := range paths {
		sql, err := os.ReadFile(path)
		if err != nil {
			return fmt.Errorf("read %s: %w", path, err)
		}
		if _, err := pool.Exec(ctx, string(sql)); err != nil {
			return fmt.Errorf("execute %s: %w", path, err)
		}
	}
	return nil
}

func repoRoot() (string, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for dir := cwd; ; dir = filepath.Dir(dir) {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("go.mod not found from %s", cwd)
		}
	}
}

func cleanDatabase(ctx context.Context) error {
	_, err := testPool.Exec(ctx, `
		TRUNCATE TABLE
			notifications,
			appointments,
			schedule_counters,
			outbox,
			doctor_schedules,
			doctors,
			users
		RESTART IDENTITY CASCADE`)
	return err
}

func newAppointmentService() *service.AppointmentService {
	return service.NewAppointmentService(
		repository.NewTxManager(testPool),
		repository.NewAppointmentRepository(testPool),
		repository.NewScheduleCounterRepository(testPool),
		repository.NewOutboxRepository(testPool),
	)
}

func resetTest(t *testing.T) {
	t.Helper()
	if err := cleanDatabase(context.Background()); err != nil {
		t.Fatalf("clean database: %v", err)
	}
	t.Cleanup(func() {
		if err := cleanDatabase(context.Background()); err != nil {
			t.Errorf("cleanup database: %v", err)
		}
	})
}

func insertUser(t *testing.T, username, role string) int64 {
	t.Helper()
	var id int64
	err := testPool.QueryRow(context.Background(), `
		INSERT INTO users (username, email, password, role)
		VALUES ($1, $2, $3, $4)
		RETURNING id`, username, username+"@test.local", "not-used", role).Scan(&id)
	if err != nil {
		t.Fatalf("insert %s user: %v", role, err)
	}
	return id
}

func insertDoctor(t *testing.T, userID int64, name string) int64 {
	t.Helper()
	var id int64
	err := testPool.QueryRow(context.Background(), `
		INSERT INTO doctors (user_id, name, specialization, phone)
		VALUES ($1, $2, $3, $4)
		RETURNING id`, userID, name, "General", "08123456789").Scan(&id)
	if err != nil {
		t.Fatalf("insert doctor: %v", err)
	}
	return id
}

func insertSchedule(t *testing.T, doctorID int64, date time.Time, quota int) int64 {
	t.Helper()
	var id int64
	err := testPool.QueryRow(context.Background(), `
		INSERT INTO doctor_schedules (doctor_id, day_of_week, start_time, end_time, quota)
		VALUES ($1, $2, TIME '08:00', TIME '12:00', $3)
		RETURNING id`, doctorID, int(date.Weekday()), quota).Scan(&id)
	if err != nil {
		t.Fatalf("insert schedule: %v", err)
	}
	return id
}

func appointmentDate() (string, time.Time) {
	now := time.Now().In(time.FixedZone("WIB", 7*60*60))
	date := time.Date(now.Year(), now.Month(), now.Day()+2, 0, 0, 0, 0, time.UTC)
	return date.Format("2006-01-02"), date
}

func TestBookingCreatesAppointmentAndOutboxInSameFlow(t *testing.T) {
	resetTest(t)
	ctx := context.Background()
	dateText, date := appointmentDate()
	patientID := insertUser(t, "booking-patient", "patient")
	doctorUserID := insertUser(t, "booking-doctor", "doctor")
	doctorID := insertDoctor(t, doctorUserID, "Dr Booking")
	scheduleID := insertSchedule(t, doctorID, date, 2)

	created, err := newAppointmentService().Create(ctx, model.AuthUser{UserID: patientID, Role: "patient"}, model.CreateAppointmentRequest{
		ScheduleID:      scheduleID,
		AppointmentDate: dateText,
	})
	if err != nil {
		t.Fatalf("create appointment: %v", err)
	}
	if created.QueueNumber != 1 || created.Status != model.AppointmentBooked {
		t.Fatalf("created appointment = %+v, want queue 1 and booked", created)
	}

	var bookedCount int
	if err := testPool.QueryRow(ctx, `SELECT booked_count FROM schedule_counters WHERE schedule_id = $1 AND schedule_date = $2`, scheduleID, date).Scan(&bookedCount); err != nil {
		t.Fatalf("read counter: %v", err)
	}
	if bookedCount != 1 {
		t.Fatalf("booked_count = %d, want 1", bookedCount)
	}

	var eventType string
	var payload []byte
	if err := testPool.QueryRow(ctx, `SELECT event_type, payload FROM outbox WHERE id = (SELECT max(id) FROM outbox)`).Scan(&eventType, &payload); err != nil {
		t.Fatalf("read outbox: %v", err)
	}
	if eventType != model.AppointmentCreatedEventType {
		t.Fatalf("event_type = %q, want %q", eventType, model.AppointmentCreatedEventType)
	}
	var event model.AppointmentCreatedEvent
	if err := json.Unmarshal(payload, &event); err != nil {
		t.Fatalf("decode outbox payload: %v", err)
	}
	if event.AppointmentID != created.ID || event.PatientID != patientID || event.Status != model.AppointmentBooked {
		t.Fatalf("event = %+v, want appointment=%d patient=%d status=booked", event, created.ID, patientID)
	}
}

func TestDoctorCannotReadOrUpdateAnotherDoctorsAppointment(t *testing.T) {
	resetTest(t)
	ctx := context.Background()
	dateText, date := appointmentDate()
	patientID := insertUser(t, "ownership-patient", "patient")
	doctorAUserID := insertUser(t, "doctor-a", "doctor")
	doctorBUserID := insertUser(t, "doctor-b", "doctor")
	doctorAID := insertDoctor(t, doctorAUserID, "Doctor A")
	doctorBID := insertDoctor(t, doctorBUserID, "Doctor B")
	insertSchedule(t, doctorAID, date, 2)
	scheduleBID := insertSchedule(t, doctorBID, date, 2)

	svc := newAppointmentService()
	created, err := svc.Create(ctx, model.AuthUser{UserID: patientID, Role: "patient"}, model.CreateAppointmentRequest{
		ScheduleID: scheduleBID, AppointmentDate: dateText,
	})
	if err != nil {
		t.Fatalf("create appointment: %v", err)
	}

	items, err := svc.ListBySchedule(ctx, model.AuthUser{UserID: doctorAUserID, Role: "doctor"}, &scheduleBID, dateText)
	if err != nil {
		t.Fatalf("list appointment: %v", err)
	}
	if len(items) != 0 {
		t.Fatalf("doctor A saw %d appointment(s) owned by doctor B", len(items))
	}

	_, err = svc.UpdateStatus(ctx, model.AuthUser{UserID: doctorAUserID, Role: "doctor"}, created.ID, model.UpdateAppointmentStatusRequest{Status: model.AppointmentCheckedIn})
	if !errors.Is(err, helper.ErrForbidden) {
		t.Fatalf("update error = %v, want forbidden for scoped doctor query", err)
	}

	var status string
	if err := testPool.QueryRow(ctx, `SELECT status FROM appointments WHERE id = $1`, created.ID).Scan(&status); err != nil {
		t.Fatalf("read appointment status: %v", err)
	}
	if status != model.AppointmentBooked {
		t.Fatalf("status = %q, want booked", status)
	}
}

func TestConcurrentBookingsDoNotExceedQuota(t *testing.T) {
	resetTest(t)
	ctx := context.Background()
	dateText, date := appointmentDate()
	patientA := insertUser(t, "quota-patient-a", "patient")
	patientB := insertUser(t, "quota-patient-b", "patient")
	doctorUserID := insertUser(t, "quota-doctor", "doctor")
	doctorID := insertDoctor(t, doctorUserID, "Quota Doctor")
	scheduleID := insertSchedule(t, doctorID, date, 1)

	type result struct{ err error }
	results := make(chan result, 2)
	for _, patientID := range []int64{patientA, patientB} {
		go func(patientID int64) {
			_, err := newAppointmentService().Create(ctx, model.AuthUser{UserID: patientID, Role: "patient"}, model.CreateAppointmentRequest{
				ScheduleID: scheduleID, AppointmentDate: dateText,
			})
			results <- result{err: err}
		}(patientID)
	}

	successes := 0
	for range 2 {
		if result := <-results; result.err == nil {
			successes++
		} else if !errors.Is(result.err, helper.ErrQuotaExceeded) {
			t.Fatalf("booking error = %v, want quota exceeded or success", result.err)
		}
	}
	if successes != 1 {
		t.Fatalf("successful bookings = %d, want 1", successes)
	}

	var count int
	if err := testPool.QueryRow(ctx, `SELECT COUNT(*) FROM appointments WHERE schedule_id = $1 AND appointment_date = $2`, scheduleID, date).Scan(&count); err != nil {
		t.Fatalf("count appointments: %v", err)
	}
	if count != 1 {
		t.Fatalf("appointments = %d, want 1", count)
	}
}
