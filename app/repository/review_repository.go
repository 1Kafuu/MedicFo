package repository

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"medicfo/app/model"
)

const MaxRepliesPerReview = 50

type ReviewRepository interface {
	EnsureIndexes(ctx context.Context) error
	Create(ctx context.Context, review model.DoctorReview) (model.DoctorReview, error)
	FindByID(ctx context.Context, id string) (model.DoctorReview, error)
	FindByDoctor(ctx context.Context, q model.ReviewQuery) ([]model.DoctorReview, error)
	FindByPatient(ctx context.Context, patientID int64, limit int, before string) ([]model.DoctorReview, error)
	AddReply(ctx context.Context, id string, reply model.ReviewReply) (model.DoctorReview, error)
	MarkHelpful(ctx context.Context, id string, userID int64) (model.DoctorReview, error)
}

type reviewReplyDocument struct {
	ID        bson.ObjectID `bson:"_id"`
	UserID    int64         `bson:"user_id"`
	Body      string        `bson:"body"`
	CreatedAt time.Time     `bson:"created_at"`
}

type doctorReviewDocument struct {
	ID              bson.ObjectID         `bson:"_id,omitempty"`
	DoctorID        int64                 `bson:"doctor_id"`
	PatientID       int64                 `bson:"patient_id"`
	PatientUsername string                `bson:"patient_username"`
	Rating          int                   `bson:"rating"`
	Comment         string                `bson:"comment"`
	Tags            []string              `bson:"tags"`
	Replies         []reviewReplyDocument `bson:"replies"`
	HelpfulCount    int                   `bson:"helpful_count"`
	HelpfulBy       []int64               `bson:"helpful_by"`
	CreatedAt       time.Time             `bson:"created_at"`
}

func toDoctorReviewModel(d doctorReviewDocument) model.DoctorReview {
	tags := d.Tags
	if tags == nil {
		tags = []string{}
	}
	replies := make([]model.ReviewReply, 0, len(d.Replies))
	for _, rp := range d.Replies {
		replies = append(replies, model.ReviewReply{
			ID:        rp.ID.Hex(),
			UserID:    rp.UserID,
			Body:      rp.Body,
			CreatedAt: rp.CreatedAt,
		})
	}
	return model.DoctorReview{
		ID:              d.ID.Hex(),
		DoctorID:        d.DoctorID,
		PatientID:       d.PatientID,
		PatientUsername: d.PatientUsername,
		Rating:          d.Rating,
		Comment:         d.Comment,
		Tags:            tags,
		Replies:         replies,
		HelpfulCount:    d.HelpfulCount,
		CreatedAt:       d.CreatedAt,
	}
}

type reviewMongoRepository struct {
	coll *mongo.Collection
}

func NewReviewRepository(db *mongo.Database) ReviewRepository {
	return &reviewMongoRepository{coll: db.Collection("doctor_reviews")}
}

func (r *reviewMongoRepository) EnsureIndexes(ctx context.Context) error {
	_, err := r.coll.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{
			// 1 pasien hanya boleh memberi 1 ulasan untuk 1 dokter.
			Keys:    bson.D{{Key: "doctor_id", Value: 1}, {Key: "patient_id", Value: 1}},
			Options: options.Index().SetUnique(true).SetName("doctor_patient_unique"),
		},
		{
			Keys:    bson.D{{Key: "doctor_id", Value: 1}, {Key: "_id", Value: -1}},
			Options: options.Index().SetName("doctor_newest_idx"),
		},
		{
			Keys:    bson.D{{Key: "doctor_id", Value: 1}, {Key: "rating", Value: -1}},
			Options: options.Index().SetName("doctor_rating_idx"),
		},
		{
			Keys:    bson.D{{Key: "doctor_id", Value: 1}, {Key: "tags", Value: 1}},
			Options: options.Index().SetName("doctor_tags_idx"),
		},
		{
			Keys:    bson.D{{Key: "patient_id", Value: 1}, {Key: "_id", Value: -1}},
			Options: options.Index().SetName("patient_reviews_idx"),
		},
	})
	if err != nil {
		return fmt.Errorf("membuat index doctor_reviews: %w", err)
	}
	return nil
}

func (r *reviewMongoRepository) Create(ctx context.Context, rv model.DoctorReview) (model.DoctorReview, error) {
	tags := rv.Tags
	if tags == nil {
		tags = []string{}
	}

	doc := doctorReviewDocument{
		ID:              bson.NewObjectID(),
		DoctorID:        rv.DoctorID,
		PatientID:       rv.PatientID,
		PatientUsername: rv.PatientUsername,
		Rating:          rv.Rating,
		Comment:         rv.Comment,
		Tags:            tags,
		Replies:         []reviewReplyDocument{},
		HelpfulCount:    0,
		HelpfulBy:       []int64{},
		CreatedAt:       nowMillis(),
	}

	if _, err := r.coll.InsertOne(ctx, doc); err != nil {
		if mongo.IsDuplicateKeyError(err) {
			return model.DoctorReview{}, ErrDuplicate
		}
		return model.DoctorReview{}, fmt.Errorf("menyimpan ulasan dokter: %w", err)
	}
	return toDoctorReviewModel(doc), nil
}

