package routes

import (
	"github.com/go-chi/chi/v5"
	handler "github.com/pushinmain/observe-e-comm/services/item/internal/handler/http"
	"go.uber.org/zap"
)

func SetupRoutes(
	h *handler.ItemHandler,
	logger *zap.Logger,
) *chi.Mux {
	r := chi.NewRouter()

	r.Route("/api", func(r chi.Router) {
		r.Get("/items/{id}", h.GetItemByID)
		r.Get("/items", h.GetItems)
	})

	return r

}
