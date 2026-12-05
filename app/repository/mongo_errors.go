package repository

import (
	"context"
	"errors"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

var (
	ErrInvalidID             = errors.New("format id tidak valid")
	ErrNotOwner              = errors.New("bukan pemilik data")
	ErrOwnReview             = errors.New("tidak boleh menilai ulasan sendiri")
	ErrAlreadyVoted          = errors.New("sudah pernah menilai ulasan ini")
	ErrReplyLimit            = errors.New("jumlah balasan sudah mencapai batas")
	ErrDependencyUnavailable = errors.New("dependency database belum tersedia")
)

// nowMillis membulatkan waktu ke milidetik agar konsisten dengan presisi BSON Date.
func nowMillis() time.Time {
	return time.Now().UTC().Truncate(time.Millisecond)
}

func parseObjectID(id string) (bson.ObjectID, error) {
	oid, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return bson.ObjectID{}, ErrInvalidID
	}
	return oid, nil
}

// IsMongoConnectionError mendeteksi kegagalan jaringan, timeout, atau server selection MongoDB.
func IsMongoConnectionError(err error) bool {
	if err == nil {
		return false
	}
	return errors.Is(err, context.DeadlineExceeded) ||
		errors.Is(err, context.Canceled) ||
		mongo.IsTimeout(err) ||
		mongo.IsNetworkError(err)
}
