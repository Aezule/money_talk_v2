package domain

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// Transaction est une opération financière (montant en centimes).
// ID est l'identifiant public (champ "id" en base) ; l'_id Mongo n'est jamais exposé.
type Transaction struct {
	MongoID     primitive.ObjectID `json:"-" bson:"_id,omitempty"`
	ID          string             `json:"ID" bson:"id"`
	UserID      string             `json:"userId" bson:"userId"`
	CategoryID  *string            `json:"categoryId,omitempty" bson:"categoryId,omitempty"`
	Amount      int64              `json:"amount" bson:"amount"`
	Type        string             `json:"type" bson:"type"`
	Date        time.Time          `json:"date" bson:"date"`
	Description string             `json:"description" bson:"description"`
	IsRecurring bool               `json:"isRecurring" bson:"isRecurring"`
	CreatedAt   time.Time          `json:"createdAt" bson:"createdAt"`
	UpdatedAt   time.Time          `json:"updatedAt" bson:"updatedAt"`
}

// TransactionInput est le corps attendu en création et en mise à jour (contrat OpenAPI).
type TransactionInput struct {
	CategoryID  *string    `json:"categoryId"`
	Amount      int64      `json:"amount" binding:"required,gt=0"`
	Type        string     `json:"type" binding:"required,oneof=expense income"`
	Date        *time.Time `json:"date" binding:"required"`
	Description string     `json:"description" binding:"max=255"`
	IsRecurring bool       `json:"isRecurring"`
}

// ApplyTo recopie les champs modifiables de l'entrée dans la transaction.
func (in TransactionInput) ApplyTo(t *Transaction) {
	t.CategoryID = in.CategoryID
	t.Amount = in.Amount
	t.Type = in.Type
	t.Date = in.Date.UTC()
	t.Description = in.Description
	t.IsRecurring = in.IsRecurring
}
