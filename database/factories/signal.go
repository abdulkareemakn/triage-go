package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Signal = factory.New(func(fake *factory.Faker) models.Signal {
	return models.Signal{
		TenantID:    "demo",
		SourceType:  "meeting_note",
		Provenance:  "fixtures/clear.md",
		ContentHash: fake.UUID(),
		Content:     fake.Sentence(),
		ReceivedAt:  fake.Now(),
	}
})
