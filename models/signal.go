package models

import "time"

type Signal struct {
	ID          int64     `json:"id"`
	TenantID    string    `json:"tenant_id"`
	SourceType  string    `json:"source_type"`
	Provenance  string    `json:"provenance"`
	ContentHash string    `json:"content_hash"`
	Content     string    `json:"content"`
	ReceivedAt  time.Time `json:"received_at"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}
