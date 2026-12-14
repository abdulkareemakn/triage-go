// Package fixtures carries the three demo notes used to show the clear, vague,
// and P1 paths without relying on files on disk at runtime.
package fixtures

import (
	"embed"
	"sort"
)

//go:embed *.md
var files embed.FS

type Fixture struct {
	Key        string
	Label      string
	Summary    string
	SourceType string
	Content    string
}

type Summary struct {
	Key        string `json:"key"`
	Label      string `json:"label"`
	Summary    string `json:"summary"`
	SourceType string `json:"source_type"`
}

var all = []Fixture{
	{
		Key:        "clear",
		Label:      "Clear note",
		Summary:    "High confidence, clean publish path.",
		SourceType: "meeting_note",
		Content:    read("clear.md"),
	},
	{
		Key:        "vague",
		Label:      "Vague note",
		Summary:    "Low confidence, marked Needs follow-up.",
		SourceType: "meeting_note",
		Content:    read("vague.md"),
	},
	{
		Key:        "incident",
		Label:      "P1 incident",
		Summary:    "P1, needs confirmation and a written note.",
		SourceType: "production_error",
		Content:    read("incident.md"),
	},
}

func All() []Fixture {
	return all
}

func Summaries() []Summary {
	summaries := make([]Summary, len(all))
	for i, fixture := range all {
		summaries[i] = Summary{
			Key:        fixture.Key,
			Label:      fixture.Label,
			Summary:    fixture.Summary,
			SourceType: fixture.SourceType,
		}
	}
	sort.SliceStable(summaries, func(i, j int) bool {
		return summaries[i].Key < summaries[j].Key
	})

	return summaries
}

func Get(key string) (Fixture, bool) {
	for _, fixture := range all {
		if fixture.Key == key {
			return fixture, true
		}
	}

	return Fixture{}, false
}

func read(name string) string {
	content, err := files.ReadFile(name)
	if err != nil {
		panic(err)
	}

	return string(content)
}
