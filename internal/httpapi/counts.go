package httpapi

import (
	"net/http"
	"strings"
	"time"

	"github.com/hejinhui2018/pc02-go-inventoryflow-01/internal/domain"
	"github.com/hejinhui2018/pc02-go-inventoryflow-01/internal/service"
)

type createCountRequest struct {
	WarehouseID string `json:"warehouse_id"`
	Reference   string `json:"reference"`
}
type countLineRequest struct {
	SKUID       string    `json:"sku_id"`
	ObservedQty int64     `json:"observed_qty"`
	CountedAt   time.Time `json:"counted_at"`
	Counter     string    `json:"counter"`
	Note        string    `json:"note"`
}

func (s *Server) counts(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		warehouseID, err := optionalID(r.URL.Query().Get("warehouse_id"))
		if err != nil {
			writeError(w, err)
			return
		}
		items, err := s.app.Repository().ListCounts(r.Context(), warehouseID)
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"items": items})
	case http.MethodPost:
		var request createCountRequest
		if err := decodeJSON(r, &request); err != nil {
			writeError(w, err)
			return
		}
		warehouseID, err := domain.ParseID(request.WarehouseID)
		if err != nil {
			writeError(w, err)
			return
		}
		item, err := s.app.CreateCount(r.Context(), warehouseID, request.Reference)
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusCreated, item)
	default:
		requireMethod(w, r, http.MethodGet, http.MethodPost)
	}
}

func (s *Server) countAction(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		requireMethod(w, r, http.MethodPost)
		return
	}
	parts := strings.Split(strings.Trim(strings.TrimPrefix(r.URL.Path, "/api/counts/"), "/"), "/")
	if len(parts) != 2 {
		http.NotFound(w, r)
		return
	}
	id, err := domain.ParseID(parts[0])
	if err != nil {
		writeError(w, err)
		return
	}
	switch parts[1] {
	case "start":
		item, err := s.app.StartCount(r.Context(), id)
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, item)
	case "lines":
		var request countLineRequest
		if err := decodeJSON(r, &request); err != nil {
			writeError(w, err)
			return
		}
		skuID, err := domain.ParseID(request.SKUID)
		if err != nil {
			writeError(w, err)
			return
		}
		item, err := s.app.RecordCount(r.Context(), service.RecordCountInput{CountID: id, SKUID: skuID, ObservedQty: request.ObservedQty, CountedAt: request.CountedAt, Counter: request.Counter, Note: request.Note})
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, item)
	case "submit":
		item, err := s.app.SubmitCount(r.Context(), id)
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, item)
	case "reconcile":
		item, approval, err := s.app.ReconcileCount(r.Context(), id, "api-user")
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusCreated, map[string]any{"reconciliation": item, "approval": approval})
	default:
		http.NotFound(w, r)
	}
}
