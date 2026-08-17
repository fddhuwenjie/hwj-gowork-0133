package httpapi

import (
	"net/http"

	"cryotransfer/internal/service"
)

func NewRouter(services *service.Services, bg *service.BackgroundRunner) http.Handler {
	mux := http.NewServeMux()

	// Health
	mux.HandleFunc("/healthz", handleHealth)

	// Boxes
	mux.HandleFunc("/api/boxes", handleBoxes(services))
	mux.HandleFunc("/api/boxes/", handleBoxByID(services))
	// Tubes
	mux.HandleFunc("/api/tubes", handleTubes(services))
	mux.HandleFunc("/api/tubes/", handleTubeByID(services))
	// Transport
	mux.HandleFunc("/api/transports", handleTransports(services))
	mux.HandleFunc("/api/transports/", handleTransportByID(services))
	// Handover
	mux.HandleFunc("/api/handovers", handleHandovers(services))
	// Temperature
	mux.HandleFunc("/api/temperatures", handleTemperatures(services))
	// Queries
	mux.HandleFunc("/api/query/overtemp-summary", handleOvertempSummary(services))
	mux.HandleFunc("/api/query/overdue-transports", handleOverdueTransports(services))
	// Audit
	mux.HandleFunc("/api/audit", handleAudit(services))

	// Static frontend
	mux.Handle("/", http.FileServer(http.Dir("./web")))

	return withMiddleware(mux)
}
