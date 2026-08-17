package rules

import (
	"testing"

	"cryotransfer/internal/domain/entity"
)

func TestEnsureTemperatureWithinRange(t *testing.T) {
	if err := EnsureTemperatureWithinRange(-70, -80, -60); err != nil {
		t.Error("expected no error for in-range")
	}
	if err := EnsureTemperatureWithinRange(-50, -80, -60); err == nil {
		t.Error("expected error for out-of-range")
	}
}

func TestEnsureBothPartiesConfirmed(t *testing.T) {
	if err := EnsureBothPartiesConfirmed("A", "B"); err != nil {
		t.Error("expected no error")
	}
	if err := EnsureBothPartiesConfirmed("", "B"); err == nil {
		t.Error("expected error for missing from signature")
	}
}

func TestEnsureTransportBoxCanHandover(t *testing.T) {
	allowed := []entity.TransportStatus{
		entity.TransportPlanned,
		entity.TransportPrecooling,
		entity.TransportReady,
		entity.TransportOutbound,
		entity.TransportInTransit,
	}
	for _, st := range allowed {
		if err := EnsureTransportBoxCanHandover(st); err != nil {
			t.Errorf("expected handover allowed for %s, got %v", st, err)
		}
	}
	blocked := []entity.TransportStatus{
		entity.TransportDelivered,
		entity.TransportReturning,
		entity.TransportReturned,
		entity.TransportAborted,
	}
	for _, st := range blocked {
		if err := EnsureTransportBoxCanHandover(st); err == nil {
			t.Errorf("expected handover blocked for %s, got nil", st)
		}
	}
}
