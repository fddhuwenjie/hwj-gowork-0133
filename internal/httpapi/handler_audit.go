package httpapi

import (
	"net/http"
	"strconv"

	"cryotransfer/internal/service"
)

func handleAudit(s *service.Services) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			respondError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		entityType := r.URL.Query().Get("entity_type")
		page, _ := strconv.Atoi(r.URL.Query().Get("page"))
		pageSize, _ := strconv.Atoi(r.URL.Query().Get("page_size"))
		logs, total, err := s.Audit.List(r.Context(), entityType, page, pageSize)
		if err != nil {
			respondError(w, http.StatusInternalServerError, err.Error())
			return
		}
		respondJSON(w, http.StatusOK, map[string]interface{}{"data": logs, "total": total})
	}
}
