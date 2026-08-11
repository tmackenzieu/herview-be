package handlers

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/go-playground/validator/v10"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/herview/herview-be/internal/models"
)

type ContactHandler struct {
	DB       *pgxpool.Pool
	Validate *validator.Validate
}

func NewContactHandler(db *pgxpool.Pool) *ContactHandler {
	return &ContactHandler{
		DB:       db,
		Validate: validator.New(),
	}
}

// Create handles POST /api/contact — the landing page's contact form
// and "Agendar sesión" CTA (Sprint 2).
func (h *ContactHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req models.ContactRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid request body"}`, http.StatusBadRequest)
		return
	}

	if err := h.Validate.Struct(req); err != nil {
		http.Error(w, `{"error":"`+err.Error()+`"}`, http.StatusUnprocessableEntity)
		return
	}

	if h.DB == nil {
		log.Printf("[contact] (no DB configured) new message from %s <%s>", req.Name, req.Email)
		w.WriteHeader(http.StatusAccepted)
		json.NewEncoder(w).Encode(map[string]string{"status": "received"})
		return
	}

	query := `
		INSERT INTO contact_messages (name, email, phone, message)
		VALUES ($1, $2, $3, $4)
		RETURNING id, created_at`

	var msg models.ContactMessage
	err := h.DB.QueryRow(r.Context(), query, req.Name, req.Email, req.Phone, req.Message).
		Scan(&msg.ID, &msg.CreatedAt)
	if err != nil {
		log.Printf("[contact] insert error: %v", err)
		http.Error(w, `{"error":"could not save message"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(msg)
}
