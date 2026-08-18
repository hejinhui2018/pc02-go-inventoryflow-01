package httpapi

import (
	"net/http"

	"github.com/hejinhui2018/pc02-go-inventoryflow-01/internal/service"
)

func (s *Server) skus(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		items, err := s.app.Repository().ListSKUs(r.Context())
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"items": items})
	case http.MethodPost:
		var input service.CreateSKUInput
		if err := decodeJSON(r, &input); err != nil {
			writeError(w, err)
			return
		}
		item, err := s.app.CreateSKU(r.Context(), input)
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusCreated, item)
	default:
		requireMethod(w, r, http.MethodGet, http.MethodPost)
	}
}

func (s *Server) warehouses(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		items, err := s.app.Repository().ListWarehouses(r.Context())
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"items": items})
	case http.MethodPost:
		var input service.CreateWarehouseInput
		if err := decodeJSON(r, &input); err != nil {
			writeError(w, err)
			return
		}
		item, err := s.app.CreateWarehouse(r.Context(), input)
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusCreated, item)
	default:
		requireMethod(w, r, http.MethodGet, http.MethodPost)
	}
}
