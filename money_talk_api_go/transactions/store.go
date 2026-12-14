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
// Toutes les lectures et écritures sont limitées aux transactions de userID : la transaction
// d'un autre utilisateur est introuvable (ErrNotFound), jamais accessible.
type Store interface {
	List(ctx context.Context, userID string, onlyRecurring bool) ([]domain.Transaction, error)
	Get(ctx context.Context, userID, id string) (domain.Transaction, error)
	Create(ctx context.Context, t domain.Transaction) error
	Update(ctx context.Context, userID, id string, in domain.TransactionInput, updatedAt time.Time) (domain.Transaction, error)
	Delete(ctx context.Context, userID, id string) error
}
