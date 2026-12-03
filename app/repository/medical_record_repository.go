package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"medicfo/app/model"
)

type MedicalRecordRepository interface {
	EnsureIndexes(ctx context.Context) error
	Create(ctx context.Context, record model.MedicalRecord) (model.MedicalRecord, error)
	FindByID(ctx context.Context, id string) (model.MedicalRecord, error)
	FindByAppointmentID(ctx context.Context, appointmentID int64) (model.MedicalRecord, error)
	FindByPatientID(ctx context.Context, patientID int64, limit int, before string) ([]model.MedicalRecord, error)
	UpdateByDoctor(ctx context.Context, id string, doctorID int64, req model.UpdateMedicalRecordRequest) (model.MedicalRecord, error)
}

type vitalSignsDocument struct {
	BloodPressure string  `bson:"blood_pressure"`
	Temp          float64 `bson:"temp"`
	HeartRate     int     `bson:"heart_rate"`
}

type prescriptionDocument struct {
	MedicineName string `bson:"medicine_name"`
	Dosage       string `bson:"dosage"`
	Notes        string `bson:"notes"`
}

type labResultDocument struct {
	TestName string `bson:"test_name"`
	Result   string `bson:"result"`
	FileURL  string `bson:"file_url"`
}

type medicalRecordDocument struct {
	ID            bson.ObjectID          `bson:"_id,omitempty"`
	AppointmentID int64                  `bson:"appointment_id"`
	PatientID     int64                  `bson:"patient_id"`
	DoctorID      int64                  `bson:"doctor_id"`
	DoctorName    string                 `bson:"doctor_name"`
	Diagnosis     string                 `bson:"diagnosis"`
	Symptoms      []string               `bson:"symptoms"`
	VitalSigns    vitalSignsDocument     `bson:"vital_signs"`
	Prescriptions []prescriptionDocument `bson:"prescriptions"`
	LabResults    []labResultDocument    `bson:"lab_results"`
	CreatedAt     time.Time              `bson:"created_at"`
}

func toMedicalRecordModel(d medicalRecordDocument) model.MedicalRecord {
	symptoms := d.Symptoms
	if symptoms == nil {
		symptoms = []string{}
	}
	prescriptions := make([]model.Prescription, 0, len(d.Prescriptions))
	for _, p := range d.Prescriptions {
		prescriptions = append(prescriptions, model.Prescription{
			MedicineName: p.MedicineName,
			Dosage:       p.Dosage,
			Notes:        p.Notes,
		})
	}
	labResults := make([]model.LabResult, 0, len(d.LabResults))
	for _, l := range d.LabResults {
		labResults = append(labResults, model.LabResult{
			TestName: l.TestName,
			Result:   l.Result,
			FileURL:  l.FileURL,
		})
	}
	return model.MedicalRecord{
		ID:            d.ID.Hex(),
		AppointmentID: d.AppointmentID,
		PatientID:     d.PatientID,
		DoctorID:      d.DoctorID,
		DoctorName:    d.DoctorName,
		Diagnosis:     d.Diagnosis,
		Symptoms:      symptoms,
		VitalSigns: model.VitalSigns{
			BloodPressure: d.VitalSigns.BloodPressure,
			Temp:          d.VitalSigns.Temp,
			HeartRate:     d.VitalSigns.HeartRate,
		},
		Prescriptions: prescriptions,
		LabResults:    labResults,
		CreatedAt:     d.CreatedAt,
	}
}

func toPrescriptionDocs(items []model.Prescription) []prescriptionDocument {
	docs := make([]prescriptionDocument, 0, len(items))
	for _, p := range items {
		docs = append(docs, prescriptionDocument{
			MedicineName: p.MedicineName,
			Dosage:       p.Dosage,
			Notes:        p.Notes,
		})
	}
	return docs
}

func toLabResultDocs(items []model.LabResult) []labResultDocument {
	docs := make([]labResultDocument, 0, len(items))
	for _, l := range items {
		docs = append(docs, labResultDocument{
			TestName: l.TestName,
			Result:   l.Result,
			FileURL:  l.FileURL,
		})
	}
	return docs
}

type medicalRecordMongoRepository struct {
	coll *mongo.Collection
}

func NewMedicalRecordRepository(db *mongo.Database) MedicalRecordRepository {
	return &medicalRecordMongoRepository{coll: db.Collection("medical_records")}
}

func (r *medicalRecordMongoRepository) EnsureIndexes(ctx context.Context) error {
	_, err := r.coll.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{
			Keys:    bson.D{{Key: "appointment_id", Value: 1}},
			Options: options.Index().SetUnique(true).SetName("medical_record_appointment_unique"),
		},
		{
			Keys:    bson.D{{Key: "patient_id", Value: 1}, {Key: "created_at", Value: -1}},
			Options: options.Index().SetName("medical_record_patient_created_idx"),
		},
		{
			Keys:    bson.D{{Key: "patient_id", Value: 1}, {Key: "_id", Value: -1}},
			Options: options.Index().SetName("medical_record_patient_newest_idx"),
		},
		{
			Keys:    bson.D{{Key: "doctor_id", Value: 1}, {Key: "created_at", Value: -1}},
			Options: options.Index().SetName("medical_record_doctor_created_idx"),
		},
		{
			Keys:    bson.D{{Key: "diagnosis", Value: 1}, {Key: "created_at", Value: -1}},
			Options: options.Index().SetName("medical_record_diagnosis_created_idx"),
		},
	})
	if err != nil {
		return fmt.Errorf("membuat index medical_records: %w", err)
	}
	return nil
}

