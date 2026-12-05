package service

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"testing"

	"github.com/hibiken/asynq"

	"medicfo/app/model"
	"medicfo/app/repository"
	"medicfo/helper"
)

type fakeUserRepo struct {
	user     model.User
	notFound bool
}

func (f *fakeUserRepo) WithTx(repository.DBTX) repository.UserRepository        { return f }
func (f *fakeUserRepo) Create(context.Context, model.User) (model.User, error)  { return f.user, nil }
func (f *fakeUserRepo) FindByEmail(context.Context, string) (model.User, error) { return f.user, nil }
func (f *fakeUserRepo) FindByID(context.Context, int64) (model.User, error) {
	if f.notFound {
		return model.User{}, repository.ErrNotFound
	}
	return f.user, nil
}

type fakeNotificationRepo struct {
	claimed  bool
	sent     bool
	calls    int
	total    int
	countErr error
}

func (f *fakeNotificationRepo) WithTx(repository.DBTX) repository.NotificationRepository { return f }
func (f *fakeNotificationRepo) Claim(context.Context, model.Notification) (bool, bool, error) {
	f.calls++
	return f.claimed, f.sent, nil
}
func (f *fakeNotificationRepo) MarkSent(context.Context, int64) error { return nil }
func (f *fakeNotificationRepo) FindByUser(context.Context, int64, int) ([]model.Notification, error) {
	return nil, nil
}
func (f *fakeNotificationRepo) Count(context.Context) (int, error) { return f.total, f.countErr }

type fakeMailer struct {
	calls int
	last  model.Message
	err   error
}

func (f *fakeMailer) Send(_ context.Context, msg model.Message) error {
	f.calls++
	f.last = msg
	return f.err
}

func newNotificationTask(t *testing.T, outboxID int64, eventType string, event model.AppointmentNotificationEvent) *asynq.Task {
	t.Helper()
	rawEvent, err := json.Marshal(event)
	if err != nil {
		t.Fatal(err)
	}
	payload, err := json.Marshal(model.NotificationJob{
		OutboxID: outboxID, EventType: eventType, Payload: rawEvent,
	})
	if err != nil {
		t.Fatal(err)
	}
	return asynq.NewTask(model.TaskAppointmentReminder, payload)
}

func newTestWorker(users repository.UserRepository, notifications repository.NotificationRepository, mailer helper.Mailer) *NotificationWorker {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	return NewNotificationWorker(users, notifications, fakeTxOnce{}, mailer, logger)
}

func validNotificationEvent() model.AppointmentNotificationEvent {
	return model.AppointmentNotificationEvent{
		PatientID: 21, AppointmentID: 98, ScheduleID: 5,
		AppointmentDate: "2026-11-26", QueueNumber: 7,
		Status: model.AppointmentStatusBooked,
	}
}

func TestHandleSendSendsOnceWithStableIdempotencyKey(t *testing.T) {
	users := &fakeUserRepo{user: model.User{ID: 21, Email: "budi@mail.com"}}
	notifications := &fakeNotificationRepo{claimed: true}
	mailer := &fakeMailer{}
	worker := newTestWorker(users, notifications, mailer)

	if err := worker.HandleSend(context.Background(), newNotificationTask(t, 9, model.EventAppointmentCreated, validNotificationEvent())); err != nil {
		t.Fatalf("HandleSend: %v", err)
	}
	if mailer.calls != 1 || notifications.calls != 1 {
		t.Errorf("mailer=%d claim=%d, want 1 and 1", mailer.calls, notifications.calls)
	}
	if mailer.last.IdempotencyKey != "outbox:9" {
		t.Errorf("idempotency key = %q, want outbox:9", mailer.last.IdempotencyKey)
	}
}

func TestHandleSendSkipsAlreadySentNotification(t *testing.T) {
	users := &fakeUserRepo{user: model.User{ID: 21, Email: "budi@mail.com"}}
	notifications := &fakeNotificationRepo{sent: true}
	mailer := &fakeMailer{}
	worker := newTestWorker(users, notifications, mailer)

	if err := worker.HandleSend(context.Background(), newNotificationTask(t, 9, model.EventAppointmentCreated, validNotificationEvent())); err != nil {
		t.Fatalf("HandleSend: %v", err)
	}
	if mailer.calls != 0 {
		t.Errorf("mailer calls = %d, want 0 for sent notification", mailer.calls)
	}
}

func TestHandleSendPermanentFailureSkipsRetry(t *testing.T) {
	users := &fakeUserRepo{user: model.User{ID: 21, Email: "budi@mail.com"}}
	notifications := &fakeNotificationRepo{claimed: true}
	mailer := &fakeMailer{err: helper.ErrPermanentDelivery}
	worker := newTestWorker(users, notifications, mailer)

	err := worker.HandleSend(context.Background(), newNotificationTask(t, 9, model.EventAppointmentCreated, validNotificationEvent()))
	if !errors.Is(err, asynq.SkipRetry) {
		t.Fatalf("err = %v, want SkipRetry", err)
	}
}

func TestHandleSendTransientFailureAllowsRetry(t *testing.T) {
	users := &fakeUserRepo{user: model.User{ID: 21, Email: "budi@mail.com"}}
	notifications := &fakeNotificationRepo{claimed: true}
	mailer := &fakeMailer{err: errors.New("smtp sedang down")}
	worker := newTestWorker(users, notifications, mailer)

	err := worker.HandleSend(context.Background(), newNotificationTask(t, 9, model.EventAppointmentCreated, validNotificationEvent()))
	if err == nil || errors.Is(err, asynq.SkipRetry) {
		t.Fatalf("err = %v, want retryable error", err)
	}
}

func TestHandleSendUnknownUserSkipsRetry(t *testing.T) {
	users := &fakeUserRepo{notFound: true}
	notifications := &fakeNotificationRepo{}
	mailer := &fakeMailer{}
	worker := newTestWorker(users, notifications, mailer)

	err := worker.HandleSend(context.Background(), newNotificationTask(t, 9, model.EventAppointmentCreated, validNotificationEvent()))
	if !errors.Is(err, asynq.SkipRetry) {
		t.Fatalf("err = %v, want SkipRetry", err)
	}
	if mailer.calls != 0 || notifications.calls != 0 {
		t.Error("unknown user must not send or claim")
	}
}
