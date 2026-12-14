package triage

import "errors"

var (
	ErrPublisherOnly      = errors.New("only a Publisher can do this")
	ErrReasonRequired     = errors.New("a written reason is required")
	ErrFollowUpUnresolved = errors.New("this candidate needs a follow-up answer or a Publisher override reason")
	ErrP1NoteRequired     = errors.New("a P1 candidate needs a confirmation and a written note")
	ErrNotApproved        = errors.New("this candidate has not been approved")
	ErrCannotApprove      = errors.New("this candidate cannot be approved in its current state")
	ErrCannotReject       = errors.New("this candidate cannot be rejected in its current state")
	ErrCannotEdit         = errors.New("a published candidate can no longer be edited")
)
