package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/ai"
	"app/github"
)

type Services struct {
	AI                  ai.Extractor
	GitHub              *github.Client
	TenantID            string
	ConfidenceThreshold float64
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		AI: ai.NewClient(
			env.String("AI_PROVIDER", "mock"),
			env.String("AI_API_KEY", ""),
			env.String("AI_MODEL", "gpt-4o-mini"),
			env.String("AI_BASE_URL", "https://api.openai.com/v1"),
		),
		GitHub: github.NewClient(
			github.NormalizeMode(env.String("GITHUB_MODE", "mock")),
			env.String("GITHUB_TOKEN", ""),
			env.String("GITHUB_REPO", ""),
		),
		TenantID:            env.String("TRIAGE_TENANT_ID", "demo"),
		ConfidenceThreshold: float64(env.Int("TRIAGE_CONFIDENCE_THRESHOLD_PERCENT", 70)) / 100,
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
