package httpapi

import (
	"net/http"
	"strings"

	"github.com/hejinhui2018/pc02-go-inventoryflow-01/internal/domain"
)

func (s *Server) reconciliations(w http.ResponseWriter, r *http.Request) {
	if !requireMethod(w, r, http.MethodGet) {
		return
	}
	warehouseID, err := optionalID(r.URL.Query().Get("warehouse_id"))
	if err != nil {
		writeError(w, err)
		return
	}
	items, err := s.app.Repository().ListReconciliations(r.Context(), warehouseID)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) reconciliationAction(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		requireMethod(w, r, http.MethodPost)
		return
	}
	parts := strings.Split(strings.Trim(strings.TrimPrefix(r.URL.Path, "/api/reconciliations/"), "/"), "/")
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
	case "post":
		item, err := s.app.PostAdjustment(r.Context(), id, "api-user")
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusCreated, item)
	default:
		http.NotFound(w, r)
	}
}
