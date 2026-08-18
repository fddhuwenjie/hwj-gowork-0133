package httpapi

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"cryotransfer/internal/audit"
	"cryotransfer/internal/logging"
	"cryotransfer/internal/service"
)

type Handler struct {
	svc    *service.TransferService
	audit  *audit.Service
	logger *logging.Logger
}

// 统一响应
func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, code, message string, details map[string]interface{}) {
	writeJSON(w, status, map[string]interface{}{"error": map[string]interface{}{"code": code, "message": message, "details": details}})
}

func parseBody(r *http.Request, v interface{}) error {
	defer r.Body.Close()
	return json.NewDecoder(r.Body).Decode(v)
}

func getLimitOffset(r *http.Request) (int, int) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	if offset < 0 {
		offset = 0
	}
	return limit, offset
}

func (h *Handler) handleHealthz(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *Handler) handleIndex(w http.ResponseWriter, r *http.Request) {
	// 提供前端页面
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store, no-cache, must-revalidate")
	http.ServeFile(w, r, "web/index.html")
}

func (h *Handler) handleStatic(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store, no-cache, must-revalidate")
	http.StripPrefix("/static/", http.FileServer(http.Dir("web/static"))).ServeHTTP(w, r)
}

func (h *Handler) handleCreateBox(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "only POST allowed", nil)
		return
	}
	var input service.BoxInput
	if err := parseBody(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", err.Error(), nil)
		return
	}
	box, err := h.svc.CreateBox(r.Context(), input)
	if err != nil {
		status, code := mapError(err)
		writeError(w, status, code, err.Error(), nil)
		return
	}
	writeJSON(w, http.StatusCreated, box)
}

func (h *Handler) handleCreateTube(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "only POST allowed", nil)
		return
	}
	var input service.TubeInput
	if err := parseBody(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", err.Error(), nil)
		return
	}
	tube, err := h.svc.RegisterSample(r.Context(), input)
	if err != nil {
		status, code := mapError(err)
		writeError(w, status, code, err.Error(), nil)
		return
	}
	writeJSON(w, http.StatusCreated, tube)
}

func (h *Handler) handleCreateContainer(w http.ResponseWriter, r *http.Request) {
	// 创建转运箱（也可以通过 plan 创建，这里提供独立创建）
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "only POST allowed", nil)
		return
	}
	// 简化：直接调用 service 中某个方法？目前没有 CreateContainer 公开方法，我们可以在 service 中添加，但为了演示，可调用 CreateTransferPlan 需要 box IDs，不合适。
	// 这里返回提示使用 /plans
	writeError(w, http.StatusBadRequest, "USE_PLAN", "use /plans to create container with boxes", nil)
}

func (h *Handler) handleCreatePlan(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "only POST allowed", nil)
		return
	}
	var input service.PlanInput
	if err := parseBody(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", err.Error(), nil)
		return
	}
	container, err := h.svc.CreateTransferPlan(r.Context(), input)
	if err != nil {
		status, code := mapError(err)
		writeError(w, status, code, err.Error(), nil)
		return
	}
	writeJSON(w, http.StatusCreated, container)
}

func (h *Handler) handleCreateLogger(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "only POST allowed", nil)
		return
	}
	var input service.LoggerInput
	if err := parseBody(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", err.Error(), nil)
		return
	}
	logger, err := h.svc.CreateLogger(r.Context(), input)
	if err != nil {
		status, code := mapError(err)
		writeError(w, status, code, err.Error(), nil)
		return
	}
	writeJSON(w, http.StatusCreated, logger)
}

func (h *Handler) handleCreateHandover(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "only POST allowed", nil)
		return
	}
	var input service.HandoverInput
	if err := parseBody(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", err.Error(), nil)
		return
	}
	handover, err := h.svc.CreateHandover(r.Context(), input)
	if err != nil {
		status, code := mapError(err)
		writeError(w, status, code, err.Error(), nil)
		return
	}
	writeJSON(w, http.StatusCreated, handover)
}

// 处理带有路径参数的动作
func (h *Handler) handleBoxAction(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(strings.TrimPrefix(r.URL.Path, "/boxes/"), "/")
	if len(parts) == 2 && parts[1] == "locate" {
		if r.Method != http.MethodPost {
			writeError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "only POST allowed", nil)
			return
		}
		boxID := parts[0]
		var req struct {
			Operator string `json:"operator"`
		}
		if err := parseBody(r, &req); err != nil {
			writeError(w, http.StatusBadRequest, "INVALID_JSON", err.Error(), nil)
			return
		}
		box, err := h.svc.LocateBox(r.Context(), boxID, req.Operator)
		if err != nil {
			status, code := mapError(err)
			writeError(w, status, code, err.Error(), nil)
			return
		}
		writeJSON(w, http.StatusOK, box)
		return
	}
	writeError(w, http.StatusNotFound, "NOT_FOUND", "unknown box action", nil)
}

