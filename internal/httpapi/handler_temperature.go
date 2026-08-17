package httpapi

import (
	"encoding/json"
	"net/http"
	"time"

	"cryotransfer/internal/service"
)

func handleTemperatures(s *service.Services) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			respondError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		var req struct {
			TransportBoxID int64   `json:"transport_box_id"`
			LoggerID       int64   `json:"logger_id"`
			Temp           float64 `json:"temp"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			respondError(w, http.StatusBadRequest, "invalid JSON")
			return
		}
		err := s.Temperature.RecordTemperature(r.Context(), req.TransportBoxID, req.LoggerID, req.Temp, time.Now())
		if err != nil {
			respondError(w, http.StatusBadRequest, err.Error())
			return
		}
		respondJSON(w, http.StatusOK, map[string]string{"status": "recorded"})
	}
}
