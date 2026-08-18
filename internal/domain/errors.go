package domain

import "errors"

// 领域错误定义，确保稳定错误身份。
var (
	ErrInvalidTransition    = errors.New("invalid state transition")
	ErrVersionConflict      = errors.New("version conflict: entity has been modified")
	ErrNotFound             = errors.New("entity not found")
	ErrAlreadyExists        = errors.New("entity already exists")
	ErrInvalidInput         = errors.New("invalid input")
	ErrConstraintViolation  = errors.New("domain constraint violation")
	ErrTemperatureViolation = errors.New("temperature violation")
	ErrUnconfirmedHandover  = errors.New("handover not confirmed by both parties")
	ErrMissingBarcode       = errors.New("box barcode missing for return review")
	ErrContextCancelled     = errors.New("context cancelled")
)

// DomainError 包装领域错误，附带错误码和细节。
type DomainError struct {
	Code    string
	Message string
	Details map[string]interface{}
	Err     error
}

func (e *DomainError) Error() string {
	if e.Err != nil {
		return e.Message + ": " + e.Err.Error()
	}
	return e.Message
}

func (e *DomainError) Unwrap() error { return e.Err }

// NewDomainError 创建领域错误。
func NewDomainError(code, message string, details map[string]interface{}, err error) *DomainError {
	return &DomainError{Code: code, Message: message, Details: details, Err: err}
}
