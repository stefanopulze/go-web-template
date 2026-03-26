package user

import (
	"go-web-template/internal/api/pagination"
	"go-web-template/internal/api/response"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
)

func NewHandler() *Handler {
	return &Handler{}
}

type Handler struct {
}

func (h *Handler) Routes(router chi.Router) {
	router.Get("/users", h.ListUsers)
}

func (h *Handler) ListUsers(w http.ResponseWriter, r *http.Request) {
	p := pagination.Parse(r)
	slog.Info(p.String())

	response.Header(w, http.StatusOK)
}
