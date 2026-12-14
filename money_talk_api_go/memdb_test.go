package main

import (
	"context"
	"sync"
	"time"

	"github.com/aezule/money_talk_Go/auth"
	"github.com/aezule/money_talk_Go/domain"
	"github.com/aezule/money_talk_Go/transactions"
)

// memDB implémente auth.Store et transactions.Store en mémoire, pour tester l'API complète
// (middlewares + authentification + handlers) sans MongoDB.
type memDB struct {
	mu           sync.Mutex
	users        map[string]domain.User
	sessions     map[string]domain.Session
	transactions map[string]domain.Transaction
}

var (
	_ auth.Store         = (*memDB)(nil)
	_ transactions.Store = (*memDB)(nil)
)

func newMemDB() *memDB {
	return &memDB{
		users:        map[string]domain.User{},
		sessions:     map[string]domain.Session{},
		transactions: map[string]domain.Transaction{},
	}
}

func (db *memDB) CreateUser(_ context.Context, u domain.User) error {
	db.mu.Lock()
	defer db.mu.Unlock()
	for _, existing := range db.users {
		if existing.Email == u.Email {
			return auth.ErrEmailTaken
		}
	}
	db.users[u.ID] = u
	return nil
}

func (db *memDB) UserByEmail(_ context.Context, email string) (domain.User, error) {
	db.mu.Lock()
	defer db.mu.Unlock()
	for _, u := range db.users {
		if u.Email == email {
			return u, nil
		}
	}
	return domain.User{}, auth.ErrNotFound
}

func (db *memDB) UserByID(_ context.Context, id string) (domain.User, error) {
	db.mu.Lock()
	defer db.mu.Unlock()
	if u, ok := db.users[id]; ok {
		return u, nil
	}
	return domain.User{}, auth.ErrNotFound
}

func (db *memDB) CreateSession(_ context.Context, s domain.Session) error {
	db.mu.Lock()
	defer db.mu.Unlock()
	db.sessions[s.TokenHash] = s
	return nil
}

func (db *memDB) SessionByTokenHash(_ context.Context, tokenHash string) (domain.Session, error) {
	db.mu.Lock()
	defer db.mu.Unlock()
	if s, ok := db.sessions[tokenHash]; ok {
		return s, nil
	}
	return domain.Session{}, auth.ErrNotFound
}

func (db *memDB) DeleteSession(_ context.Context, tokenHash string) error {
	db.mu.Lock()
	defer db.mu.Unlock()
	delete(db.sessions, tokenHash)
	return nil
}

func (db *memDB) List(_ context.Context, userID string, onlyRecurring bool) ([]domain.Transaction, error) {
	db.mu.Lock()
	defer db.mu.Unlock()
	out := []domain.Transaction{}
	for _, t := range db.transactions {
		if t.UserID == userID && (!onlyRecurring || t.IsRecurring) {
			out = append(out, t)
		}
	}
	return out, nil
}

func (db *memDB) Get(_ context.Context, userID, id string) (domain.Transaction, error) {
	db.mu.Lock()
	defer db.mu.Unlock()
	if t, ok := db.transactions[id]; ok && t.UserID == userID {
		return t, nil
	}
	return domain.Transaction{}, transactions.ErrNotFound
}

func (db *memDB) Create(_ context.Context, t domain.Transaction) error {
	db.mu.Lock()
	defer db.mu.Unlock()
	db.transactions[t.ID] = t
	return nil
}

func (db *memDB) Update(_ context.Context, userID, id string, in domain.TransactionInput, updatedAt time.Time) (domain.Transaction, error) {
	db.mu.Lock()
	defer db.mu.Unlock()
	t, ok := db.transactions[id]
	if !ok || t.UserID != userID {
		return domain.Transaction{}, transactions.ErrNotFound
	}
	in.ApplyTo(&t)
	t.UpdatedAt = updatedAt
	db.transactions[id] = t
	return t, nil
}

func (db *memDB) Delete(_ context.Context, userID, id string) error {
	db.mu.Lock()
	defer db.mu.Unlock()
	if t, ok := db.transactions[id]; !ok || t.UserID != userID {
		return transactions.ErrNotFound
	}
	delete(db.transactions, id)
	return nil
}
