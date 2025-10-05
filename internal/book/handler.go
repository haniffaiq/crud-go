package book

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

type Handler struct{ svc *Service }

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

func (h *Handler) Register(r chi.Router) {
	r.Route("/v1/books", func(r chi.Router) {
		r.Post("/", h.create)
		r.Get("/{id}", h.get)
		r.Get("/", h.list)
		r.Put("/{id}", h.update)
		r.Delete("/{id}", h.delete)
	})
}

type createReq struct {
	Title  string `json:"title"`
	Author string `json:"author"`
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	var req createReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeErr(w, http.StatusBadRequest, err)
		return
	}
	b, err := h.svc.Create(r.Context(), req.Title, req.Author)
	if err != nil {
		h.writeErr(w, http.StatusInternalServerError, err)
		return
	}
	h.writeJSON(w, http.StatusCreated, b)
}

func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	raw := chi.URLParam(r, "id")
	u, err := uuid.Parse(raw)
	if err != nil {
		h.writeErr(w, http.StatusBadRequest, err)
		return
	}
	id := pgtype.UUID{Bytes: u, Valid: true}

	b, err := h.svc.Get(r.Context(), id)
	if err != nil {
		h.writeErr(w, http.StatusNotFound, err)
		return
	}
	h.writeJSON(w, http.StatusOK, b)
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	limit := parseInt(r.URL.Query().Get("limit"), 20)
	offset := parseInt(r.URL.Query().Get("offset"), 0)
	items, err := h.svc.List(r.Context(), int32(limit), int32(offset))
	if err != nil {
		h.writeErr(w, http.StatusInternalServerError, err)
		return
	}
	h.writeJSON(w, http.StatusOK, map[string]any{"items": items, "limit": limit, "offset": offset})
}

func (h *Handler) update(w http.ResponseWriter, r *http.Request) {
	raw := chi.URLParam(r, "id")
	u, err := uuid.Parse(raw)
	if err != nil {
		h.writeErr(w, http.StatusBadRequest, err)
		return
	}
	id := pgtype.UUID{Bytes: u, Valid: true}

	var req createReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeErr(w, http.StatusBadRequest, err)
		return
	}
	b, err := h.svc.Update(r.Context(), id, req.Title, req.Author)
	if err != nil {
		h.writeErr(w, http.StatusInternalServerError, err)
		return
	}
	h.writeJSON(w, http.StatusOK, b)
}

func (h *Handler) delete(w http.ResponseWriter, r *http.Request) {
	raw := chi.URLParam(r, "id")
	u, err := uuid.Parse(raw)
	if err != nil {
		h.writeErr(w, http.StatusBadRequest, err)
		return
	}
	id := pgtype.UUID{Bytes: u, Valid: true}

	deletedID, err := h.svc.Delete(r.Context(), id)
	if err != nil {
		h.writeErr(w, http.StatusInternalServerError, err)
		return
	}
	// convert pgtype.UUID -> string
	h.writeJSON(w, http.StatusOK, map[string]string{"deleted": uuid.UUID(deletedID.Bytes).String()})
}

func (h *Handler) writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func (h *Handler) writeErr(w http.ResponseWriter, code int, err error) {
	h.writeJSON(w, code, map[string]string{"error": err.Error()})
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
