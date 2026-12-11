package auth

import (
	"errors"
	"net/http"
	"net/mail"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"golang.org/x/crypto/bcrypt"

	"github.com/aezule/money_talk_Go/domain"
)

// CookieName est le cookie de session : HttpOnly (illisible en JavaScript, donc hors de portée
// d'un XSS), Secure et SameSite=Strict (jamais envoyé par une requête venant d'un autre site).
const CookieName = "mt_session"

// errInternal est le seul message renvoyé sur une erreur interne : aucun détail ne fuit.
const errInternal = "internal error"

const userIDKey = "auth.userID"

// bcrypt ignore tout au-delà de 72 octets : on refuse plutôt que de tronquer en silence.
const maxPasswordBytes = 72

const (
	defaultSessionTTL  = 7 * 24 * time.Hour
	defaultBcryptCost  = 12
	maxLoginFailures   = 5
	loginFailureWindow = 15 * time.Minute
)

// Config règle les sessions ; une valeur nulle prend la valeur par défaut.
type Config struct {
	SessionTTL time.Duration
	BcryptCost int
}

// Handler expose /auth/* et le middleware RequireAuth.
type Handler struct {
	store     Store
	cfg       Config
	dummyHash []byte
	limiter   *loginLimiter
	now       func() time.Time
}

type registerInput struct {
	Email     string `json:"email" binding:"required,max=254"`
	Password  string `json:"password" binding:"required,min=8"`
	FirstName string `json:"firstName" binding:"required,max=100"`
	LastName  string `json:"lastName" binding:"required,max=100"`
}

type loginInput struct {
	Email    string `json:"email" binding:"required,max=254"`
	Password string `json:"password" binding:"required"`
}

// apiError suit le schéma Error du contrat.
type apiError struct {
	StatusCode int    `json:"statusCode"`
	Message    string `json:"message"`
}

func abort(c *gin.Context, status int, message string) {
	c.AbortWithStatusJSON(status, apiError{StatusCode: status, Message: message})
}

func NewHandler(store Store, cfg Config) *Handler {
	if cfg.SessionTTL <= 0 {
		cfg.SessionTTL = defaultSessionTTL
	}
	if cfg.BcryptCost == 0 {
		cfg.BcryptCost = defaultBcryptCost
	}
	// Hash factice comparé quand l'e-mail est inconnu : la réponse prend le même temps
	// qu'un mauvais mot de passe, ce qui évite de deviner les comptes existants.
	// Il est dérivé d'une valeur aléatoire : aucun mot de passe ne peut lui correspondre.
	randomValue, _, err := newSessionToken()
	if err != nil {
		panic(err)
	}
	dummy, err := bcrypt.GenerateFromPassword([]byte(randomValue), cfg.BcryptCost)
	if err != nil {
		panic(err)
	}
	return &Handler{
		store:     store,
		cfg:       cfg,
		dummyHash: dummy,
		limiter:   newLoginLimiter(maxLoginFailures, loginFailureWindow),
		now:       time.Now,
	}
}

// Register déclare les routes publiques (inscription, connexion, déconnexion) et la route
// protégée /auth/me.
func (h *Handler) Register(public, protected gin.IRouter) {
	public.POST("/auth/register", h.register)
	public.POST("/auth/login", h.login)
	public.POST("/auth/logout", h.logout)
	protected.GET("/auth/me", h.me)
}

// RequireAuth n'admet que les requêtes portant une session valide et non expirée.
func (h *Handler) RequireAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		session, err := h.currentSession(c)
		switch {
		case errors.Is(err, ErrNotFound):
			abort(c, http.StatusUnauthorized, "authentication required")
			return
		case err != nil:
			abort(c, http.StatusInternalServerError, errInternal)
			return
		}
		c.Set(userIDKey, session.UserID)
		c.Next()
	}
}

// UserID renvoie l'identifiant de l'utilisateur authentifié (posé par RequireAuth).
func UserID(c *gin.Context) string {
	return c.GetString(userIDKey)
}

func (h *Handler) currentSession(c *gin.Context) (domain.Session, error) {
	token, err := c.Cookie(CookieName)
	if err != nil || token == "" {
		return domain.Session{}, ErrNotFound
	}
	session, err := h.store.SessionByTokenHash(c.Request.Context(), hashToken(token))
	if err != nil {
		return session, err
	}
	if !h.now().Before(session.ExpiresAt) {
		return session, ErrNotFound
	}
	return session, nil
}

