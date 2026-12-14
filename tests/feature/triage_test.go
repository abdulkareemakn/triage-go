package feature_test

import (
	"context"
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/ai"
	"app/database/factories"
	"app/models"
	"app/services"
	"app/tests"
)

func reviewer(client *laraveltest.Client) models.User {
	return client.Create(factories.User, func(user *models.User) {
		user.Name = "Riley Reviewer"
		user.Role = models.RoleReviewer
	})
}

func publisher(client *laraveltest.Client) models.User {
	return client.Create(factories.User, func(user *models.User) {
		user.Name = "Pat Publisher"
		user.Role = models.RolePublisher
	})
}

func candidateFor(client *laraveltest.Client, change func(*models.Candidate)) models.Candidate {
	signal := client.Create(factories.Signal)

	return client.Create(factories.Candidate, func(candidate *models.Candidate) {
		candidate.SignalID = signal.ID
		candidate.TenantID = signal.TenantID
		if change != nil {
			change(candidate)
		}
	})
}

func candidateURL(candidate models.Candidate, action string) string {
	if action == "" {
		return fmt.Sprintf("/candidates/%d", candidate.ID)
	}

	return fmt.Sprintf("/candidates/%d/%s", candidate.ID, action)
}

func TestPublishWithoutApprovalIsRejected(t *testing.T) {
	client := tests.New(t)
	user := publisher(client)
	candidate := candidateFor(client, nil)

	client.ActingAs(&user).
		From(candidateURL(candidate, "")).
		Post(candidateURL(candidate, "publish"), nil).
		AssertRedirectBackWithErrors("publish")

	client.AssertDatabaseCount("issues", 0)
	client.AssertDatabaseHas("candidates", db.Values{
		"id":     candidate.ID,
		"status": models.StatusReady,
	})
}

func TestReviewerCannotApprove(t *testing.T) {
	client := tests.New(t)
	user := reviewer(client)
	candidate := candidateFor(client, nil)

	client.ActingAs(&user).
		From(candidateURL(candidate, "")).
		Post(candidateURL(candidate, "approve"), nil).
		AssertRedirectBackWithErrors("role")

	client.AssertDatabaseHas("candidates", db.Values{
		"id":          candidate.ID,
		"status":      models.StatusReady,
		"approved_by": nil,
	})
}

func TestLowConfidenceNeedsAnAnswerOrOverrideBeforeApproval(t *testing.T) {
	client := tests.New(t)
	approver := publisher(client)
	reviewerUser := reviewer(client)
	question := "What is the expected behaviour?"

	candidate := candidateFor(client, func(candidate *models.Candidate) {
		candidate.Confidence = 0.55
		candidate.NeedsFollowUp = true
		candidate.Status = models.StatusNeedsFollowUp
		candidate.FollowUpQuestion = &question
	})

	client.ActingAs(&approver).
		From(candidateURL(candidate, "")).
		Post(candidateURL(candidate, "approve"), nil).
		AssertRedirectBackWithErrors("follow_up_answer")

	client.AssertDatabaseHas("candidates", db.Values{
		"id":     candidate.ID,
		"status": models.StatusNeedsFollowUp,
	})

	client.ActingAs(&reviewerUser).
		Post(candidateURL(candidate, "answer"), url.Values{"answer": {"It affects the beta workspace only."}}).
		AssertRedirect(candidateURL(candidate, ""))

	client.ActingAs(&approver).
		Post(candidateURL(candidate, "approve"), nil).
		AssertRedirect(candidateURL(candidate, ""))

	client.AssertDatabaseHas("candidates", db.Values{
		"id":     candidate.ID,
		"status": models.StatusApproved,
	})
}

