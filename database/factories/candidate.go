package factories

import (
	"go.laravel.com/db"
	"go.laravel.com/factory"

	"app/models"
)

var Candidate = factory.New(func(fake *factory.Faker) models.Candidate {
	return models.Candidate{
		TenantID:      "demo",
		Title:         fake.Sentence(),
		Description:   fake.Paragraph(),
		Priority:      models.PriorityP2,
		Evidence:      fake.Sentence(),
		Confidence:    0.9,
		Labels:        db.NewJSON([]string{"bug"}),
		Status:        models.StatusReady,
		NeedsFollowUp: false,
	}
})
