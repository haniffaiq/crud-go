package user

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

type Handler struct{ svc *Service }

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

func (h *Handler) RegisterRoutes(r chi.Router, jwtMW func(http.Handler) http.Handler, requireAdmin func(http.Handler) http.Handler) {
	// auth
	r.Route("/v1/auth", func(r chi.Router) {
		r.Post("/register", h.register)
		r.Post("/login", h.login)
	})
	// users (protected)
	r.Group(func(pr chi.Router) {
		pr.Use(jwtMW)
		pr.Route("/v1/users", func(r chi.Router) {
			r.Get("/", h.list) // user can read list (optional: require admin)
			r.Get("/{id}", h.get)
			r.Group(func(ar chi.Router) {
				ar.Use(requireAdmin) // admin only modify
				ar.Put("/{id}", h.update)
				ar.Delete("/{id}", h.delete)
			})
		})
	})
}

type registerReq struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Name     string `json:"name"`
	Role     string `json:"role"` // optional: "user"|"admin"
}
type loginReq struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (h *Handler) register(w http.ResponseWriter, r *http.Request) {
	var req registerReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}
	if !strings.Contains(req.Email, "@") || len(req.Password) < 8 || strings.TrimSpace(req.Name) == "" {
		http.Error(w, "invalid fields", http.StatusBadRequest)
		return
	}
	u, err := h.svc.Register(r.Context(), strings.ToLower(req.Email), req.Password, req.Name, strings.ToLower(req.Role))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	u.Password = "" // hide hash
	writeJSON(w, http.StatusCreated, u)
}

func (h *Handler) login(w http.ResponseWriter, r *http.Request) {
	var req loginReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}
	tok, u, err := h.svc.Login(r.Context(), strings.ToLower(req.Email), req.Password)
	if err != nil {
		http.Error(w, "invalid credentials", http.StatusUnauthorized)
		return
	}
	u.Password = ""
	writeJSON(w, http.StatusOK, map[string]any{
		"token": tok,
		"user":  u,
	})
}

func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	id := mustUUID(w, chi.URLParam(r, "id"))
	if id == nil {
		return
	}
	u, err := h.svc.Get(r.Context(), *id)
	if err != nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	u.Password = ""
	writeJSON(w, http.StatusOK, u)
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	role := strings.ToLower(q.Get("role")) // empty = all
	var active *bool
	if s := q.Get("active"); s != "" {
		b, err := strconv.ParseBool(s)
		if err != nil {
			http.Error(w, "invalid active", http.StatusBadRequest)
			return
		}
		active = &b
	}
	limit := parseInt(q.Get("limit"), 20)
	offset := parseInt(q.Get("offset"), 0)

	us, err := h.svc.List(r.Context(), role, active, int32(limit), int32(offset))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	for i := range us {
		us[i].Password = ""
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": us, "limit": limit, "offset": offset})
}

func (h *Handler) update(w http.ResponseWriter, r *http.Request) {
	id := mustUUID(w, chi.URLParam(r, "id"))
	if id == nil {
		return
	}
	var req struct {
		Email  string `json:"email"`
		Name   string `json:"name"`
		Role   string `json:"role"`
		Active *bool  `json:"active"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}
	u, err := h.svc.Update(r.Context(), *id, strings.ToLower(req.Email), req.Name, strings.ToLower(req.Role), req.Active)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	u.Password = ""
	writeJSON(w, http.StatusOK, u)
}

func (h *Handler) delete(w http.ResponseWriter, r *http.Request) {
	id := mustUUID(w, chi.URLParam(r, "id"))
	if id == nil {
		return
	}
	u, err := h.svc.Delete(r.Context(), *id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"deleted": uuid.UUID(u.ID.Bytes).String()})
}

// helpers
func mustUUID(w http.ResponseWriter, s string) *pgtype.UUID {
	u, err := uuid.Parse(s)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return nil
	}
	v := pgtype.UUID{Bytes: u, Valid: true}
	return &v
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
func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}
