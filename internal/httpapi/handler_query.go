package httpapi

import (
	"net/http"

	"cryotransfer/internal/service"
)

func handleOvertempSummary(s *service.Services) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			respondError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		// Real query: count transports with overtemp disposals in last 30 days and associated tubes
		var transports int
		var tubes int
		err := s.DB.QueryRowContext(r.Context(), `
			SELECT COUNT(DISTINCT d.transport_box_id) AS transports,
			       (SELECT COUNT(*) FROM tubes t JOIN boxes b ON t.box_id = b.id
			        WHERE b.id IN (
			            SELECT DISTINCT tb.box_id FROM transport_boxes tb
			            WHERE tb.id IN (SELECT DISTINCT transport_box_id FROM overtemp_disposals WHERE occurred_at >= datetime('now', '-30 days'))
			        )
			       ) AS tubes
			FROM overtemp_disposals d
			WHERE d.occurred_at >= datetime('now', '-30 days')
		`).Scan(&transports, &tubes)
		if err != nil {
			respondError(w, http.StatusInternalServerError, err.Error())
			return
		}
		respondJSON(w, http.StatusOK, map[string]interface{}{"transports": transports, "tubes": tubes})
	}
}

func handleOverdueTransports(s *service.Services) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			respondError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		// Query transport boxes that are not returned/aborted and overdue based on planned_duration_min
		rows, err := s.DB.QueryContext(r.Context(), `
			SELECT id, barcode, status, route_plan, planned_duration_min, current_node_index, box_ids, created_at, updated_at
			FROM transport_boxes
			WHERE status NOT IN ('RETURNED','ABORTED')
			  AND datetime(created_at, '+' || planned_duration_min || ' minutes') < datetime('now')
		`)
		if err != nil {
			respondError(w, http.StatusInternalServerError, err.Error())
			return
		}
		defer rows.Close()

		type overdueTransport struct {
			ID                 int64  `json:"id"`
			Barcode            string `json:"barcode"`
			Status             string `json:"status"`
			RoutePlan          string `json:"route_plan"`
			PlannedDurationMin int    `json:"planned_duration_min"`
			CurrentNodeIndex   int    `json:"current_node_index"`
			BoxIDs             string `json:"box_ids"`
			CreatedAt          string `json:"created_at"`
			UpdatedAt          string `json:"updated_at"`
		}
		var results []overdueTransport
		for rows.Next() {
			var t overdueTransport
			if err := rows.Scan(&t.ID, &t.Barcode, &t.Status, &t.RoutePlan, &t.PlannedDurationMin, &t.CurrentNodeIndex, &t.BoxIDs, &t.CreatedAt, &t.UpdatedAt); err != nil {
				respondError(w, http.StatusInternalServerError, err.Error())
				return
			}
			results = append(results, t)
		}
		if err := rows.Err(); err != nil {
			respondError(w, http.StatusInternalServerError, err.Error())
			return
		}
		respondJSON(w, http.StatusOK, results)
	}
}