func TestP1ApprovalRequiresConfirmationAndAWrittenNote(t *testing.T) {
	client := tests.New(t)
	user := publisher(client)
	candidate := candidateFor(client, func(candidate *models.Candidate) {
		candidate.Priority = models.PriorityP1
	})

	client.ActingAs(&user).
		From(candidateURL(candidate, "")).
		Post(candidateURL(candidate, "approve"), url.Values{"p1_confirmed": {"on"}}).
		AssertRedirectBackWithErrors("p1_note")

	client.ActingAs(&user).
		From(candidateURL(candidate, "")).
		Post(candidateURL(candidate, "approve"), url.Values{
			"p1_confirmed": {"on"},
			"p1_note":      {"  "},
		}).
		AssertRedirectBackWithErrors("p1_note")

	client.AssertDatabaseHas("candidates", db.Values{
		"id":     candidate.ID,
		"status": models.StatusReady,
	})

	client.ActingAs(&user).
		Post(candidateURL(candidate, "approve"), url.Values{
			"p1_confirmed": {"on"},
			"p1_note":      {"Page is down for all users; rollback approved by the incident lead."},
		}).
		AssertRedirect(candidateURL(candidate, ""))

	client.AssertDatabaseHas("candidates", db.Values{
		"id":     candidate.ID,
		"status": models.StatusApproved,
	})
}

func TestPublishRetryCreatesExactlyOneIssue(t *testing.T) {
	client := tests.New(t)
	user := publisher(client)
	candidate := candidateFor(client, func(candidate *models.Candidate) {
		candidate.Status = models.StatusApproved
	})

	client.ActingAs(&user).
		Post(candidateURL(candidate, "publish"), nil).
		AssertRedirect(candidateURL(candidate, ""))

	client.ActingAs(&user).
		Post(candidateURL(candidate, "publish"), nil).
		AssertRedirect(candidateURL(candidate, ""))

	client.AssertDatabaseCount("issues", 1)
	client.AssertDatabaseHas("candidates", db.Values{
		"id":     candidate.ID,
		"status": models.StatusPublished,
	})
}

type invalidExtractor struct{}

func (invalidExtractor) Extract(context.Context, string) (ai.Draft, string, error) {
	return ai.Draft{}, `{"title": 42}`, fmt.Errorf("%w: title must be text", ai.ErrInvalidOutput)
}

func TestInvalidModelOutputIsQuarantinedWithNoCandidate(t *testing.T) {
	client := tests.New(t)
	user := reviewer(client)
	services.From(client.Context()).AI = invalidExtractor{}

	client.ActingAs(&user).
		Post("/signals", url.Values{
			"content":     {"The export is broken."},
			"source_type": {"meeting_note"},
		}).
		AssertRedirect("/")

	client.AssertDatabaseCount("candidates", 0)
	client.AssertDatabaseCount("quarantines", 1)
	client.AssertDatabaseHas("audits", db.Values{"action": "quarantine", "actor_name": "System"})
}

func TestEveryStateChangeWritesAnAuditRecord(t *testing.T) {
	client := tests.New(t)
	approver := publisher(client)
	reviewerUser := reviewer(client)
	question := "Which customer is affected?"

	followUp := candidateFor(client, func(candidate *models.Candidate) {
		candidate.NeedsFollowUp = true
		candidate.Status = models.StatusNeedsFollowUp
		candidate.FollowUpQuestion = &question
	})
	rejected := candidateFor(client, nil)
	overridden := candidateFor(client, func(candidate *models.Candidate) {
		candidate.NeedsFollowUp = true
		candidate.Status = models.StatusNeedsFollowUp
	})

	client.ActingAs(&reviewerUser).Patch(candidateURL(followUp, ""), url.Values{
		"title":       {"Export fails on large accounts"},
		"description": {"Export times out above 10,000 records."},
		"priority":    {"P2"},
		"labels":      {"bug, export"},
	}).AssertRedirect(candidateURL(followUp, ""))

	client.ActingAs(&reviewerUser).
		Post(candidateURL(followUp, "answer"), url.Values{"answer": {"Northwind only."}})
	client.ActingAs(&approver).Post(candidateURL(followUp, "approve"), nil)
	client.ActingAs(&approver).Post(candidateURL(followUp, "publish"), nil)

	client.ActingAs(&reviewerUser).
		Post(candidateURL(rejected, "reject"), url.Values{"reason": {"Duplicate of the export work."}})
	client.ActingAs(&approver).
		Post(candidateURL(overridden, "override"), url.Values{"reason": {"Incident call confirmed the scope."}})

	client.ActingAs(&reviewerUser).
		Post("/signals/fixtures", url.Values{"fixture": {"clear"}})

	services.From(client.Context()).AI = invalidExtractor{}
	client.ActingAs(&reviewerUser).
		Post("/signals", url.Values{"content": {"bad output"}, "source_type": {"meeting_note"}})

	audits, err := model.Query[models.Audit]().OrderBy("id").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	seen := map[string]int{}
	for _, audit := range audits {
		seen[audit.Action]++
		if audit.CorrelationID == "" {
			t.Fatalf("audit %d has no correlation ID", audit.ID)
		}
	}

	for _, action := range []string{"create", "edit", "follow_up", "approve", "publish", "reject", "override", "quarantine"} {
		if seen[action] == 0 {
			t.Errorf("expected an audit record for %q, got %v", action, seen)
		}
	}

	if seen["publish"] != 1 {
		t.Errorf("expected exactly one publish audit on retry, got %d", seen["publish"])
	}
}

