package httpapi

import (
	"net/http"

	"github.com/hejinhui2018/pc02-go-inventoryflow-01/internal/domain"
)

func requiredWarehouseID(r *http.Request) (domain.ID, error) {
	return domain.ParseID(r.URL.Query().Get("warehouse_id"))
}

func (s *Server) dashboard(w http.ResponseWriter, r *http.Request) {
	if !requireMethod(w, r, http.MethodGet) {
		return
	}
	id, err := requiredWarehouseID(r)
	if err != nil {
		writeError(w, err)
		return
	}
	result, err := s.reports.Dashboard(r.Context(), id)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) variances(w http.ResponseWriter, r *http.Request) {
	if !requireMethod(w, r, http.MethodGet) {
		return
	}
	id, err := requiredWarehouseID(r)
	if err != nil {
		writeError(w, err)
		return
	}
	includePosted := r.URL.Query().Get("include_posted") == "true"
	result, err := s.reports.Variances(r.Context(), id, includePosted)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) audit(w http.ResponseWriter, r *http.Request) {
	if !requireMethod(w, r, http.MethodGet) {
		return
	}
	id, err := requiredWarehouseID(r)
	if err != nil {
		writeError(w, err)
		return
	}
	result, err := s.reports.AuditTrail(r.Context(), id, 100)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": result})
}
