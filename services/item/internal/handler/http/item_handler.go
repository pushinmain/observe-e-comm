package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	service "github.com/pushinmain/observe-e-comm/services/item/internal/service/interfaces"
	"go.uber.org/zap"
)

type ItemHandler struct {
	svc    service.ItemServicer
	logger *zap.Logger
}

func NewItemHandler(logger *zap.Logger, svc service.ItemServicer) *ItemHandler {
	return &ItemHandler{
		svc:    svc,
		logger: logger,
	}
}

func (h *ItemHandler) GetItemByID(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	itemID, err := uuid.Parse(id)
	if err != nil {
		h.logger.Error("failed to parse the id")
		return
	}

	item, err := h.svc.GetItemByID(r.Context(), itemID)
	if err != nil {
		h.logger.Error("failed to retrieve the item")
		return
	}

	respondWithJson(w, item)
}

func (h *ItemHandler) GetItems(w http.ResponseWriter, r *http.Request) {
	limitParam, offsetParam := chi.URLParam(r, "limit"), chi.URLParam(r, "offset")

	limit, err := strconv.Atoi(limitParam)
	if err != nil {

	}

	offset, err := strconv.Atoi(offsetParam)
	if err != nil {

	}

	items, err := h.svc.GetItems(r.Context(), limit, offset)
	if err != nil {
		h.logger.Error("failed to retrieve items")
	}

	respondWithJson(w, items)
}

func respondWithJson(w http.ResponseWriter, resp interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(resp)
}
