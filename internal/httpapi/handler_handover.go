package httpapi

import (
	"encoding/json"
	"net/http"

	"cryotransfer/internal/service"
)

func handleHandovers(s *service.Services) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			var req struct {
				SheetNo        string `json:"sheet_no"`
				TransportBoxID int64  `json:"transport_box_id"`
				FromParty      string `json:"from_party"`
				ToParty        string `json:"to_party"`
			}
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				respondError(w, http.StatusBadRequest, "invalid JSON")
				return
			}
			hs, err := s.Handover.CreateHandover(r.Context(), req.SheetNo, req.TransportBoxID, req.FromParty, req.ToParty)
			if err != nil {
				respondError(w, http.StatusInternalServerError, err.Error())
				return
			}
			respondJSON(w, http.StatusCreated, hs)
		default:
			respondError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
	}
}
