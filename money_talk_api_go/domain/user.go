package domain

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// User est un compte. Le hash du mot de passe et l'_id Mongo ne sont jamais sérialisés en JSON.
type User struct {
	MongoID      primitive.ObjectID `json:"-" bson:"_id,omitempty"`
	ID           string             `json:"id" bson:"id"`
	Email        string             `json:"email" bson:"email"`
	FirstName    string             `json:"firstName" bson:"firstName"`
	LastName     string             `json:"lastName" bson:"lastName"`
	PasswordHash []byte             `json:"-" bson:"passwordHash"`
	CreatedAt    time.Time          `json:"createdAt" bson:"createdAt"`
}

// Session relie un jeton de session à un utilisateur. Seule l'empreinte SHA-256 du jeton est stockée :
// une fuite de la base ne permet pas de réutiliser les sessions.
type Session struct {
	TokenHash string    `bson:"tokenHash"`
	UserID    string    `bson:"userId"`
	CreatedAt time.Time `bson:"createdAt"`
	ExpiresAt time.Time `bson:"expiresAt"`
}
