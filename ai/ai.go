// Package ai proposes a candidate from a normalised signal. The HTTP call to a
// model provider lives behind Extractor so the rest of the application only
// sees a validated candidate draft.
package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// ErrInvalidOutput marks model output that failed schema validation. Ingesting
// code quarantines that output instead of creating a partial candidate.
var ErrInvalidOutput = errors.New("invalid model output")

type Draft struct {
	Title             string   `json:"title"`
	Description       string   `json:"description"`
	Priority          string   `json:"priority"`
	Evidence          string   `json:"evidence"`
	Confidence        float64  `json:"confidence"`
	SuggestedAssignee *string  `json:"suggested_assignee"`
	Labels            []string `json:"labels"`
}

type Extractor interface {
	Extract(ctx context.Context, content string) (Draft, string, error)
}

type Client struct {
	provider string
	apiKey   string
	model    string
	baseURL  string
	http     *http.Client
}

func NewClient(provider, apiKey, model, baseURL string) *Client {
	if provider == "" {
		provider = "mock"
	}
	if model == "" {
		model = "gpt-4o-mini"
	}
	if baseURL == "" {
		baseURL = "https://api.openai.com/v1"
	}

	return &Client{
		provider: provider,
		apiKey:   apiKey,
		model:    model,
		baseURL:  strings.TrimRight(baseURL, "/"),
		http:     &http.Client{Timeout: 30 * time.Second},
	}
}

func (c *Client) Extract(ctx context.Context, content string) (Draft, string, error) {
	var (
		raw string
		err error
	)

	switch c.provider {
	case "mock":
		raw = mockOutput(content)
	case "openai":
		raw, err = c.callOpenAI(ctx, content)
	default:
		return Draft{}, "", fmt.Errorf("ai: unsupported provider %q", c.provider)
	}
	if err != nil {
		return Draft{}, raw, err
	}

	draft, err := Parse(raw)
	if err != nil {
		return Draft{}, raw, err
	}

	return draft, raw, nil
}

// Parse validates a provider response against the candidate schema. Any missing
// required field, out-of-range confidence, or unknown priority is invalid
// output.
func Parse(raw string) (Draft, error) {
	var draft Draft
	if err := json.Unmarshal([]byte(raw), &draft); err != nil {
		return Draft{}, fmt.Errorf("%w: %v", ErrInvalidOutput, err)
	}

	draft.Title = strings.TrimSpace(draft.Title)
	draft.Description = strings.TrimSpace(draft.Description)
	draft.Evidence = strings.TrimSpace(draft.Evidence)
	draft.Priority = strings.TrimSpace(draft.Priority)

	switch {
	case draft.Title == "":
		return Draft{}, fmt.Errorf("%w: title is required", ErrInvalidOutput)
	case draft.Description == "":
		return Draft{}, fmt.Errorf("%w: description is required", ErrInvalidOutput)
	case draft.Evidence == "":
		return Draft{}, fmt.Errorf("%w: evidence is required", ErrInvalidOutput)
	case draft.Priority != "P1" && draft.Priority != "P2" && draft.Priority != "P3":
		return Draft{}, fmt.Errorf("%w: priority must be P1, P2 or P3", ErrInvalidOutput)
	case draft.Confidence < 0 || draft.Confidence > 1:
		return Draft{}, fmt.Errorf("%w: confidence must be between 0 and 1", ErrInvalidOutput)
	}

	if draft.Labels == nil {
		draft.Labels = []string{}
	}

	return draft, nil
}

func (c *Client) callOpenAI(ctx context.Context, content string) (string, error) {
	if c.apiKey == "" {
		return "", errors.New("ai: AI_API_KEY is not set")
	}

	body, err := json.Marshal(map[string]any{
		"model": c.model,
		"messages": []map[string]string{
			{
				"role": "system",
				"content": `You turn raw work signals into one ticket candidate. Reply with JSON only, using this shape: ` +
					`{"title": string, "description": string, "priority": "P1"|"P2"|"P3", "evidence": string, ` +
					`"confidence": number between 0 and 1, "suggested_assignee": string|null, "labels": string[]}. ` +
					`Use "P1" only for a production incident with broad user impact. Never invent facts that are not in the signal.`,
			},
			{"role": "user", "content": content},
		},
		"temperature":     0,
		"response_format": map[string]string{"type": "json_object"},
	})
	if err != nil {
		return "", err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("Content-Type", "application/json")

	res, err := c.http.Do(req)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()

	var payload struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
		Error struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.NewDecoder(res.Body).Decode(&payload); err != nil {
		return "", fmt.Errorf("ai: decode provider response: %w", err)
	}
	if res.StatusCode < 200 || res.StatusCode > 299 {
		return "", fmt.Errorf("ai: provider returned %d: %s", res.StatusCode, payload.Error.Message)
	}
	if len(payload.Choices) == 0 {
		return "", errors.New("ai: provider returned no choices")
	}

	return payload.Choices[0].Message.Content, nil
}

// mockOutput gives the demo deterministic extraction without a provider key.
// The fixtures are written so their wording maps to a clear, vague, or incident
// result. Adding @@malformed@@ to a note returns invalid output on purpose.
func mockOutput(content string) string {
	if strings.Contains(content, "@@malformed@@") {
		return `{"title": 42, "confidence": "very sure"}`
	}

	lower := strings.ToLower(content)

	draft := Draft{
		Title:       mockTitle(content),
		Description: strings.TrimSpace(content),
		Evidence:    strings.TrimSpace(content),
		Priority:    "P3",
		Confidence:  0.89,
		Labels:      []string{"triage"},
	}

	if strings.Contains(lower, "sev-1") || strings.Contains(lower, "outage") ||
		strings.Contains(lower, "down for all users") || strings.Contains(lower, "checkout is down") {
		draft.Priority = "P1"
		draft.Confidence = 0.93
		draft.Labels = []string{"incident", "reliability"}
		assignee := "@oncall"
		draft.SuggestedAssignee = &assignee
	} else if strings.Contains(lower, "500") || strings.Contains(lower, "fail") ||
		strings.Contains(lower, "error") || strings.Contains(lower, "broken") ||
		strings.Contains(lower, "timeout") || strings.Contains(lower, "times out") {
		draft.Priority = "P2"
		draft.Confidence = 0.91
		draft.Labels = []string{"bug"}
	}

	if strings.Contains(lower, "maybe") || strings.Contains(lower, "sometime") ||
		strings.Contains(lower, "someone") || strings.Contains(lower, "not sure") ||
		strings.Contains(lower, "unclear") || strings.Contains(lower, "feels") {
		draft.Confidence = 0.55
		draft.Labels = append(draft.Labels, "needs-detail")
	}

	encoded, err := json.Marshal(draft)
	if err != nil {
		return `{"title": "unencodable"}`
	}

	return string(encoded)
}

func mockTitle(content string) string {
	for _, line := range strings.Split(content, "\n") {
		line = strings.TrimSpace(line)
		line = strings.TrimLeft(line, "#-* ")
		if line == "" {
			continue
		}
		if len(line) > 120 {
			line = line[:120]
		}

		return line
	}

	return ""
}
