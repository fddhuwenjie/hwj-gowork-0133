package httpapi

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"cryotransfer/internal/service"
)

func handleBoxes(s *service.Services) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			page, _ := strconv.Atoi(r.URL.Query().Get("page"))
			pageSize, _ := strconv.Atoi(r.URL.Query().Get("page_size"))
			boxes, total, err := s.Box.ListBoxes(r.Context(), page, pageSize)
			if err != nil {
				respondError(w, http.StatusInternalServerError, err.Error())
				return
			}
			respondJSON(w, http.StatusOK, map[string]interface{}{"data": boxes, "total": total})
		case http.MethodPost:
			var req struct {
				Barcode  string `json:"barcode"`
				Name     string `json:"name"`
				Position string `json:"position"`
				Capacity int    `json:"capacity"`
			}
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				respondError(w, http.StatusBadRequest, "invalid JSON")
				return
			}
			box, err := s.Box.CreateBox(r.Context(), req.Barcode, req.Name, req.Position, req.Capacity)
			if err != nil {
				respondError(w, http.StatusInternalServerError, err.Error())
				return
			}
			respondJSON(w, http.StatusCreated, box)
		default:
			respondError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
	}
}

func handleBoxByID(s *service.Services) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		idStr := strings.TrimPrefix(r.URL.Path, "/api/boxes/")
		id, err := strconv.ParseInt(idStr, 10, 64)
		if err != nil {
			respondError(w, http.StatusBadRequest, "invalid box id")
			return
		}
		switch r.Method {
		case http.MethodGet:
			box, err := s.Repos.Box.GetByID(r.Context(), id)
			if err != nil {
				respondError(w, http.StatusInternalServerError, err.Error())
				return
			}
			if box == nil {
				respondError(w, http.StatusNotFound, "box not found")
				return
			}
			respondJSON(w, http.StatusOK, box)
		case http.MethodPut:
			var req struct {
				Position string `json:"position"`
			}
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				respondError(w, http.StatusBadRequest, "invalid JSON")
				return
			}
			if err := s.Box.UpdateBoxPosition(r.Context(), id, req.Position); err != nil {
				respondError(w, http.StatusInternalServerError, err.Error())
				return
			}
			respondJSON(w, http.StatusOK, map[string]string{"status": "updated"})
		default:
			respondError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
	}
}
