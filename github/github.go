// Package github publishes an approved candidate into the external tracker.
// GITHUB_MODE=mock keeps the demo local; GITHUB_MODE=live calls GitHub Issues.
package github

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

type Issue struct {
	ExternalID string
	URL        string
}

type Client struct {
	mode  string
	token string
	repo  string
	http  *http.Client
}

func NewClient(mode, token, repo string) *Client {
	if mode == "" {
		mode = "mock"
	}

	return &Client{
		mode:  mode,
		token: token,
		repo:  repo,
		http:  &http.Client{Timeout: 30 * time.Second},
	}
}

// CreateIssue is the only function that talks to the tracker. The caller
// passes a candidate ID so the mock URL stays stable across retries.
func (c *Client) CreateIssue(ctx context.Context, candidateID int64, title, body string) (Issue, error) {
	if c.mode != "live" {
		return Issue{
			ExternalID: fmt.Sprintf("mock-%d", candidateID),
			URL:        fmt.Sprintf("https://github.com/triage-demo/triage-go/issues/%d", candidateID),
		}, nil
	}

	if c.token == "" || c.repo == "" {
		return Issue{}, errors.New("github: GITHUB_TOKEN and GITHUB_REPO are required when GITHUB_MODE=live")
	}

	payload, err := json.Marshal(map[string]any{"title": title, "body": body})
	if err != nil {
		return Issue{}, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		"https://api.github.com/repos/"+c.repo+"/issues", bytes.NewReader(payload))
	if err != nil {
		return Issue{}, err
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	req.Header.Set("Content-Type", "application/json")

	res, err := c.http.Do(req)
	if err != nil {
		return Issue{}, err
	}
	defer res.Body.Close()

	var created struct {
		ID      int64  `json:"id"`
		Number  int64  `json:"number"`
		HTMLURL string `json:"html_url"`
		Message string `json:"message"`
	}
	if err := json.NewDecoder(res.Body).Decode(&created); err != nil {
		return Issue{}, fmt.Errorf("github: decode response: %w", err)
	}
	if res.StatusCode < 200 || res.StatusCode > 299 {
		return Issue{}, fmt.Errorf("github: returned %d: %s", res.StatusCode, created.Message)
	}

	return Issue{ExternalID: fmt.Sprintf("%d", created.Number), URL: created.HTMLURL}, nil
}

// NormalizeMode reports whether the configured mode is supported.
func NormalizeMode(mode string) string {
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case "live":
		return "live"
	default:
		return "mock"
	}
}
