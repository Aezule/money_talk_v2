package auth

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"

	"github.com/aezule/money_talk_Go/domain"
	mongoConnect "github.com/aezule/money_talk_Go/repository/mongo"
)

// Tests d'intégration du MongoStore : ils tournent contre un vrai MongoDB (service de la CI)
// et sont ignorés si MONGODB_URI n'est pas défini.

func newTestMongoStore(t *testing.T) *MongoStore {
	t.Helper()
	if os.Getenv("MONGODB_URI") == "" {
		t.Skip("MONGODB_URI non défini : tests d'intégration Mongo ignorés")
	}
	client, err := mongoConnect.ConnectToMongoDB()
	if err != nil {
		t.Fatalf("connexion Mongo impossible : %v", err)
	}
	db := client.Database("moneytalks_test_auth_" + primitive.NewObjectID().Hex())
	t.Cleanup(func() {
		ctx := context.Background()
		_ = db.Drop(ctx)
		_ = client.Disconnect(ctx)
	})
	store := NewMongoStore(db)
	if err := store.EnsureIndexes(context.Background()); err != nil {
		t.Fatalf("EnsureIndexes : %v", err)
	}
	return store
}

func newUser(email string) domain.User {
	id := primitive.NewObjectID()
	return domain.User{MongoID: id, ID: id.Hex(), Email: email, FirstName: "A", LastName: "B", PasswordHash: []byte("hash")}
}

func TestMongoStore_Users(t *testing.T) {
	store := newTestMongoStore(t)
	ctx := context.Background()
	alice := newUser("alice@example.com")
	if err := store.CreateUser(ctx, alice); err != nil {
		t.Fatalf("CreateUser : %v", err)
	}
	if err := store.CreateUser(ctx, newUser("alice@example.com")); !errors.Is(err, ErrEmailTaken) {
		t.Fatalf("e-mail en double : attendu ErrEmailTaken, reçu %v", err)
	}

	byEmail, err := store.UserByEmail(ctx, "alice@example.com")
	if err != nil || byEmail.ID != alice.ID || string(byEmail.PasswordHash) != "hash" {
		t.Fatalf("UserByEmail : %+v (err %v)", byEmail, err)
	}
	byID, err := store.UserByID(ctx, alice.ID)
	if err != nil || byID.Email != alice.Email {
		t.Fatalf("UserByID : %+v (err %v)", byID, err)
	}
	if _, err := store.UserByEmail(ctx, "inconnu@example.com"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("UserByEmail inconnu : attendu ErrNotFound, reçu %v", err)
	}
	if _, err := store.UserByID(ctx, primitive.NewObjectID().Hex()); !errors.Is(err, ErrNotFound) {
		t.Fatalf("UserByID inconnu : attendu ErrNotFound, reçu %v", err)
	}
}

func TestMongoStore_Sessions(t *testing.T) {
	store := newTestMongoStore(t)
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Millisecond)
	session := domain.Session{TokenHash: hashToken("jeton"), UserID: "u1", CreatedAt: now, ExpiresAt: now.Add(time.Hour)}

	if err := store.CreateSession(ctx, session); err != nil {
		t.Fatalf("CreateSession : %v", err)
	}
	got, err := store.SessionByTokenHash(ctx, session.TokenHash)
	if err != nil || got.UserID != "u1" || !got.ExpiresAt.Equal(session.ExpiresAt) {
		t.Fatalf("SessionByTokenHash : %+v (err %v)", got, err)
	}
	if err := store.DeleteSession(ctx, session.TokenHash); err != nil {
		t.Fatalf("DeleteSession : %v", err)
	}
	if _, err := store.SessionByTokenHash(ctx, session.TokenHash); !errors.Is(err, ErrNotFound) {
		t.Fatalf("session supprimée : attendu ErrNotFound, reçu %v", err)
	}
}