func TestFixturesLandInTheExpectedReviewState(t *testing.T) {
	client := tests.New(t)
	user := reviewer(client)

	cases := []struct {
		fixture       string
		status        string
		priority      string
		needsFollowUp bool
	}{
		{"clear", models.StatusReady, models.PriorityP2, false},
		{"vague", models.StatusNeedsFollowUp, models.PriorityP3, true},
		{"incident", models.StatusReady, models.PriorityP1, false},
	}

	for _, testCase := range cases {
		client.ActingAs(&user).
			Post("/signals/fixtures", url.Values{"fixture": {testCase.fixture}}).
			AssertRedirectContains("/candidates/")

		candidates, err := model.Query[models.Candidate]().
			WhereEq("tenant_id", "demo").
			Latest("id").
			Limit(1).
			Get(client.Context())
		if err != nil {
			t.Fatal(err)
		}
		if len(candidates) != 1 {
			t.Fatalf("fixture %q created no candidate", testCase.fixture)
		}

		candidate := candidates[0]
		if candidate.Status != testCase.status {
			t.Errorf("fixture %q status = %q, want %q", testCase.fixture, candidate.Status, testCase.status)
		}
		if candidate.Priority != testCase.priority {
			t.Errorf("fixture %q priority = %q, want %q", testCase.fixture, candidate.Priority, testCase.priority)
		}
		if candidate.NeedsFollowUp != testCase.needsFollowUp {
			t.Errorf("fixture %q needs follow-up = %v, want %v", testCase.fixture, candidate.NeedsFollowUp, testCase.needsFollowUp)
		}
	}
}

func TestIngestNormalisesTheSignalRecord(t *testing.T) {
	client := tests.New(t)
	user := reviewer(client)

	client.ActingAs(&user).
		Post("/signals", url.Values{
			"content":     {"Export times out above 10,000 records."},
			"source_type": {"meeting_note"},
			"provenance":  {"Weekly customer call, 14 Dec"},
		}).
		AssertRedirectContains("/candidates/")

	signals, err := model.Query[models.Signal]().Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(signals) != 1 {
		t.Fatalf("expected one signal, got %d", len(signals))
	}

	signal := signals[0]
	if signal.TenantID != "demo" {
		t.Errorf("tenant = %q, want demo", signal.TenantID)
	}
	if signal.SourceType != "meeting_note" {
		t.Errorf("source type = %q, want meeting_note", signal.SourceType)
	}
	if signal.Provenance != "Weekly customer call, 14 Dec" {
		t.Errorf("provenance = %q", signal.Provenance)
	}
	if len(signal.ContentHash) != 64 {
		t.Errorf("content hash %q is not a SHA-256 hex digest", signal.ContentHash)
	}
	if signal.ReceivedAt.IsZero() {
		t.Error("received_at was not stored")
	}
}

func TestRoleSwitcherLogsInTheSeededRole(t *testing.T) {
	client := tests.New(t)
	user := publisher(client)

	client.Post("/role", url.Values{"role": {models.RolePublisher}}).
		AssertRedirect("/").
		AssertAuthenticatedAs(&user)
	client.AssertDatabaseHas("audits", db.Values{"action": "role", "actor_name": "Pat Publisher"})
}
