package transactions

import (
	"context"
	"errors"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"github.com/aezule/money_talk_Go/domain"
)

// MongoStore stocke les transactions dans une collection MongoDB.
type MongoStore struct {
	coll *mongo.Collection
}

func NewMongoStore(coll *mongo.Collection) *MongoStore {
	return &MongoStore{coll: coll}
}

func (s *MongoStore) List(ctx context.Context, onlyRecurring bool) ([]domain.Transaction, error) {
	filter := bson.M{}
	if onlyRecurring {
		filter["isRecurring"] = true
	}
	sortByDateDesc := options.Find().SetSort(bson.D{{Key: "date", Value: -1}})
	cursor, err := s.coll.Find(ctx, filter, sortByDateDesc)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	items := []domain.Transaction{}
	if err := cursor.All(ctx, &items); err != nil {
		return nil, err
	}
	return items, nil
}

func (s *MongoStore) Get(ctx context.Context, id string) (domain.Transaction, error) {
	var t domain.Transaction
	err := s.coll.FindOne(ctx, bson.M{"id": id}).Decode(&t)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return t, ErrNotFound
	}
	return t, err
}

func (s *MongoStore) Create(ctx context.Context, t domain.Transaction) error {
	_, err := s.coll.InsertOne(ctx, t)
	return err
}

func (s *MongoStore) Update(ctx context.Context, id string, in domain.TransactionInput, updatedAt time.Time) (domain.Transaction, error) {
	var t domain.Transaction
	in.ApplyTo(&t)
	set := bson.D{
		{Key: "categoryId", Value: t.CategoryID},
		{Key: "amount", Value: t.Amount},
		{Key: "type", Value: t.Type},
		{Key: "date", Value: t.Date},
		{Key: "description", Value: t.Description},
		{Key: "isRecurring", Value: t.IsRecurring},
		{Key: "updatedAt", Value: updatedAt},
	}
	after := options.FindOneAndUpdate().SetReturnDocument(options.After)
	err := s.coll.FindOneAndUpdate(ctx, bson.M{"id": id}, bson.M{"$set": set}, after).Decode(&t)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return t, ErrNotFound
	}
	return t, err
}

func (s *MongoStore) Delete(ctx context.Context, id string) error {
	res, err := s.coll.DeleteOne(ctx, bson.M{"id": id})
	if err != nil {
		return err
	}
	if res.DeletedCount == 0 {
		return ErrNotFound
	}
	return nil
}
