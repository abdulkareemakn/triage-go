package models

import (
	"fmt"
	"time"

	"go.laravel.com/db"
)

const (
	RoleReviewer  = "reviewer"
	RolePublisher = "publisher"
)

const (
	StatusNeedsFollowUp = "needs_follow_up"
	StatusReady         = "ready"
	StatusApproved      = "approved"
	StatusRejected      = "rejected"
	StatusPublished     = "published"
)

const (
	PriorityP1 = "P1"
	PriorityP2 = "P2"
	PriorityP3 = "P3"
)

type Candidate struct {
	ID                int64             `json:"id"`
	SignalID          int64             `json:"signal_id"`
	TenantID          string            `json:"tenant_id"`
	Title             string            `json:"title"`
	Description       string            `json:"description"`
	Priority          string            `json:"priority"`
	Evidence          string            `json:"evidence"`
	Confidence        float64           `json:"confidence"`
	SuggestedAssignee *string           `json:"suggested_assignee"`
	Labels            db.JSON[[]string] `json:"labels"`
	Status            string            `json:"status" db:",default"`
	NeedsFollowUp     bool              `json:"needs_follow_up" db:",default"`
	FollowUpQuestion  *string           `json:"follow_up_question"`
	FollowUpAnswer    *string           `json:"follow_up_answer"`
	OverrideReason    *string           `json:"override_reason"`
	ApprovedBy        *int64            `json:"approved_by"`
	ApprovedAt        *time.Time        `json:"approved_at"`
	P1Confirmed       bool              `json:"p1_confirmed" db:",default"`
	P1Note            *string           `json:"p1_note"`
	RejectedBy        *int64            `json:"rejected_by"`
	RejectedAt        *time.Time        `json:"rejected_at"`
	RejectionReason   *string           `json:"rejection_reason"`
	PublishedAt       *time.Time        `json:"published_at"`
	IssueURL          *string           `json:"issue_url"`
	CreatedAt         time.Time         `json:"created_at"`
	UpdatedAt         time.Time         `json:"updated_at"`
}

func (c *Candidate) RequiresConfirmation() bool {
	return c.Priority == PriorityP1
}

func (c *Candidate) FollowUpCleared() bool {
	return c.FollowUpAnswer != nil || c.OverrideReason != nil
}

func (c *Candidate) StatusLabel() string {
	switch c.Status {
	case StatusNeedsFollowUp:
		return "Needs follow-up"
	case StatusReady:
		return "Ready for review"
	case StatusApproved:
		return "Approved"
	case StatusRejected:
		return "Rejected"
	case StatusPublished:
		return "Published"
	default:
		return c.Status
	}
}

func (c *Candidate) ConfidenceLabel() string {
	return fmt.Sprintf("%.0f%%", c.Confidence*100)
}
