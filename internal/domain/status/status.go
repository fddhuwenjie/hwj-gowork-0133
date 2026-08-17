package status

import (
    "errors"
    "fmt"
)

type State interface {
    String() string
}

type Transition struct {
    From string
    To   string
}

var allowedTransitions = map[string][]string{
    // PLANNED must go through PRECOOLING before READY: an operator cannot
    // short-circuit pre-cooling by jumping straight to READY.
    "PLANNED":      {"PRECOOLING", "ABORTED"},
    "PRECOOLING":   {"READY", "ABORTED"},
    "READY":        {"OUTBOUND", "ABORTED"},
    "OUTBOUND":     {"IN_TRANSIT", "ABORTED"},
    "IN_TRANSIT":   {"DELIVERED", "RETURNING", "ABORTED"},
    "DELIVERED":    {"RETURNING", "ABORTED"},
    "RETURNING":    {"RETURNED", "ABORTED"},
    "RETURNED":     {},
    "ABORTED":      {},
}

func ValidateTransition(from, to string) error {
    allowed, ok := allowedTransitions[from]
    if !ok {
        return fmt.Errorf("unknown state %s", from)
    }
    for _, s := range allowed {
        if s == to {
            return nil
        }
    }
    return errors.New("illegal state transition from " + from + " to " + to)
}

func AllowedTransitions(from string) []string {
    return allowedTransitions[from]
}
