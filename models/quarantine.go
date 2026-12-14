package models

import "time"

type Quarantine struct {
	ID        int64     `json:"id"`
	TenantID  string    `json:"tenant_id"`
	SignalID  int64     `json:"signal_id"`
	Reason    string    `json:"reason"`
	RawOutput string    `json:"raw_output"`
	CreatedAt time.Time `json:"created_at"`
}