func (h *Handler) handleContainerAction(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(strings.TrimPrefix(r.URL.Path, "/containers/"), "/")
	if len(parts) < 2 {
		writeError(w, http.StatusNotFound, "NOT_FOUND", "unknown container action", nil)
		return
	}
	containerID := parts[0]
	action := parts[1]
	switch action {
	case "bind-logger":
		var req struct {
			LoggerID string `json:"logger_id"`
			Operator string `json:"operator"`
		}
		if err := parseBody(r, &req); err != nil {
			writeError(w, http.StatusBadRequest, "INVALID_JSON", err.Error(), nil)
			return
		}
		err := h.svc.BindLogger(r.Context(), containerID, req.LoggerID, req.Operator)
		if err != nil {
			status, code := mapError(err)
			writeError(w, status, code, err.Error(), nil)
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "bound"})
	case "outbound":
		var req struct {
			Operator string `json:"operator"`
		}
		if err := parseBody(r, &req); err != nil {
			writeError(w, http.StatusBadRequest, "INVALID_JSON", err.Error(), nil)
			return
		}
		err := h.svc.OutboundContainer(r.Context(), containerID, req.Operator)
		if err != nil {
			status, code := mapError(err)
			writeError(w, status, code, err.Error(), nil)
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "outbound"})
	case "temperature":
		var req struct {
			ReadingID string  `json:"reading_id"`
			Value     float64 `json:"value"`
			Operator  string  `json:"operator"`
		}
		if err := parseBody(r, &req); err != nil {
			writeError(w, http.StatusBadRequest, "INVALID_JSON", err.Error(), nil)
			return
		}
		err := h.svc.RecordTemperature(r.Context(), containerID, req.ReadingID, req.Value, req.Operator)
		if err != nil {
			status, code := mapError(err)
			writeError(w, status, code, err.Error(), nil)
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "recorded"})
	case "return":
		var req struct {
			BoxBarcode string `json:"box_barcode"`
			Operator   string `json:"operator"`
		}
		if err := parseBody(r, &req); err != nil {
			writeError(w, http.StatusBadRequest, "INVALID_JSON", err.Error(), nil)
			return
		}
		err := h.svc.ReturnContainer(r.Context(), containerID, req.BoxBarcode, req.Operator)
		if err != nil {
			status, code := mapError(err)
			writeError(w, status, code, err.Error(), nil)
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "returned"})
	default:
		writeError(w, http.StatusNotFound, "NOT_FOUND", "unknown container action", nil)
	}
}

func (h *Handler) handleHandoverAction(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(strings.TrimPrefix(r.URL.Path, "/handovers/"), "/")
	if len(parts) == 2 && parts[1] == "confirm" {
		handoverID := parts[0]
		var req struct {
			Reviewer string `json:"reviewer"`
		}
		if err := parseBody(r, &req); err != nil {
			writeError(w, http.StatusBadRequest, "INVALID_JSON", err.Error(), nil)
			return
		}
		handover, err := h.svc.ConfirmHandover(r.Context(), handoverID, req.Reviewer)
		if err != nil {
			status, code := mapError(err)
			writeError(w, status, code, err.Error(), nil)
			return
		}
		writeJSON(w, http.StatusOK, handover)
		return
	}
	writeError(w, http.StatusNotFound, "NOT_FOUND", "unknown handover action", nil)
}

func (h *Handler) handleTempViolations(w http.ResponseWriter, r *http.Request) {
	limit, offset := getLimitOffset(r)
	stats, err := h.svc.QueryTemperatureViolations(r.Context(), limit, offset)
	if err != nil {
		status, code := mapError(err)
		writeError(w, status, code, err.Error(), nil)
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"items": stats, "limit": limit, "offset": offset})
}

func (h *Handler) handleOverdueContainers(w http.ResponseWriter, r *http.Request) {
	limit, offset := getLimitOffset(r)
	list, err := h.svc.QueryOverdueContainers(r.Context(), limit, offset)
	if err != nil {
		status, code := mapError(err)
		writeError(w, status, code, err.Error(), nil)
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"items": list, "limit": limit, "offset": offset})
}

func (h *Handler) handleAuditLogs(w http.ResponseWriter, r *http.Request) {
	limit, offset := getLimitOffset(r)
	filter := map[string]interface{}{}
	if ot := r.URL.Query().Get("object_type"); ot != "" {
		filter["object_type"] = ot
	}
	if oid := r.URL.Query().Get("object_id"); oid != "" {
		filter["object_id"] = oid
	}
	logs, err := h.audit.List(r.Context(), filter, limit, offset)
	if err != nil {
		status, code := mapError(err)
		writeError(w, status, code, err.Error(), nil)
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"items": logs, "limit": limit, "offset": offset})
}

func mapError(err error) (int, string) {
	// 简化映射
	if strings.Contains(err.Error(), "not found") {
		return 404, "NOT_FOUND"
	}
	if strings.Contains(err.Error(), "version conflict") {
		return 409, "VERSION_CONFLICT"
	}
	if strings.Contains(err.Error(), "invalid") || strings.Contains(err.Error(), "constraint") || strings.Contains(err.Error(), "must be") {
		return 400, "BAD_REQUEST"
	}
	return 500, "INTERNAL_ERROR"
}
