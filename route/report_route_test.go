package route

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"

	"medicfo/app/model"
	"medicfo/app/service"
	"medicfo/helper"
)

type fakeReportRepo struct {
	rows   []model.AppointmentReport
	err    error
	called bool
}

func (f *fakeReportRepo) ListAppointmentsByDate(_ context.Context, _ string) ([]model.AppointmentReport, error) {
	f.called = true
	return f.rows, f.err
}

func newReportTestApp(repo *fakeReportRepo) *fiber.App {
	app := fiber.New(fiber.Config{ErrorHandler: ErrorHandler})
	app.Get("/reports/appointments", listAppointmentReport(service.NewReportService(repo)))
	return app
}

func TestReportHandlerJSON(t *testing.T) {
	repo := &fakeReportRepo{rows: []model.AppointmentReport{{
		QueueNumber: 7,
		PatientName: "Budi",
		DoctorName:  "dr. Sinta",
		Status:      "completed",
		CheckedInAt: "2026-11-26T08:14:00Z",
	}}}
	req := httptest.NewRequest(http.MethodGet, "/reports/appointments?date=2026-11-26", nil)
	req.Header.Set(fiber.HeaderAccept, fiber.MIMEApplicationJSON)

	resp, err := newReportTestApp(repo).Test(req, -1)
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, ingin 200", resp.StatusCode)
	}
	if got := resp.Header.Get(fiber.HeaderContentType); !strings.HasPrefix(got, fiber.MIMEApplicationJSON) {
		t.Errorf("Content-Type = %q, ingin awalan %q", got, fiber.MIMEApplicationJSON)
	}

	var body struct {
		Success bool                      `json:"success"`
		Data    []model.AppointmentReport `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if !body.Success {
		t.Error("success = false, ingin true")
	}
	if len(body.Data) != 1 || body.Data[0].QueueNumber != 7 {
		t.Errorf("data = %+v, ingin satu baris queue 7", body.Data)
	}
}

func TestReportHandlerCSV(t *testing.T) {
	repo := &fakeReportRepo{rows: []model.AppointmentReport{{
		QueueNumber: 7,
		PatientName: "Budi, Santoso",
		DoctorName:  "dr. Sinta",
		Status:      "completed",
		CheckedInAt: "",
	}}}
	req := httptest.NewRequest(http.MethodGet, "/reports/appointments?date=2026-11-26", nil)
	req.Header.Set(fiber.HeaderAccept, helper.FormatCSV)

	resp, err := newReportTestApp(repo).Test(req, -1)
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, ingin 200", resp.StatusCode)
	}
	if got := resp.Header.Get(fiber.HeaderContentType); !strings.HasPrefix(got, helper.FormatCSV) {
		t.Errorf("Content-Type = %q, ingin awalan %q", got, helper.FormatCSV)
	}
	if got := resp.Header.Get(fiber.HeaderContentDisposition); !strings.Contains(got, "attachment") {
		t.Errorf("Content-Disposition = %q, ingin attachment", got)
	}

	records, err := csv.NewReader(resp.Body).ReadAll()
	if err != nil {
		t.Fatalf("CSV tidak valid: %v", err)
	}
	want := [][]string{
		{"queue_number", "patient_name", "doctor_name", "status", "checked_in_at"},
		{"7", "Budi, Santoso", "dr. Sinta", "completed", ""},
	}
	if len(records) != len(want) {
		t.Fatalf("jumlah baris = %d, ingin %d", len(records), len(want))
	}
	for i := range want {
		for j := range want[i] {
			if records[i][j] != want[i][j] {
				t.Errorf("baris %d kolom %d = %q, ingin %q", i, j, records[i][j], want[i][j])
			}
		}
	}
}

func TestReportHandlerUnsupportedFormat(t *testing.T) {
	repo := &fakeReportRepo{}
	req := httptest.NewRequest(http.MethodGet, "/reports/appointments?date=2026-11-26", nil)
	req.Header.Set(fiber.HeaderAccept, "application/xml")

	resp, err := newReportTestApp(repo).Test(req, -1)
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNotAcceptable {
		t.Fatalf("status = %d, ingin 406", resp.StatusCode)
	}
	var body struct {
		Errors helper.ErrorDetail `json:"errors"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if body.Errors.Code != "NOT_ACCEPTABLE" {
		t.Errorf("errors.code = %q, ingin NOT_ACCEPTABLE", body.Errors.Code)
	}
	if repo.called {
		t.Error("format tidak didukung tidak boleh menjalankan query")
	}
}

func TestReportHandlerInvalidDate(t *testing.T) {
	repo := &fakeReportRepo{}
	req := httptest.NewRequest(http.MethodGet, "/reports/appointments?date=26-11-2026", nil)
	req.Header.Set(fiber.HeaderAccept, fiber.MIMEApplicationJSON)

	resp, err := newReportTestApp(repo).Test(req, -1)
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d, ingin 400", resp.StatusCode)
	}
	var body struct {
		Errors helper.ErrorDetail `json:"errors"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if body.Errors.Code != "VALIDATION_ERROR" {
		t.Errorf("errors.code = %q, ingin VALIDATION_ERROR", body.Errors.Code)
	}
	if repo.called {
		t.Error("tanggal tidak valid tidak boleh menjalankan query")
	}
}
