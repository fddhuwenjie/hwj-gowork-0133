package httpapi

import (
	"net/http"

	"cryotransfer/internal/audit"
	"cryotransfer/internal/logging"
	"cryotransfer/internal/service"
)

// NewRouter 构建 HTTP 路由。
func NewRouter(svc *service.TransferService, auditSvc *audit.Service, logger *logging.Logger) http.Handler {
	h := &Handler{svc: svc, audit: auditSvc, logger: logger}
	mux := http.NewServeMux()

	// 静态页面
	mux.HandleFunc("/", h.handleIndex)
	mux.HandleFunc("/static/", h.handleStatic)

	// 健康检查
	mux.HandleFunc("/healthz", h.handleHealthz)

	// API v1
	api := http.NewServeMux()
	api.HandleFunc("/boxes", h.handleCreateBox)
	api.HandleFunc("/boxes/", h.handleBoxAction)
	api.HandleFunc("/tubes", h.handleCreateTube)
	api.HandleFunc("/containers/", h.handleContainerAction)
	api.HandleFunc("/plans", h.handleCreatePlan)
	api.HandleFunc("/loggers", h.handleCreateLogger)
	api.HandleFunc("/handovers", h.handleCreateHandover)
	api.HandleFunc("/handovers/", h.handleHandoverAction)
	api.HandleFunc("/query/temperature-violations", h.handleTempViolations)
	api.HandleFunc("/query/overdue-containers", h.handleOverdueContainers)
	api.HandleFunc("/audit-logs", h.handleAuditLogs)

	mux.Handle("/api/v1/", http.StripPrefix("/api/v1", api))

	return withMiddleware(mux, logger)
}

func withMiddleware(next http.Handler, logger *logging.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// 简单请求日志
		logger.Info("http request", "method", r.Method, "path", r.URL.Path)
		next.ServeHTTP(w, r)
	})
}
