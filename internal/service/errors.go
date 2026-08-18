package service

import "cryotransfer/internal/domain"

// 包装错误，添加 HTTP 状态建议。
func mapDomainError(err error) (int, string) {
	if de, ok := err.(*domain.DomainError); ok {
		switch de.Code {
		case "INVALID_INPUT", "INVALID_TRANSITION", "CONSTRAINT_VIOLATION", "HANDOVER_NOT_CONFIRMED", "MISSING_BARCODE":
			return 400, de.Code
		case "NOT_FOUND":
			return 404, de.Code
		case "VERSION_CONFLICT":
			return 409, de.Code
		default:
			return 422, de.Code
		}
	}
	if err == domain.ErrNotFound {
		return 404, "NOT_FOUND"
	}
	if err == domain.ErrVersionConflict {
		return 409, "VERSION_CONFLICT"
	}
	return 500, "INTERNAL_ERROR"
}
