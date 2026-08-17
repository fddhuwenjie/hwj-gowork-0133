package rules

import "testing"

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
