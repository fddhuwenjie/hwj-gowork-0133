package httpapi

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"cryotransfer/internal/domain/entity"
	"cryotransfer/internal/service"
)

func handleTransports(s *service.Services) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			page, _ := strconv.Atoi(r.URL.Query().Get("page"))
			pageSize, _ := strconv.Atoi(r.URL.Query().Get("page_size"))
			items, total, err := s.Transport.ListTransportBoxes(r.Context(), page, pageSize)
			if err != nil {
				respondError(w, http.StatusInternalServerError, err.Error())
				return
			}
			respondJSON(w, http.StatusOK, map[string]interface{}{"data": items, "total": total})
		case http.MethodPost:
			var req struct {
				Barcode            string  `json:"barcode"`
				RoutePlan          string  `json:"route_plan"`
				PlannedDurationMin int     `json:"planned_duration_min"`
				BoxIDs             []int64 `json:"box_ids"`
			}
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				respondError(w, http.StatusBadRequest, "invalid JSON")
				return
			}
			tb, err := s.Transport.CreateTransportBox(r.Context(), req.Barcode, req.RoutePlan, req.PlannedDurationMin, req.BoxIDs)
			if err != nil {
				respondError(w, http.StatusInternalServerError, err.Error())
				return
			}
			respondJSON(w, http.StatusCreated, tb)
		default:
			respondError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
	}
}

func handleTransportByID(s *service.Services) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		idStr := strings.TrimPrefix(r.URL.Path, "/api/transports/")
		id, err := strconv.ParseInt(idStr, 10, 64)
		if err != nil {
			respondError(w, http.StatusBadRequest, "invalid transport id")
			return
		}
		switch r.Method {
		case http.MethodGet:
			tb, err := s.Transport.GetTransportBox(r.Context(), id)
			if err != nil {
				respondError(w, http.StatusInternalServerError, err.Error())
				return
			}
			respondJSON(w, http.StatusOK, tb)
		case http.MethodPatch:
			var req struct {
				Status string `json:"status"`
			}
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				respondError(w, http.StatusBadRequest, "invalid JSON")
				return
			}
			newStatus := entity.TransportStatus(req.Status)
			if err := s.Transport.TransitionStatus(r.Context(), id, newStatus); err != nil {
				respondError(w, http.StatusBadRequest, err.Error())
				return
			}
			respondJSON(w, http.StatusOK, map[string]string{"status": "updated"})
		default:
			respondError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
	}
}
