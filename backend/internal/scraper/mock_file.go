package scraper

import (
	"encoding/json"
	"fmt"
	"os"
	"time"
)

// mockFileRecord is one row in data/mock_regulations.json (hot-reloadable fixtures).
type mockFileRecord struct {
	Source        string `json:"source"`
	Title         string `json:"title"`
	URL           string `json:"url"`
	Excerpt       string `json:"excerpt"`
	DaysAgo       *int   `json:"days_ago"`
	PublishedDate string `json:"published_date"` // optional "2006-01-02"
}

// LoadMockItemsFromFile reads JSON fixtures from disk. Called on every mock-mode
// FetchAll so edits are picked up without restarting the server.
func LoadMockItemsFromFile(path string) ([]Item, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var rows []mockFileRecord
	if err := json.Unmarshal(raw, &rows); err != nil {
		return nil, fmt.Errorf("parse mock regulations JSON: %w", err)
	}
	if len(rows) == 0 {
		return nil, fmt.Errorf("mock regulations file is empty: %s", path)
	}
	now := time.Now()
	out := make([]Item, 0, len(rows))
	for i, r := range rows {
		src := r.Source
		if src != SourceRBI && src != SourceSEBI {
			return nil, fmt.Errorf("row %d: invalid source %q (want RBI or SEBI)", i, src)
		}
		if r.Title == "" || r.URL == "" {
			return nil, fmt.Errorf("row %d: title and url are required", i)
		}
		var published *time.Time
		switch {
		case r.PublishedDate != "":
			t, err := time.Parse("2006-01-02", r.PublishedDate)
			if err != nil {
				return nil, fmt.Errorf("row %d: published_date: %w", i, err)
			}
			published = &t
		case r.DaysAgo != nil:
			t := now.AddDate(0, 0, -*r.DaysAgo)
			published = &t
		default:
			t := now
			published = &t
		}
		it := Item{
			Source:        src,
			Title:         r.Title,
			URL:           r.URL,
			PublishedDate: published,
			Excerpt:       r.Excerpt,
		}
		out = append(out, it.withHashes())
	}
	return out, nil
}
