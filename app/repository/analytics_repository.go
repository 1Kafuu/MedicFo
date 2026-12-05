package repository

import (
	"context"
	"fmt"
	"math"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"

	"medicfo/app/model"
)

type AnalyticsRepository interface {
	GetDiagnosisReport(ctx context.Context, q model.DiagnosisAnalyticsQuery) (model.DiagnosisReport, error)
	GetDoctorRatingsReport(ctx context.Context, q model.RatingAnalyticsQuery) (model.DoctorRatingsReport, error)
}

type analyticsMongoRepository struct {
	records *mongo.Collection
	reviews *mongo.Collection
}

func NewAnalyticsRepository(db *mongo.Database) AnalyticsRepository {
	return &analyticsMongoRepository{
		records: db.Collection("medical_records"),
		reviews: db.Collection("doctor_reviews"),
	}
}

func buildCreatedAtFilter(from, to *time.Time) bson.M {
	if from == nil && to == nil {
		return nil
	}
	cond := bson.M{}
	if from != nil {
		cond["$gte"] = *from
	}
	if to != nil {
		cond["$lt"] = *to
	}
	return cond
}

func (r *analyticsMongoRepository) GetDiagnosisReport(ctx context.Context, q model.DiagnosisAnalyticsQuery) (model.DiagnosisReport, error) {
	dateFormat := "%Y-%m-%d"
	periodUnit := "day"
	if q.Period == "month" {
		dateFormat = "%Y-%m"
		periodUnit = "month"
	}

	match := bson.M{}
	if q.DoctorID != nil {
		match["doctor_id"] = *q.DoctorID
	}
	if createdFilter := buildCreatedAtFilter(q.From, q.To); createdFilter != nil {
		match["created_at"] = createdFilter
	}

	pipeline := mongo.Pipeline{}
	if len(match) > 0 {
		pipeline = append(pipeline, bson.D{{Key: "$match", Value: match}})
	}
	pipeline = append(pipeline, bson.D{{Key: "$facet", Value: bson.M{
		"summary": bson.A{
			bson.M{"$group": bson.M{
				"_id":           nil,
				"total_records": bson.M{"$sum": 1},
				"diagnoses":     bson.M{"$addToSet": "$diagnosis"},
			}},
			bson.M{"$project": bson.M{
				"total_records":    1,
				"unique_diagnoses": bson.M{"$size": "$diagnoses"},
			}},
		},
		"items": bson.A{
			bson.M{"$group": bson.M{
				"_id":   "$diagnosis",
				"count": bson.M{"$sum": 1},
			}},
			bson.M{"$sort": bson.D{{Key: "count", Value: -1}, {Key: "_id", Value: 1}}},
			bson.M{"$limit": int64(q.Limit)},
		},
		"period_recap": bson.A{
			bson.M{"$group": bson.M{
				"_id": bson.M{
					"period":    bson.M{"$dateToString": bson.M{"format": dateFormat, "date": "$created_at"}},
					"diagnosis": "$diagnosis",
				},
				"count": bson.M{"$sum": 1},
			}},
			bson.M{"$sort": bson.D{{Key: "_id.period", Value: -1}, {Key: "count", Value: -1}, {Key: "_id.diagnosis", Value: 1}}},
			bson.M{"$limit": int64(100)},
		},
	}}})

	cursor, err := r.records.Aggregate(ctx, pipeline)
	if err != nil {
		return model.DiagnosisReport{}, fmt.Errorf("agregasi diagnosis: %w", err)
	}
	defer cursor.Close(ctx)

	var out []struct {
		Summary []struct {
			TotalRecords    int `bson:"total_records"`
			UniqueDiagnoses int `bson:"unique_diagnoses"`
		} `bson:"summary"`
		Items []struct {
			Diagnosis string `bson:"_id"`
			Count     int    `bson:"count"`
		} `bson:"items"`
		PeriodRecap []struct {
			ID struct {
				Period    string `bson:"period"`
				Diagnosis string `bson:"diagnosis"`
			} `bson:"_id"`
			Count int `bson:"count"`
		} `bson:"period_recap"`
	}
	if err := cursor.All(ctx, &out); err != nil {
		return model.DiagnosisReport{}, fmt.Errorf("membaca hasil agregasi diagnosis: %w", err)
	}

	report := model.DiagnosisReport{
		PeriodUnit:  periodUnit,
		Items:       []model.DiagnosisStat{},
		PeriodRecap: []model.PeriodDiagnosisStat{},
	}
	if len(out) == 0 {
		return report, nil
	}
	if len(out[0].Summary) > 0 {
		report.TotalRecords = out[0].Summary[0].TotalRecords
		report.UniqueDiagnoses = out[0].Summary[0].UniqueDiagnoses
	}
	for _, item := range out[0].Items {
		report.Items = append(report.Items, model.DiagnosisStat{
			Diagnosis: item.Diagnosis,
			Count:     item.Count,
		})
	}
	for _, p := range out[0].PeriodRecap {
		report.PeriodRecap = append(report.PeriodRecap, model.PeriodDiagnosisStat{
			Period:    p.ID.Period,
			Diagnosis: p.ID.Diagnosis,
			Count:     p.Count,
		})
	}
	return report, nil
}

