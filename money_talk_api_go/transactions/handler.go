package transactions

import (
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson/primitive"

	"github.com/aezule/money_talk_Go/auth"
	"github.com/aezule/money_talk_Go/domain"
)

// Handler expose les routes /transactions décrites dans openapi.yaml. Il doit être monté
// derrière auth.RequireAuth : chaque requête agit pour le compte de l'utilisateur connecté.
type Handler struct {
	store  Store
	userID func(*gin.Context) string
}

func NewHandler(store Store) *Handler {
	return &Handler{store: store, userID: auth.UserID}
}

// Register déclare les routes sur le routeur fourni (un groupe protégé).
func (h *Handler) Register(r gin.IRouter) {
	r.GET("/transactions", h.list)
	r.POST("/transactions", h.create)
	r.GET("/transactions/recurring", h.listRecurring)
	r.GET("/transactions/:id", h.get)
	r.PUT("/transactions/:id", h.update)
	r.DELETE("/transactions/:id", h.delete)
}

// apiError suit le schéma Error du contrat.
type apiError struct {
	StatusCode int    `json:"statusCode"`
	Message    string `json:"message"`
}

func abort(c *gin.Context, status int, message string) {
	c.AbortWithStatusJSON(status, apiError{StatusCode: status, Message: message})
}

func (h *Handler) list(c *gin.Context) {
	h.respondList(c, false)
}

func (h *Handler) listRecurring(c *gin.Context) {
	h.respondList(c, true)
}

func (h *Handler) respondList(c *gin.Context, onlyRecurring bool) {
	items, err := h.store.List(c.Request.Context(), h.userID(c), onlyRecurring)
	if h.failed(c, err) {
		return
	}
	c.JSON(http.StatusOK, items)
}

func (h *Handler) get(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	t, err := h.store.Get(c.Request.Context(), h.userID(c), id)
	if h.failed(c, err) {
		return
	}
	c.JSON(http.StatusOK, t)
}

func (h *Handler) create(c *gin.Context) {
	in, ok := bindInput(c)
	if !ok {
		return
	}
	now := time.Now().UTC()
	t := domain.Transaction{UserID: h.userID(c), CreatedAt: now, UpdatedAt: now}
	t.MongoID = primitive.NewObjectID()
	t.ID = t.MongoID.Hex()
	in.ApplyTo(&t)
	if h.failed(c, h.store.Create(c.Request.Context(), t)) {
		return
	}
	c.JSON(http.StatusCreated, t)
}

func (h *Handler) update(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	in, ok := bindInput(c)
	if !ok {
		return
	}
	t, err := h.store.Update(c.Request.Context(), h.userID(c), id, in, time.Now().UTC())
	if h.failed(c, err) {
		return
	}
	c.JSON(http.StatusOK, t)
}

func (h *Handler) delete(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	if h.failed(c, h.store.Delete(c.Request.Context(), h.userID(c), id)) {
		return
	}
	c.Status(http.StatusOK)
}

// pathID valide l'identifiant (hexadécimal de 24 caractères) passé dans l'URL.
func pathID(c *gin.Context) (string, bool) {
	id := c.Param("id")
	if !primitive.IsValidObjectID(id) {
		abort(c, http.StatusBadRequest, "invalid transaction id")
		return "", false
	}
	return id, true
}

func bindInput(c *gin.Context) (domain.TransactionInput, bool) {
	var in domain.TransactionInput
	if err := c.ShouldBindJSON(&in); err != nil {
		abort(c, http.StatusBadRequest, "invalid transaction body")
		return in, false
	}
	return in, true
}

// failed traduit une erreur du store en réponse HTTP ; renvoie true si la requête est terminée.
func (h *Handler) failed(c *gin.Context, err error) bool {
	switch {
	case err == nil:
		return false
	case errors.Is(err, ErrNotFound):
		abort(c, http.StatusNotFound, "transaction not found")
	default:
		abort(c, http.StatusInternalServerError, "internal error")
	}
	return true
}
