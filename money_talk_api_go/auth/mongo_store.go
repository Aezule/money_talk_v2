package auth

import (
	"context"
	"errors"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"github.com/aezule/money_talk_Go/domain"
)

// MongoStore stocke les comptes (collection users) et les sessions (collection sessions).
type MongoStore struct {
	users    *mongo.Collection
	sessions *mongo.Collection
}

func NewMongoStore(db *mongo.Database) *MongoStore {
	return &MongoStore{users: db.Collection("users"), sessions: db.Collection("sessions")}
}

// EnsureIndexes crée les index : e-mail et id uniques, jeton unique et suppression automatique
// des sessions expirées (index TTL).
func (s *MongoStore) EnsureIndexes(ctx context.Context) error {
	// Une instance d'options par index : le driver y inscrit le nom généré de l'index.
	unique := func() *options.IndexOptions { return options.Index().SetUnique(true) }
	_, err := s.users.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{Keys: bson.D{{Key: "email", Value: 1}}, Options: unique()},
		{Keys: bson.D{{Key: "id", Value: 1}}, Options: unique()},
	})
	if err != nil {
		return err
	}
	_, err = s.sessions.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{Keys: bson.D{{Key: "tokenHash", Value: 1}}, Options: unique()},
		{Keys: bson.D{{Key: "expiresAt", Value: 1}}, Options: options.Index().SetExpireAfterSeconds(0)},
	})
	return err
}

func findOne[T any](ctx context.Context, coll *mongo.Collection, filter bson.M) (T, error) {
	var v T
	err := coll.FindOne(ctx, filter).Decode(&v)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return v, ErrNotFound
	}
	return v, err
}

func (s *MongoStore) CreateUser(ctx context.Context, u domain.User) error {
	_, err := s.users.InsertOne(ctx, u)
	if mongo.IsDuplicateKeyError(err) {
		return ErrEmailTaken
	}
	return err
}

func (s *MongoStore) UserByEmail(ctx context.Context, email string) (domain.User, error) {
	return findOne[domain.User](ctx, s.users, bson.M{"email": email})
}

func (s *MongoStore) UserByID(ctx context.Context, id string) (domain.User, error) {
	return findOne[domain.User](ctx, s.users, bson.M{"id": id})
}

func (s *MongoStore) CreateSession(ctx context.Context, session domain.Session) error {
	_, err := s.sessions.InsertOne(ctx, session)
	return err
}

func (s *MongoStore) SessionByTokenHash(ctx context.Context, tokenHash string) (domain.Session, error) {
	return findOne[domain.Session](ctx, s.sessions, bson.M{"tokenHash": tokenHash})
}

func (s *MongoStore) DeleteSession(ctx context.Context, tokenHash string) error {
	_, err := s.sessions.DeleteOne(ctx, bson.M{"tokenHash": tokenHash})
	return err
}
