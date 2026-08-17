package status

import "testing"

func TestValidateTransition(t *testing.T) {
	tests := []struct {
		from, to string
		wantErr  bool
	}{
		{"PLANNED", "PRECOOLING", false},
		{"PLANNED", "READY", true},
		{"IN_TRANSIT", "DELIVERED", false},
		{"RETURNED", "ABORTED", true},
		{"UNKNOWN", "X", true},
	}
	for _, tt := range tests {
		err := ValidateTransition(tt.from, tt.to)
		if (err != nil) != tt.wantErr {
			t.Errorf("ValidateTransition(%s,%s) error = %v, wantErr %v", tt.from, tt.to, err, tt.wantErr)
		}
	}
}
