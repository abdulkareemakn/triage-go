package models

import "time"

type Issue struct {
	ID          int64     `json:"id"`
	CandidateID int64     `json:"candidate_id"`
	Provider    string    `json:"provider"`
	ExternalID  string    `json:"external_id"`
	URL         string    `json:"url"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}