func (h *Handler) register(c *gin.Context) {
	var in registerInput
	if err := c.ShouldBindJSON(&in); err != nil || len(in.Password) > maxPasswordBytes || !validEmail(in.Email) {
		abort(c, http.StatusBadRequest, "invalid registration data")
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), h.cfg.BcryptCost)
	if err != nil {
		abort(c, http.StatusInternalServerError, errInternal)
		return
	}
	u := domain.User{MongoID: primitive.NewObjectID(), PasswordHash: hash, CreatedAt: h.now().UTC()}
	u.ID = u.MongoID.Hex()
	u.Email = normalizeEmail(in.Email)
	u.FirstName = strings.TrimSpace(in.FirstName)
	u.LastName = strings.TrimSpace(in.LastName)

	err = h.store.CreateUser(c.Request.Context(), u)
	switch {
	case errors.Is(err, ErrEmailTaken):
		abort(c, http.StatusConflict, "email already registered")
	case err != nil:
		abort(c, http.StatusInternalServerError, errInternal)
	default:
		h.startSession(c, u, http.StatusCreated)
	}
}

func (h *Handler) login(c *gin.Context) {
	var in loginInput
	if err := c.ShouldBindJSON(&in); err != nil || len(in.Password) > maxPasswordBytes {
		abort(c, http.StatusBadRequest, "invalid login data")
		return
	}
	email := normalizeEmail(in.Email)
	if h.limiter.blocked(email, h.now()) {
		abort(c, http.StatusTooManyRequests, "too many failed attempts, retry later")
		return
	}
	u, err := h.store.UserByEmail(c.Request.Context(), email)
	if err != nil && !errors.Is(err, ErrNotFound) {
		abort(c, http.StatusInternalServerError, errInternal)
		return
	}
	hash := h.dummyHash
	if err == nil {
		hash = u.PasswordHash
	}
	if bcrypt.CompareHashAndPassword(hash, []byte(in.Password)) != nil || err != nil {
		h.limiter.fail(email, h.now())
		abort(c, http.StatusUnauthorized, "invalid email or password")
		return
	}
	h.limiter.reset(email)
	h.startSession(c, u, http.StatusOK)
}

func (h *Handler) logout(c *gin.Context) {
	if token, err := c.Cookie(CookieName); err == nil && token != "" {
		if err := h.store.DeleteSession(c.Request.Context(), hashToken(token)); err != nil {
			abort(c, http.StatusInternalServerError, errInternal)
			return
		}
	}
	h.setCookie(c, "", -1)
	c.Status(http.StatusNoContent)
}

func (h *Handler) me(c *gin.Context) {
	u, err := h.store.UserByID(c.Request.Context(), UserID(c))
	switch {
	case errors.Is(err, ErrNotFound):
		abort(c, http.StatusUnauthorized, "authentication required")
	case err != nil:
		abort(c, http.StatusInternalServerError, errInternal)
	default:
		c.JSON(http.StatusOK, u)
	}
}

// startSession ouvre une nouvelle session (nouveau jeton à chaque connexion : pas de fixation
// de session), invalide l'éventuelle session précédente et pose le cookie.
func (h *Handler) startSession(c *gin.Context, u domain.User, status int) {
	if previous, err := c.Cookie(CookieName); err == nil && previous != "" {
		_ = h.store.DeleteSession(c.Request.Context(), hashToken(previous))
	}
	token, tokenHash, err := newSessionToken()
	if err != nil {
		abort(c, http.StatusInternalServerError, errInternal)
		return
	}
	now := h.now().UTC()
	session := domain.Session{TokenHash: tokenHash, UserID: u.ID, CreatedAt: now, ExpiresAt: now.Add(h.cfg.SessionTTL)}
	if err := h.store.CreateSession(c.Request.Context(), session); err != nil {
		abort(c, http.StatusInternalServerError, errInternal)
		return
	}
	h.setCookie(c, token, int(h.cfg.SessionTTL.Seconds()))
	c.JSON(status, u)
}

func (h *Handler) setCookie(c *gin.Context, value string, maxAge int) {
	http.SetCookie(c.Writer, &http.Cookie{
		Name:     CookieName,
		Value:    value,
		Path:     "/",
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteStrictMode,
	})
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

// validEmail vérifie l'adresse une fois normalisée (les espaces saisis autour sont tolérés) et
// refuse les formes « Nom <adresse> ».
func validEmail(email string) bool {
	normalized := normalizeEmail(email)
	addr, err := mail.ParseAddress(normalized)
	return err == nil && addr.Address == normalized
}
