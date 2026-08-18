package httpapi

import (
	"net/http"
	"time"

	"github.com/hejinhui2018/pc02-go-inventoryflow-01/internal/domain"
	"github.com/hejinhui2018/pc02-go-inventoryflow-01/internal/service"
)

type movementRequest struct {
	WarehouseID    string              `json:"warehouse_id"`
	SKUID          string              `json:"sku_id"`
	Kind           domain.MovementKind `json:"kind"`
	Quantity       int64               `json:"quantity"`
	Reference      string              `json:"reference"`
	IdempotencyKey string              `json:"idempotency_key"`
	Actor          string              `json:"actor"`
	OccurredAt     time.Time           `json:"occurred_at"`
}

func (s *Server) movements(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		warehouseID, err := optionalID(r.URL.Query().Get("warehouse_id"))
		if err != nil {
			writeError(w, err)
			return
		}
		skuID, err := optionalID(r.URL.Query().Get("sku_id"))
		if err != nil {
			writeError(w, err)
			return
		}
		items, err := s.app.Repository().ListMovements(r.Context(), warehouseID, skuID, time.Time{}, time.Time{})
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"items": items})
	case http.MethodPost:
		var request movementRequest
		if err := decodeJSON(r, &request); err != nil {
			writeError(w, err)
			return
		}
		warehouseID, err := domain.ParseID(request.WarehouseID)
		if err != nil {
			writeError(w, err)
			return
		}
		skuID, err := domain.ParseID(request.SKUID)
		if err != nil {
			writeError(w, err)
			return
		}
		result, err := s.app.PostMovement(r.Context(), service.MovementInput{WarehouseID: warehouseID, SKUID: skuID, Kind: request.Kind, Quantity: request.Quantity, Reference: request.Reference, IdempotencyKey: request.IdempotencyKey, Actor: request.Actor, OccurredAt: request.OccurredAt})
		if err != nil {
			writeError(w, err)
			return
		}
		status := http.StatusCreated
		if result.Duplicate {
			status = http.StatusOK
		}
		writeJSON(w, status, result)
	default:
		requireMethod(w, r, http.MethodGet, http.MethodPost)
	}
}

func optionalID(value string) (domain.ID, error) {
	if value == "" {
		return "", nil
	}
	return domain.ParseID(value)
}
