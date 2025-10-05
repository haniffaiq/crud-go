package transaction

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

type Handler struct{ svc *Service }

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

// sebelumnya: func (h *Handler) Register(r chi.Router)
func (h *Handler) Register(r chi.Router,
	authMW func(http.Handler) http.Handler,
	adminOnly func(http.Handler) http.Handler,
) {
	r.Route("/v1/transactions", func(r chi.Router) {
		// write routes (admin only)
		r.With(authMW, adminOnly).Post("/", h.create)
		r.With(authMW, adminOnly).Put("/{id}", h.update)
		r.With(authMW, adminOnly).Delete("/{id}", h.delete)

		// read routes (bebas, atau pakai authMW kalau mau proteksi)
		r.Get("/", h.list)
		r.Get("/{id}", h.get)
		// kalau mau read juga butuh login:
		// r.With(authMW).Get("/", h.list)
		// r.With(authMW).Get("/{id}", h.get)
	})
}

type createReq struct {
	Date        string   `json:"date"` // RFC3339
	Description string   `json:"description"`
	Category    string   `json:"category"`
	Type        string   `json:"type"` // MASUK|KELUAR
	Amount      int64    `json:"amount"`
	Attachments []string `json:"attachments"`
	CreatedBy   string   `json:"createdBy"`
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	var req createReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.err(w, http.StatusBadRequest, fmt.Errorf("invalid json"))
		return
	}
	if v := strings.ToUpper(strings.TrimSpace(req.Type)); v != "MASUK" && v != "KELUAR" {
		h.err(w, http.StatusBadRequest, fmt.Errorf("type must be MASUK or KELUAR"))
		return
	}
	if req.Amount < 0 || strings.TrimSpace(req.Description) == "" || strings.TrimSpace(req.Category) == "" || req.Date == "" || strings.TrimSpace(req.CreatedBy) == "" {
		h.err(w, http.StatusBadRequest, fmt.Errorf("missing/invalid fields"))
		return
	}
	t, err := time.Parse(time.RFC3339, req.Date)
	if err != nil {
		h.err(w, http.StatusBadRequest, fmt.Errorf("invalid date (RFC3339)"))
		return
	}

	tx, err := h.svc.Create(
		r.Context(),
		pgtype.Timestamptz{Time: t, Valid: true},
		req.Description, req.Category, strings.ToUpper(req.Type),
		req.Amount, req.Attachments, req.CreatedBy,
	)
	if err != nil {
		h.err(w, http.StatusInternalServerError, err)
		return
	}
	h.json(w, http.StatusCreated, tx)
}

func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	id := h.mustUUID(w, chi.URLParam(r, "id"))
	if id == nil {
		return
	}
	tx, err := h.svc.Get(r.Context(), *id)
	if err != nil {
		h.err(w, http.StatusNotFound, err)
		return
	}
	h.json(w, http.StatusOK, tx)
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	limit := parseInt(q.Get("limit"), 20)
	offset := parseInt(q.Get("offset"), 0)

	var from, to *pgtype.Timestamptz
	if s := q.Get("from"); s != "" {
		if t, err := time.Parse(time.RFC3339, s); err == nil {
			from = &pgtype.Timestamptz{Time: t, Valid: true}
		} else {
			h.err(w, http.StatusBadRequest, fmt.Errorf("invalid from"))
			return
		}
	}
	if s := q.Get("to"); s != "" {
		if t, err := time.Parse(time.RFC3339, s); err == nil {
			to = &pgtype.Timestamptz{Time: t, Valid: true}
		} else {
			h.err(w, http.StatusBadRequest, fmt.Errorf("invalid to"))
			return
		}
	}
	var category, typ *string
	if s := strings.TrimSpace(q.Get("category")); s != "" {
		category = &[]string{s}[0]
	}
	if s := strings.ToUpper(strings.TrimSpace(q.Get("type"))); s != "" {
		if s != "MASUK" && s != "KELUAR" {
			h.err(w, http.StatusBadRequest, fmt.Errorf("invalid type"))
			return
		}
		typ = &[]string{s}[0]
	}

	items, err := h.svc.List(r.Context(), from, to, category, typ, int32(limit), int32(offset))
	if err != nil {
		h.err(w, http.StatusInternalServerError, err)
		return
	}
	h.json(w, http.StatusOK, map[string]any{"items": items, "limit": limit, "offset": offset})
}

func (h *Handler) update(w http.ResponseWriter, r *http.Request) {
	id := h.mustUUID(w, chi.URLParam(r, "id"))
	if id == nil {
		return
	}

	var req createReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.err(w, http.StatusBadRequest, fmt.Errorf("invalid json"))
		return
	}
	if v := strings.ToUpper(strings.TrimSpace(req.Type)); v != "MASUK" && v != "KELUAR" {
		h.err(w, http.StatusBadRequest, fmt.Errorf("type must be MASUK or KELUAR"))
		return
	}
	if req.Amount < 0 || strings.TrimSpace(req.Description) == "" || strings.TrimSpace(req.Category) == "" || req.Date == "" {
		h.err(w, http.StatusBadRequest, fmt.Errorf("missing/invalid fields"))
		return
	}
	t, err := time.Parse(time.RFC3339, req.Date)
	if err != nil {
		h.err(w, http.StatusBadRequest, fmt.Errorf("invalid date (RFC3339)"))
		return
	}

	tx, err := h.svc.Update(
		r.Context(), *id,
		pgtype.Timestamptz{Time: t, Valid: true},
		req.Description, req.Category, strings.ToUpper(req.Type),
		req.Amount, req.Attachments,
	)
	if err != nil {
		h.err(w, http.StatusInternalServerError, err)
		return
	}
	h.json(w, http.StatusOK, tx)
}

func (h *Handler) delete(w http.ResponseWriter, r *http.Request) {
	id := h.mustUUID(w, chi.URLParam(r, "id"))
	if id == nil {
		return
	}
	tx, err := h.svc.Delete(r.Context(), *id)
	if err != nil {
		h.err(w, http.StatusInternalServerError, err)
		return
	}
	h.json(w, http.StatusOK, map[string]string{"deleted": uuid.UUID(tx.ID.Bytes).String()})
}

// helpers
func (h *Handler) mustUUID(w http.ResponseWriter, s string) *pgtype.UUID {
	u, err := uuid.Parse(s)
	if err != nil {
		h.err(w, http.StatusBadRequest, fmt.Errorf("invalid id"))
		return nil
	}
	v := pgtype.UUID{Bytes: u, Valid: true}
	return &v
}
func (h *Handler) json(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}
func (h *Handler) err(w http.ResponseWriter, code int, err error) {
	h.json(w, code, map[string]string{"error": err.Error()})
}
func parseInt(s string, def int) int {
	if s == "" {
		return def
	}
	i, err := strconv.Atoi(s)
	if err != nil {
		return def
	}
	return i
}
