package entity

import "time"

type RuleVersion struct {
	ID            int64     `json:"id"`
	RuleCode      string    `json:"rule_code"`
	Version       int       `json:"version"`
	Description   string    `json:"description"`
	EffectiveFrom time.Time `json:"effective_from"`
	EffectiveTo   *time.Time `json:"effective_to,omitempty"`
	Active        bool      `json:"active"`
}
