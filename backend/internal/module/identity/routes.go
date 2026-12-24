package identity

import (
	"github.com/erakependudukan/backend/internal/app"
	"github.com/go-chi/chi/v5"
)

type Handler struct{ *app.Deps }

func New(d *app.Deps) *Handler { return &Handler{d} }

// RegisterRoot: rute di luar /api/v1 (health check).
func (h *Handler) RegisterRoot(r chi.Router) { r.Get("/healthz", h.Health) }

// RegisterPublic: rute tanpa autentikasi.
func (h *Handler) RegisterPublic(r chi.Router) {
	r.Post("/auth/login", h.Login)
	r.Post("/auth/refresh", h.Refresh)
	r.Post("/auth/logout", h.Logout)
}

// Register: rute terproteksi.
func (h *Handler) Register(r chi.Router) {
	r.Get("/me", h.Me)
	r.Post("/me/password", h.ChangePassword)
}