func (r *medicalRecordMongoRepository) Create(ctx context.Context, record model.MedicalRecord) (model.MedicalRecord, error) {
	symptoms := record.Symptoms
	if symptoms == nil {
		symptoms = []string{}
	}

	doc := medicalRecordDocument{
		ID:            bson.NewObjectID(),
		AppointmentID: record.AppointmentID,
		PatientID:     record.PatientID,
		DoctorID:      record.DoctorID,
		DoctorName:    record.DoctorName,
		Diagnosis:     record.Diagnosis,
		Symptoms:      symptoms,
		VitalSigns: vitalSignsDocument{
			BloodPressure: record.VitalSigns.BloodPressure,
			Temp:          record.VitalSigns.Temp,
			HeartRate:     record.VitalSigns.HeartRate,
		},
		Prescriptions: toPrescriptionDocs(record.Prescriptions),
		LabResults:    toLabResultDocs(record.LabResults),
		CreatedAt:     nowMillis(),
	}

	if _, err := r.coll.InsertOne(ctx, doc); err != nil {
		if mongo.IsDuplicateKeyError(err) {
			return model.MedicalRecord{}, ErrDuplicate
		}
		return model.MedicalRecord{}, fmt.Errorf("menyimpan rekam medis: %w", err)
	}
	return toMedicalRecordModel(doc), nil
}

func (r *medicalRecordMongoRepository) FindByID(ctx context.Context, id string) (model.MedicalRecord, error) {
	oid, err := parseObjectID(id)
	if err != nil {
		return model.MedicalRecord{}, err
	}

	var doc medicalRecordDocument
	if err := r.coll.FindOne(ctx, bson.M{"_id": oid}).Decode(&doc); err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return model.MedicalRecord{}, ErrNotFound
		}
		return model.MedicalRecord{}, fmt.Errorf("mengambil rekam medis: %w", err)
	}
	return toMedicalRecordModel(doc), nil
}

func (r *medicalRecordMongoRepository) FindByAppointmentID(ctx context.Context, appointmentID int64) (model.MedicalRecord, error) {
	var doc medicalRecordDocument
	if err := r.coll.FindOne(ctx, bson.M{"appointment_id": appointmentID}).Decode(&doc); err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return model.MedicalRecord{}, ErrNotFound
		}
		return model.MedicalRecord{}, fmt.Errorf("mengambil rekam medis by appointment: %w", err)
	}
	return toMedicalRecordModel(doc), nil
}

func (r *medicalRecordMongoRepository) FindByPatientID(ctx context.Context, patientID int64, limit int, before string) ([]model.MedicalRecord, error) {
	filter := bson.M{"patient_id": patientID}
	if before != "" {
		oid, err := parseObjectID(before)
		if err != nil {
			return nil, err
		}
		filter["_id"] = bson.M{"$lt": oid}
	}

	opts := options.Find().
		SetSort(bson.D{{Key: "_id", Value: -1}}).
		SetLimit(int64(limit))

	cursor, err := r.coll.Find(ctx, filter, opts)
	if err != nil {
		return nil, fmt.Errorf("mengambil riwayat rekam medis: %w", err)
	}
	defer cursor.Close(ctx)

	var docs []medicalRecordDocument
	if err := cursor.All(ctx, &docs); err != nil {
		return nil, fmt.Errorf("membaca riwayat rekam medis: %w", err)
	}

	result := make([]model.MedicalRecord, 0, len(docs))
	for _, d := range docs {
		result = append(result, toMedicalRecordModel(d))
	}
	return result, nil
}

func (r *medicalRecordMongoRepository) UpdateByDoctor(ctx context.Context, id string, doctorID int64, req model.UpdateMedicalRecordRequest) (model.MedicalRecord, error) {
	oid, err := parseObjectID(id)
	if err != nil {
		return model.MedicalRecord{}, err
	}

	set := bson.M{}
	if req.Diagnosis != nil {
		set["diagnosis"] = *req.Diagnosis
	}
	if req.Symptoms != nil {
		set["symptoms"] = *req.Symptoms
	}
	if req.VitalSigns != nil {
		set["vital_signs"] = vitalSignsDocument{
			BloodPressure: req.VitalSigns.BloodPressure,
			Temp:          req.VitalSigns.Temp,
			HeartRate:     req.VitalSigns.HeartRate,
		}
	}
	if req.Prescriptions != nil {
		set["prescriptions"] = toPrescriptionDocs(*req.Prescriptions)
	}
	if req.LabResults != nil {
		set["lab_results"] = toLabResultDocs(*req.LabResults)
	}

	var doc medicalRecordDocument
	err = r.coll.FindOneAndUpdate(
		ctx,
		bson.M{"_id": oid, "doctor_id": doctorID},
		bson.M{"$set": set},
		options.FindOneAndUpdate().SetReturnDocument(options.After),
	).Decode(&doc)
	if err == nil {
		return toMedicalRecordModel(doc), nil
	}
	if !errors.Is(err, mongo.ErrNoDocuments) {
		return model.MedicalRecord{}, fmt.Errorf("mengubah rekam medis: %w", err)
	}

	count, countErr := r.coll.CountDocuments(ctx, bson.M{"_id": oid})
	if countErr != nil {
		return model.MedicalRecord{}, fmt.Errorf("memeriksa kepemilikan rekam medis: %w", countErr)
	}
	if count == 0 {
		return model.MedicalRecord{}, ErrNotFound
	}
	return model.MedicalRecord{}, ErrNotOwner
}
