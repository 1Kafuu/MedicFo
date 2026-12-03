//go:build integration

package integration_test

import (
	"context"
	"errors"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"medicfo/app/model"
	"medicfo/app/repository"
)

func openTestMongo(t *testing.T) *mongo.Database {
	t.Helper()

	uri := os.Getenv("MONGO_TEST_URI")
	if uri == "" {
		uri = "mongodb://localhost:27017"
	}
	dbName := os.Getenv("MONGO_TEST_DATABASE")
	if dbName == "" {
		dbName = "medicfo_test"
	}
	if !strings.HasSuffix(dbName, "_test") {
		t.Fatalf("MONGO_TEST_DATABASE (%q) must end with _test to protect non-test databases", dbName)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	client, err := mongo.Connect(options.Client().ApplyURI(uri).SetServerSelectionTimeout(5 * time.Second))
	if err != nil {
		t.Fatalf("connect mongodb: %v", err)
	}
	if err := client.Ping(ctx, nil); err != nil {
		_ = client.Disconnect(context.Background())
		t.Fatalf("ping mongodb: %v", err)
	}
	t.Cleanup(func() {
		discCtx, discCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer discCancel()
		_ = client.Disconnect(discCtx)
	})

	return client.Database(dbName)
}

func TestMongoMedicalRecordsAndAnalyticsIntegration(t *testing.T) {
	db := openTestMongo(t)
	ctx := context.Background()

	recordRepo := repository.NewMedicalRecordRepository(db)
	if err := recordRepo.EnsureIndexes(ctx); err != nil {
		t.Fatalf("EnsureIndexes medical_records: %v", err)
	}
	analyticsRepo := repository.NewAnalyticsRepository(db)

	baseID := time.Now().UnixNano()
	apptID1 := baseID + 1
	apptID2 := baseID + 2
	patientID := baseID + 100
	doctorID := baseID + 200

	t.Cleanup(func() {
		_, _ = db.Collection("medical_records").DeleteMany(context.Background(), bson.M{"patient_id": patientID})
	})

	created, err := recordRepo.Create(ctx, model.MedicalRecord{
		AppointmentID: apptID1,
		PatientID:     patientID,
		DoctorID:      doctorID,
		DoctorName:    "dr. Sinta",
		Diagnosis:     "Hypertension",
		Symptoms:      []string{"headache", "dizziness"},
		VitalSigns:    model.VitalSigns{BloodPressure: "140/90", Temp: 36.8, HeartRate: 88},
		Prescriptions: []model.Prescription{{MedicineName: "Amlodipine", Dosage: "1x10mg", Notes: "after meal"}},
		LabResults:    []model.LabResult{{TestName: "CBC", Result: "Normal", FileURL: "https://example.com/cbc.pdf"}},
	})
	if err != nil {
		t.Fatalf("create medical record: %v", err)
	}

	// Duplicate appointment_id rejected by unique index
	_, err = recordRepo.Create(ctx, model.MedicalRecord{
		AppointmentID: apptID1,
		PatientID:     patientID,
		DoctorID:      doctorID,
		DoctorName:    "dr. Sinta",
		Diagnosis:     "Hypertension",
		VitalSigns:    model.VitalSigns{BloodPressure: "140/90", Temp: 36.8, HeartRate: 88},
	})
	if !errors.Is(err, repository.ErrDuplicate) {
		t.Fatalf("duplicate appointment err = %v, want ErrDuplicate", err)
	}

	// Wrong doctor cannot update record
	newDiag := "Migraine"
	_, err = recordRepo.UpdateByDoctor(ctx, created.ID, doctorID+1, model.UpdateMedicalRecordRequest{Diagnosis: &newDiag})
	if !errors.Is(err, repository.ErrNotOwner) {
		t.Fatalf("wrong doctor update err = %v, want ErrNotOwner", err)
	}

	// Owner doctor updates record
	updated, err := recordRepo.UpdateByDoctor(ctx, created.ID, doctorID, model.UpdateMedicalRecordRequest{Diagnosis: &newDiag})
	if err != nil || updated.Diagnosis != newDiag {
		t.Fatalf("owner update = %+v err=%v", updated, err)
	}

	// Second record for same patient
	_, err = recordRepo.Create(ctx, model.MedicalRecord{
		AppointmentID: apptID2,
		PatientID:     patientID,
		DoctorID:      doctorID,
		DoctorName:    "dr. Sinta",
		Diagnosis:     "Migraine",
		VitalSigns:    model.VitalSigns{BloodPressure: "120/80", Temp: 36.5, HeartRate: 76},
	})
	if err != nil {
		t.Fatalf("create second record: %v", err)
	}

	history, err := recordRepo.FindByPatientID(ctx, patientID, 10, "")
	if err != nil || len(history) != 2 {
		t.Fatalf("history len=%d err=%v, want 2", len(history), err)
	}

	// MongoDB Aggregation pipeline check scoped to doctorID
	report, err := analyticsRepo.GetDiagnosisReport(ctx, model.DiagnosisAnalyticsQuery{
		DoctorID: &doctorID,
		Limit:    10,
		Period:   "day",
	})
	if err != nil {
		t.Fatalf("GetDiagnosisReport: %v", err)
	}
	if report.TotalRecords != 2 || report.UniqueDiagnoses != 1 {
		t.Errorf("report summary = %+v, want TotalRecords=2 UniqueDiagnoses=1", report)
	}
	if len(report.Items) != 1 || report.Items[0].Diagnosis != "Migraine" || report.Items[0].Count != 2 {
		t.Errorf("report items = %+v, want [{Migraine 2}]", report.Items)
	}
}

func TestMongoDoctorReviewsConcurrencyAndAggregationIntegration(t *testing.T) {
	db := openTestMongo(t)
	ctx := context.Background()

	reviewRepo := repository.NewReviewRepository(db)
	if err := reviewRepo.EnsureIndexes(ctx); err != nil {
		t.Fatalf("EnsureIndexes doctor_reviews: %v", err)
	}
	analyticsRepo := repository.NewAnalyticsRepository(db)

	baseID := time.Now().UnixNano()
	doctorID := baseID + 300
	patientID := baseID + 400
	voterID := baseID + 500

	t.Cleanup(func() {
		_, _ = db.Collection("doctor_reviews").DeleteMany(context.Background(), bson.M{"doctor_id": doctorID})
	})

	created, err := reviewRepo.Create(ctx, model.DoctorReview{
		DoctorID:        doctorID,
		PatientID:       patientID,
		PatientUsername: "dummy_patient",
		Rating:          5,
		Comment:         "Pelayanan sangat baik dan komunikatif.",
		Tags:            []string{"ramah", "jelas"},
	})
	if err != nil {
		t.Fatalf("create review: %v", err)
	}

	// Duplicate review per doctor+patient rejected by unique index
	_, err = reviewRepo.Create(ctx, model.DoctorReview{
		DoctorID:        doctorID,
		PatientID:       patientID,
		PatientUsername: "dummy_patient",
		Rating:          4,
		Comment:         "Ulasan ganda.",
	})
	if !errors.Is(err, repository.ErrDuplicate) {
		t.Fatalf("duplicate review err = %v, want ErrDuplicate", err)
	}

	// Concurrent helpful vote from same user: exactly 1 succeeds, 9 return ErrAlreadyVoted
	var (
		wg        sync.WaitGroup
		mu        sync.Mutex
		successes int
		dups      int
	)
	for range 10 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, voteErr := reviewRepo.MarkHelpful(ctx, created.ID, voterID)
			mu.Lock()
			defer mu.Unlock()
			if voteErr == nil {
				successes++
			} else if errors.Is(voteErr, repository.ErrAlreadyVoted) {
				dups++
			}
		}()
	}
	wg.Wait()
	if successes != 1 || dups != 9 {
		t.Fatalf("concurrent helpful votes: successes=%d dups=%d, want 1 and 9", successes, dups)
	}

	// Doctor reply
	replied, err := reviewRepo.AddReply(ctx, created.ID, model.ReviewReply{
		UserID: doctorID,
		Body:   "Terima kasih atas ulasannya.",
	})
	if err != nil || len(replied.Replies) != 1 {
		t.Fatalf("AddReply = %+v err=%v", replied, err)
	}

	// Rating aggregation pipeline
	summary, err := analyticsRepo.GetDoctorRatingsReport(ctx, model.RatingAnalyticsQuery{DoctorID: &doctorID})
	if err != nil {
		t.Fatalf("GetDoctorRatingsReport: %v", err)
	}
	if summary.TotalReviews != 1 || summary.AverageRating != 5 || summary.TotalHelpful != 1 {
		t.Errorf("summary = %+v, want TotalReviews=1 AverageRating=5 TotalHelpful=1", summary)
	}
	if summary.Distribution["5"] != 1 {
		t.Errorf("distribution[5] = %d, want 1", summary.Distribution["5"])
	}
}
