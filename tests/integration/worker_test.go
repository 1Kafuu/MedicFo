//go:build integration

package integration

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/hibiken/asynq"

	"medicfo/app/model"
	"medicfo/app/repository"
	"medicfo/app/service"
	"medicfo/config"
	"medicfo/helper"
)

type integrationMailer struct {
	calls int
	last  model.Message
}

func (m *integrationMailer) Send(_ context.Context, msg model.Message) error {
	m.calls++
	m.last = msg
	return nil
}

func uniqueOutboxID() int64 {
	return time.Now().UnixNano()
}

func insertOutboxEvent(t *testing.T, id int64, payload model.AppointmentNotificationEvent) {
	t.Helper()
	raw, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("marshal outbox payload: %v", err)
	}
	_, err = testPool.Exec(context.Background(), `
		INSERT INTO outbox (id, event_type, payload)
		VALUES ($1, $2, $3)`, id, model.EventAppointmentCreated, raw)
	if err != nil {
		t.Fatalf("insert outbox: %v", err)
	}
}

func notificationEvent(patientID int64) model.AppointmentNotificationEvent {
	return model.AppointmentNotificationEvent{
		AppointmentID:   98,
		PatientID:       patientID,
		ScheduleID:      5,
		AppointmentDate: time.Now().UTC().Add(-48 * time.Hour).Format("2006-01-02"),
		QueueNumber:     7,
		Status:          model.AppointmentStatusBooked,
	}
}

func newIntegrationTask(t *testing.T, outboxID int64, event model.AppointmentNotificationEvent) *asynq.Task {
	t.Helper()
	raw, err := json.Marshal(event)
	if err != nil {
		t.Fatalf("marshal task event: %v", err)
	}
	payload, err := json.Marshal(model.NotificationJob{
		OutboxID:  outboxID,
		EventType: model.EventAppointmentCreated,
		Payload:   raw,
	})
	if err != nil {
		t.Fatalf("marshal task: %v", err)
	}
	return asynq.NewTask(model.TaskAppointmentReminder, payload)
}

func newIntegrationRelay() *service.OutboxRelay {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	return service.NewOutboxRelay(
		repository.NewOutboxRelayRepository(testPool),
		repository.NewTxManager(testPool),
		asynq.NewClient(config.RedisOpt()),
		logger,
		time.Second,
		10,
	)
}

func TestWorkerRelayPublishesOutboxWithCanonicalTaskID(t *testing.T) {
	resetTest(t)
	ctx := context.Background()
	outboxID := uniqueOutboxID()
	insertOutboxEvent(t, outboxID, notificationEvent(21))

	client := asynq.NewClient(config.RedisOpt())
	inspector := asynq.NewInspector(config.RedisOpt())
	taskID := fmt.Sprintf("outbox:%d", outboxID)
	_ = inspector.DeleteTask(model.QueueNotifications, taskID)
	t.Cleanup(func() {
		_ = inspector.DeleteTask(model.QueueNotifications, taskID)
		_ = inspector.Close()
		_ = client.Close()
	})

	relay := service.NewOutboxRelay(
		repository.NewOutboxRelayRepository(testPool),
		repository.NewTxManager(testPool),
		client,
		slog.New(slog.NewTextHandler(io.Discard, nil)),
		time.Second,
		10,
	)
	published, err := relay.RelayOnce(ctx)
	if err != nil {
		t.Fatalf("relay: %v", err)
	}
	if published != 1 {
		t.Fatalf("published = %d, want 1", published)
	}

	tasks, err := inspector.ListPendingTasks(model.QueueNotifications)
	if err != nil {
		t.Fatalf("list pending tasks: %v", err)
	}
	found := false
	for _, task := range tasks {
		if task.ID == taskID {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("task %q not found in notifications queue", taskID)
	}

	var publishedAt *time.Time
	if err := testPool.QueryRow(ctx, `SELECT published_at FROM outbox WHERE id = $1`, outboxID).Scan(&publishedAt); err != nil {
		t.Fatalf("read published_at: %v", err)
	}
	if publishedAt == nil {
		t.Fatal("published_at is NULL after successful enqueue")
	}
}

func TestWorkerDeliveryIsIdempotentAcrossDuplicateTasks(t *testing.T) {
	resetTest(t)
	ctx := context.Background()
	patientID := insertUser(t, "worker-patient", "patient")
	outboxID := uniqueOutboxID()
	event := notificationEvent(patientID)
	insertOutboxEvent(t, outboxID, event)

	mailer := &integrationMailer{}
	worker := service.NewNotificationWorker(
		repository.NewUserRepository(testPool),
		repository.NewNotificationRepository(testPool),
		repository.NewTxManager(testPool),
		mailer,
		slog.New(slog.NewTextHandler(io.Discard, nil)),
	)
	task := newIntegrationTask(t, outboxID, event)

	if err := worker.HandleSend(ctx, task); err != nil {
		t.Fatalf("first delivery: %v", err)
	}
	if err := worker.HandleSend(ctx, task); err != nil {
		t.Fatalf("duplicate delivery: %v", err)
	}
	if mailer.calls != 1 {
		t.Fatalf("mailer calls = %d, want 1", mailer.calls)
	}
	if mailer.last.IdempotencyKey != fmt.Sprintf("outbox:%d", outboxID) {
		t.Fatalf("idempotency key = %q", mailer.last.IdempotencyKey)
	}

	var sentAt *time.Time
	var count int
	if err := testPool.QueryRow(ctx, `SELECT COUNT(*), max(sent_at) FROM notifications WHERE outbox_id = $1`, outboxID).Scan(&count, &sentAt); err != nil {
		t.Fatalf("read notification: %v", err)
	}
	if count != 1 || sentAt == nil {
		t.Fatalf("notification count/sent_at = %d/%v, want 1/non-null", count, sentAt)
	}
}

var _ helper.Mailer = (*integrationMailer)(nil)
