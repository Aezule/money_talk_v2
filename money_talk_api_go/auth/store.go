// Package auth gère les comptes et les sessions : inscription, connexion, déconnexion et
// protection des routes par un cookie de session HttpOnly.
package auth

import (
	"context"
	"errors"

	"github.com/aezule/money_talk_Go/domain"
)

// ErrNotFound est renvoyée quand l'utilisateur ou la session n'existe pas.
var ErrNotFound = errors.New("not found")

// ErrEmailTaken est renvoyée quand l'e-mail est déjà associé à un compte.
var ErrEmailTaken = errors.New("email already registered")

// Store abstrait la persistance des comptes et des sessions (Mongo en production, mémoire en test).
type Store interface {
	CreateUser(ctx context.Context, u domain.User) error
	UserByEmail(ctx context.Context, email string) (domain.User, error)
	UserByID(ctx context.Context, id string) (domain.User, error)
	CreateSession(ctx context.Context, s domain.Session) error
	SessionByTokenHash(ctx context.Context, tokenHash string) (domain.Session, error)
	DeleteSession(ctx context.Context, tokenHash string) error
}
