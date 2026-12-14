package signals

import (
	"strconv"

	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/fixtures"
	"app/services"
	"app/triage"
)

func Create(r *web.Request) *web.Response {
	return inertia.Render("Signals/Create", inertia.Props{
		"fixtures": fixtures.Summaries(),
	})
}

type StoreSignal struct {
	Content    string `json:"content"`
	SourceType string `json:"source_type"`
	Provenance string `json:"provenance"`
}

func (f *StoreSignal) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Content, rule.Required, rule.Max(20000)),
		rule.Field(&f.SourceType, rule.Required),
		rule.Field(&f.Provenance, rule.Max(255)),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreSignal]()
	if err != nil {
		return web.Fail(err)
	}

	provenance := form.Provenance
	if provenance == "" {
		provenance = "Pasted note"
	}

	return ingest(r, triage.IngestInput{
		TenantID:   services.From(r).TenantID,
		SourceType: form.SourceType,
		Provenance: provenance,
		Content:    form.Content,
	})
}

type StoreFixture struct {
	Fixture string `json:"fixture"`
}

func (f *StoreFixture) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Fixture, rule.Required),
	)
}

func StoreFixtureHandler(r *web.Request) *web.Response {
	form, err := r.Validate[StoreFixture]()
	if err != nil {
		return web.Fail(err)
	}

	fixture, ok := fixtures.Get(form.Fixture)
	if !ok {
		return web.Invalid("fixture", "That fixture does not exist.")
	}

	return ingest(r, triage.IngestInput{
		TenantID:   services.From(r).TenantID,
		SourceType: fixture.SourceType,
		Provenance: "fixtures/" + fixture.Key + ".md",
		Content:    fixture.Content,
	})
}

func ingest(r *web.Request, input triage.IngestInput) *web.Response {
	result, err := triage.Ingest(r, input)
	if err != nil {
		return web.Fail(err)
	}

	if result.Quarantine != nil {
		inertia.Flash(r, "toast", "Model output was quarantined; no candidate was created.")

		return web.Redirect("/")
	}

	message := "Candidate #" + strconv.FormatInt(result.Candidate.ID, 10) + " created."
	if result.NeedsFollowUp {
		message = "Candidate #" + strconv.FormatInt(result.Candidate.ID, 10) + " needs follow-up before approval."
	}
	inertia.Flash(r, "toast", message)

	return web.RedirectRoute("candidates.show", "candidate", result.Candidate.ID)
}