func (r *reviewMongoRepository) FindByID(ctx context.Context, id string) (model.DoctorReview, error) {
	oid, err := parseObjectID(id)
	if err != nil {
		return model.DoctorReview{}, err
	}

	var doc doctorReviewDocument
	err = r.coll.FindOne(
		ctx,
		bson.M{"_id": oid},
		options.FindOne().SetProjection(bson.M{"helpful_by": 0}),
	).Decode(&doc)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return model.DoctorReview{}, ErrNotFound
		}
		return model.DoctorReview{}, fmt.Errorf("mengambil ulasan dokter: %w", err)
	}
	return toDoctorReviewModel(doc), nil
}

func (r *reviewMongoRepository) FindByDoctor(ctx context.Context, q model.ReviewQuery) ([]model.DoctorReview, error) {
	filter := bson.M{"doctor_id": q.DoctorID}
	if q.Tag != "" {
		filter["tags"] = q.Tag
	}
	if q.Before != "" {
		beforeOID, err := parseObjectID(q.Before)
		if err != nil {
			return nil, err
		}
		filter["_id"] = bson.M{"$lt": beforeOID}
	}

	return r.findMany(ctx, filter, q.Limit)
}

func (r *reviewMongoRepository) FindByPatient(ctx context.Context, patientID int64, limit int, before string) ([]model.DoctorReview, error) {
	filter := bson.M{"patient_id": patientID}
	if before != "" {
		beforeOID, err := parseObjectID(before)
		if err != nil {
			return nil, err
		}
		filter["_id"] = bson.M{"$lt": beforeOID}
	}

	return r.findMany(ctx, filter, limit)
}

func (r *reviewMongoRepository) findMany(ctx context.Context, filter bson.M, limit int) ([]model.DoctorReview, error) {
	opts := options.Find().
		SetSort(bson.D{{Key: "_id", Value: -1}}).
		SetLimit(int64(limit)).
		SetProjection(bson.M{"helpful_by": 0})

	cursor, err := r.coll.Find(ctx, filter, opts)
	if err != nil {
		return nil, fmt.Errorf("mengambil daftar ulasan: %w", err)
	}
	defer cursor.Close(ctx)

	var docs []doctorReviewDocument
	if err := cursor.All(ctx, &docs); err != nil {
		return nil, fmt.Errorf("membaca daftar ulasan: %w", err)
	}

	result := make([]model.DoctorReview, 0, len(docs))
	for _, d := range docs {
		result = append(result, toDoctorReviewModel(d))
	}
	return result, nil
}

func (r *reviewMongoRepository) AddReply(ctx context.Context, id string, reply model.ReviewReply) (model.DoctorReview, error) {
	oid, err := parseObjectID(id)
	if err != nil {
		return model.DoctorReview{}, err
	}

	replyDoc := reviewReplyDocument{
		ID:        bson.NewObjectID(),
		UserID:    reply.UserID,
		Body:      reply.Body,
		CreatedAt: nowMillis(),
	}

	limitField := "replies." + strconv.Itoa(MaxRepliesPerReview-1)
	var updated doctorReviewDocument
	err = r.coll.FindOneAndUpdate(
		ctx,
		bson.M{"_id": oid, limitField: bson.M{"$exists": false}},
		bson.M{"$push": bson.M{"replies": replyDoc}},
		options.FindOneAndUpdate().
			SetReturnDocument(options.After).
			SetProjection(bson.M{"helpful_by": 0}),
	).Decode(&updated)
	if err == nil {
		return toDoctorReviewModel(updated), nil
	}
	if !errors.Is(err, mongo.ErrNoDocuments) {
		return model.DoctorReview{}, fmt.Errorf("menambah balasan ulasan: %w", err)
	}

	count, countErr := r.coll.CountDocuments(ctx, bson.M{"_id": oid})
	if countErr != nil {
		return model.DoctorReview{}, fmt.Errorf("memeriksa ulasan: %w", countErr)
	}
	if count == 0 {
		return model.DoctorReview{}, ErrNotFound
	}
	return model.DoctorReview{}, ErrReplyLimit
}

func (r *reviewMongoRepository) MarkHelpful(ctx context.Context, id string, userID int64) (model.DoctorReview, error) {
	oid, err := parseObjectID(id)
	if err != nil {
		return model.DoctorReview{}, err
	}

	var updated doctorReviewDocument
	err = r.coll.FindOneAndUpdate(
		ctx,
		bson.M{
			"_id":        oid,
			"patient_id": bson.M{"$ne": userID},
			"helpful_by": bson.M{"$ne": userID},
		},
		bson.M{
			"$addToSet": bson.M{"helpful_by": userID},
			"$inc":      bson.M{"helpful_count": 1},
		},
		options.FindOneAndUpdate().
			SetReturnDocument(options.After).
			SetProjection(bson.M{"helpful_by": 0}),
	).Decode(&updated)
	if err == nil {
		return toDoctorReviewModel(updated), nil
	}
	if !errors.Is(err, mongo.ErrNoDocuments) {
		return model.DoctorReview{}, fmt.Errorf("menandai ulasan helpful: %w", err)
	}

	var current struct {
		PatientID int64 `bson:"patient_id"`
	}
	err = r.coll.FindOne(
		ctx,
		bson.M{"_id": oid},
		options.FindOne().SetProjection(bson.M{"patient_id": 1}),
	).Decode(&current)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return model.DoctorReview{}, ErrNotFound
		}
		return model.DoctorReview{}, fmt.Errorf("memeriksa status ulasan: %w", err)
	}
	if current.PatientID == userID {
		return model.DoctorReview{}, ErrOwnReview
	}
	return model.DoctorReview{}, ErrAlreadyVoted
}
