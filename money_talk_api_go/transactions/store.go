package transactions

import (
	"context"
	"errors"
	"time"

	"github.com/aezule/money_talk_Go/domain"
)

// ErrNotFound est renvoyée quand aucune transaction ne correspond à l'identifiant.
var ErrNotFound = errors.New("transaction not found")

// Store abstrait la persistance des transactions (Mongo en production, mémoire en test).
type Store interface {
	List(ctx context.Context, onlyRecurring bool) ([]domain.Transaction, error)
	Get(ctx context.Context, id string) (domain.Transaction, error)
	Create(ctx context.Context, t domain.Transaction) error
	Update(ctx context.Context, id string, in domain.TransactionInput, updatedAt time.Time) (domain.Transaction, error)
	Delete(ctx context.Context, id string) error
}