func (r *analyticsMongoRepository) GetDoctorRatingsReport(ctx context.Context, q model.RatingAnalyticsQuery) (model.DoctorRatingsReport, error) {
	match := bson.M{}
	if q.DoctorID != nil {
		match["doctor_id"] = *q.DoctorID
	}
	if createdFilter := buildCreatedAtFilter(q.From, q.To); createdFilter != nil {
		match["created_at"] = createdFilter
	}

	pipeline := mongo.Pipeline{}
	if len(match) > 0 {
		pipeline = append(pipeline, bson.D{{Key: "$match", Value: match}})
	}
	pipeline = append(pipeline, bson.D{{Key: "$facet", Value: bson.M{
		"overall": bson.A{
			bson.M{"$group": bson.M{
				"_id":            nil,
				"total_reviews":  bson.M{"$sum": 1},
				"average_rating": bson.M{"$avg": "$rating"},
				"total_helpful":  bson.M{"$sum": "$helpful_count"},
			}},
		},
		"distribution": bson.A{
			bson.M{"$group": bson.M{
				"_id":   "$rating",
				"total": bson.M{"$sum": 1},
			}},
		},
		"by_doctor": bson.A{
			bson.M{"$group": bson.M{
				"_id":            "$doctor_id",
				"review_count":   bson.M{"$sum": 1},
				"average_rating": bson.M{"$avg": "$rating"},
				"helpful_total":  bson.M{"$sum": "$helpful_count"},
				"r1":             bson.M{"$sum": bson.M{"$cond": bson.A{bson.M{"$eq": bson.A{"$rating", 1}}, 1, 0}}},
				"r2":             bson.M{"$sum": bson.M{"$cond": bson.A{bson.M{"$eq": bson.A{"$rating", 2}}, 1, 0}}},
				"r3":             bson.M{"$sum": bson.M{"$cond": bson.A{bson.M{"$eq": bson.A{"$rating", 3}}, 1, 0}}},
				"r4":             bson.M{"$sum": bson.M{"$cond": bson.A{bson.M{"$eq": bson.A{"$rating", 4}}, 1, 0}}},
				"r5":             bson.M{"$sum": bson.M{"$cond": bson.A{bson.M{"$eq": bson.A{"$rating", 5}}, 1, 0}}},
			}},
			bson.M{"$sort": bson.D{{Key: "average_rating", Value: -1}, {Key: "review_count", Value: -1}, {Key: "_id", Value: 1}}},
		},
		"top_tags": bson.A{
			bson.M{"$unwind": "$tags"},
			bson.M{"$group": bson.M{
				"_id":   "$tags",
				"total": bson.M{"$sum": 1},
			}},
			bson.M{"$sort": bson.D{{Key: "total", Value: -1}, {Key: "_id", Value: 1}}},
			bson.M{"$limit": int64(10)},
		},
	}}})

	cursor, err := r.reviews.Aggregate(ctx, pipeline)
	if err != nil {
		return model.DoctorRatingsReport{}, fmt.Errorf("agregasi rating dokter: %w", err)
	}
	defer cursor.Close(ctx)

	var out []struct {
		Overall []struct {
			TotalReviews  int     `bson:"total_reviews"`
			AverageRating float64 `bson:"average_rating"`
			TotalHelpful  int     `bson:"total_helpful"`
		} `bson:"overall"`
		Distribution []struct {
			Rating int `bson:"_id"`
			Total  int `bson:"total"`
		} `bson:"distribution"`
		ByDoctor []struct {
			DoctorID      int64   `bson:"_id"`
			ReviewCount   int     `bson:"review_count"`
			AverageRating float64 `bson:"average_rating"`
			HelpfulTotal  int     `bson:"helpful_total"`
			R1            int     `bson:"r1"`
			R2            int     `bson:"r2"`
			R3            int     `bson:"r3"`
			R4            int     `bson:"r4"`
			R5            int     `bson:"r5"`
		} `bson:"by_doctor"`
		TopTags []struct {
			Tag   string `bson:"_id"`
			Total int    `bson:"total"`
		} `bson:"top_tags"`
	}
	if err := cursor.All(ctx, &out); err != nil {
		return model.DoctorRatingsReport{}, fmt.Errorf("membaca hasil agregasi rating dokter: %w", err)
	}

	report := model.DoctorRatingsReport{
		Distribution: emptyRatingDistribution(),
		Doctors:      []model.DoctorRatingItem{},
		TopTags:      []model.TagCount{},
	}
	if len(out) == 0 {
		return report, nil
	}

	if len(out[0].Overall) > 0 {
		report.TotalReviews = out[0].Overall[0].TotalReviews
		report.AverageRating = roundTwoDecimals(out[0].Overall[0].AverageRating)
		report.TotalHelpful = out[0].Overall[0].TotalHelpful
	}
	for _, d := range out[0].Distribution {
		if d.Rating >= 1 && d.Rating <= 5 {
			report.Distribution[fmt.Sprintf("%d", d.Rating)] = d.Total
		}
	}
	for _, doc := range out[0].ByDoctor {
		report.Doctors = append(report.Doctors, model.DoctorRatingItem{
			DoctorID:      doc.DoctorID,
			ReviewCount:   doc.ReviewCount,
			AverageRating: roundTwoDecimals(doc.AverageRating),
			HelpfulTotal:  doc.HelpfulTotal,
			Distribution: map[string]int{
				"1": doc.R1,
				"2": doc.R2,
				"3": doc.R3,
				"4": doc.R4,
				"5": doc.R5,
			},
		})
	}
	for _, tag := range out[0].TopTags {
		report.TopTags = append(report.TopTags, model.TagCount{
			Tag:   tag.Tag,
			Total: tag.Total,
		})
	}
	return report, nil
}

func emptyRatingDistribution() map[string]int {
	return map[string]int{"1": 0, "2": 0, "3": 0, "4": 0, "5": 0}
}

func roundTwoDecimals(v float64) float64 {
	return math.Round(v*100) / 100
}
