package httpapi

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"cryotransfer/internal/service"
)

func handleTubes(s *service.Services) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			boxID, _ := strconv.ParseInt(r.URL.Query().Get("box_id"), 10, 64)
			if boxID <= 0 {
				respondError(w, http.StatusBadRequest, "box_id query required")
				return
			}
			tubes, err := s.Tube.ListTubesByBox(r.Context(), boxID)
			if err != nil {
				respondError(w, http.StatusInternalServerError, err.Error())
				return
			}
			respondJSON(w, http.StatusOK, tubes)
		case http.MethodPost:
			var req struct {
				Barcode    string  `json:"barcode"`
				BoxID      int64   `json:"box_id"`
				SampleName string  `json:"sample_name"`
				VolumeMl   float64 `json:"volume_ml"`
			}
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				respondError(w, http.StatusBadRequest, "invalid JSON")
				return
			}
			tube, err := s.Tube.CreateTube(r.Context(), req.Barcode, req.BoxID, req.SampleName, req.VolumeMl)
			if err != nil {
				respondError(w, http.StatusInternalServerError, err.Error())
				return
			}
			respondJSON(w, http.StatusCreated, tube)
		default:
			respondError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
	}
}

func handleTubeByID(s *service.Services) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		idStr := strings.TrimPrefix(r.URL.Path, "/api/tubes/")
		id, err := strconv.ParseInt(idStr, 10, 64)
		if err != nil {
			respondError(w, http.StatusBadRequest, "invalid tube id")
			return
		}
		if r.Method != http.MethodGet {
			respondError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		tube, err := s.Repos.Tube.GetByID(r.Context(), id)
		if err != nil {
			respondError(w, http.StatusInternalServerError, err.Error())
			return
		}
		if tube == nil {
			respondError(w, http.StatusNotFound, "tube not found")
			return
		}
		respondJSON(w, http.StatusOK, tube)
	}
}
