package helper

import (
	"bufio"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"medicfo/app/model"
)

func TestLogMailerDeduplicatesIdempotencyKey(t *testing.T) {
	path := filepath.Join(t.TempDir(), "mail.log")
	mailer, err := NewLogMailer(path, 0, 0)
	if err != nil {
		t.Fatalf("NewLogMailer: %v", err)
	}
	msg := model.Message{To: "patient@test.local", Subject: "Reminder", Body: "Queue 7", IdempotencyKey: "outbox:42"}

	if err := mailer.Send(context.Background(), msg); err != nil {
		t.Fatalf("first send: %v", err)
	}
	if err := mailer.Send(context.Background(), msg); err != nil {
		t.Fatalf("duplicate send: %v", err)
	}

	file, err := os.Open(path)
	if err != nil {
		t.Fatalf("open mail log: %v", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	var lines []map[string]string
	for scanner.Scan() {
		var line map[string]string
		if err := json.Unmarshal(scanner.Bytes(), &line); err != nil {
			t.Fatalf("decode mail log: %v", err)
		}
		lines = append(lines, line)
	}
	if err := scanner.Err(); err != nil {
		t.Fatalf("read mail log: %v", err)
	}
	if len(lines) != 1 {
		t.Fatalf("mail log lines = %d, want 1", len(lines))
	}
	if lines[0]["idempotencyKey"] != "outbox:42" {
		t.Fatalf("idempotencyKey = %q, want outbox:42", lines[0]["idempotencyKey"])
	}
}
