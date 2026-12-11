package transactions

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

func newTestStore(t *testing.T) *MongoStore {
	t.Helper()
	if os.Getenv("MONGODB_URI") == "" {
		t.Skip("MONGODB_URI non défini : tests d'intégration Mongo ignorés")
	}
	client, err := mongoConnect.ConnectToMongoDB()
	if err != nil {
		t.Fatalf("connexion Mongo impossible : %v", err)
	}
	coll := client.Database("moneytalks_test").Collection("transactions_" + primitive.NewObjectID().Hex())
	t.Cleanup(func() {
		ctx := context.Background()
		_ = coll.Drop(ctx)
		_ = client.Disconnect(ctx)
	})
	return NewMongoStore(coll)
}

func newTransaction(desc string, recurring bool, date time.Time) domain.Transaction {
	id := primitive.NewObjectID()
	return domain.Transaction{
		MongoID:     id,
		ID:          id.Hex(),
		UserID:      testUser,
		Amount:      1000,
		Type:        "expense",
		Date:        date,
		Description: desc,
		IsRecurring: recurring,
	}
}

func TestMongoStore_CRUD(t *testing.T) {
	store := newTestStore(t)
	ctx := context.Background()
	older := newTransaction("loyer", true, time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC))
	newer := newTransaction("courses", false, time.Date(2026, 10, 1, 0, 0, 0, 0, time.UTC))
	for _, tx := range []domain.Transaction{older, newer} {
		if err := store.Create(ctx, tx); err != nil {
			t.Fatalf("Create : %v", err)
		}
	}

	all, err := store.List(ctx, testUser, false)
	if err != nil || len(all) != 2 || all[0].ID != newer.ID {
		t.Fatalf("List : attendu 2 transactions triées par date décroissante, reçu %+v (err %v)", all, err)
	}

	recurring, err := store.List(ctx, testUser, true)
	if err != nil || len(recurring) != 1 || recurring[0].ID != older.ID {
		t.Fatalf("List récurrentes : reçu %+v (err %v)", recurring, err)
	}

	got, err := store.Get(ctx, testUser, older.ID)
	if err != nil || got.Description != "loyer" {
		t.Fatalf("Get : reçu %+v (err %v)", got, err)
	}

	date := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	in := domain.TransactionInput{Amount: 4200, Type: "income", Date: &date, Description: "prime"}
	updatedAt := time.Date(2026, 11, 2, 0, 0, 0, 0, time.UTC)
	if _, err := store.Update(ctx, otherUser, older.ID, in, updatedAt); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Update par un autre utilisateur : attendu ErrNotFound, reçu %v", err)
	}
	updated, err := store.Update(ctx, testUser, older.ID, in, updatedAt)
	if err != nil || updated.Amount != 4200 || updated.Type != "income" || updated.IsRecurring || !updated.UpdatedAt.Equal(updatedAt) {
		t.Fatalf("Update : reçu %+v (err %v)", updated, err)
	}
	if updated.ID != older.ID || updated.UserID != testUser {
		t.Fatalf("Update ne doit pas toucher à l'identité : %+v", updated)
	}

	if others, _ := store.List(ctx, otherUser, false); len(others) != 0 {
		t.Fatalf("List d'un autre utilisateur : attendu vide, reçu %+v", others)
	}
	if _, err := store.Get(ctx, otherUser, newer.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Get par un autre utilisateur : attendu ErrNotFound, reçu %v", err)
	}
	if err := store.Delete(ctx, otherUser, newer.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Delete par un autre utilisateur : attendu ErrNotFound, reçu %v", err)
	}

	if err := store.Delete(ctx, testUser, older.ID); err != nil {
		t.Fatalf("Delete : %v", err)
	}
	if _, err := store.Get(ctx, testUser, older.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Get après Delete : attendu ErrNotFound, reçu %v", err)
	}
}

func TestMongoStore_NotFound(t *testing.T) {
	store := newTestStore(t)
	ctx := context.Background()
	missing := primitive.NewObjectID().Hex()
	date := time.Now()
	in := domain.TransactionInput{Amount: 1, Type: "expense", Date: &date}

	if _, err := store.Get(ctx, testUser, missing); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Get : attendu ErrNotFound, reçu %v", err)
	}
	if _, err := store.Update(ctx, testUser, missing, in, date); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Update : attendu ErrNotFound, reçu %v", err)
	}
	if err := store.Delete(ctx, testUser, missing); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Delete : attendu ErrNotFound, reçu %v", err)
	}
}

func TestMongoStore_EmptyListIsNotNil(t *testing.T) {
	items, err := newTestStore(t).List(context.Background(), testUser, false)
	if err != nil || items == nil || len(items) != 0 {
		t.Fatalf("attendu une liste vide non nil, reçu %#v (err %v)", items, err)
	}
}
