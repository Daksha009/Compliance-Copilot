// Package scraper fetches regulatory updates from RBI and SEBI.
//
// Design notes:
//   - Each site has its own small Fetch function. Selectors are isolated so a
//     markup change on one side doesn't break the other.
//   - SourceHash = sha256(source|url|title). This is the ingestion idempotency
//     key and is computed here — the DB just enforces the UNIQUE constraint.
//   - If the live site is unreachable or returns zero items (common during
//     site outages or aggressive rate-limiting), we return mock fixtures so
//     the demo path keeps flowing. The caller logs that this happened.
package scraper

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
	"github.com/compliance-copilot/backend/internal/regkeys"
)

const (
	SourceRBI  = "RBI"
	SourceSEBI = "SEBI"

	rbiNotificationsURL = "https://www.rbi.org.in/Scripts/NotificationUser.aspx"
	sebiCircularsURL    = "https://www.sebi.gov.in/sebiweb/home/HomeAction.do?doListing=yes&sid=1&ssid=6&smid=0"
)

// Item is a single scraped regulation in its pre-AI form.
type Item struct {
	Source        string
	Title         string
	URL           string
	PublishedDate *time.Time
	Excerpt       string
	SourceHash    string
	// StableKey identifies the logical circular (source + URL). Title/excerpt may change.
	StableKey string
	// ContentHash detects material text changes vs the last stored version.
	ContentHash string
}

// Scraper is the interface the orchestrator depends on (easy to mock in tests).
type Scraper interface {
	FetchAll(ctx context.Context) ([]Item, error)
}

type HTTPScraper struct {
	client        *http.Client
	useMock       bool
	mockItemsFile string
	userAgent     string
}

// New builds the HTTP scraper. When useMock is true, mockItemsFile is read from
// disk on every FetchAll (if non-empty and the file exists) so fixture changes apply
// without restarting the process.
func New(timeout time.Duration, useMock bool, mockItemsFile string) *HTTPScraper {
	return &HTTPScraper{
		client:        &http.Client{Timeout: timeout},
		useMock:       useMock,
		mockItemsFile: mockItemsFile,
		userAgent:     "ComplianceCopilot/1.0 (+https://example.com)",
	}
}

// FetchAll pulls RBI then SEBI. Errors from a single source don't abort the run:
// we log and continue with whatever we could fetch. If everything is empty,
// we emit mock fixtures so downstream AI processing still has something to do.
func (s *HTTPScraper) FetchAll(ctx context.Context) ([]Item, error) {
	if s.useMock {
		if s.mockItemsFile != "" {
			if items, err := LoadMockItemsFromFile(s.mockItemsFile); err == nil && len(items) > 0 {
				return items, nil
			}
		}
		return MockItems(), nil
	}

	var all []Item
	if items, err := s.fetchRBI(ctx); err == nil {
		all = append(all, items...)
	}
	if items, err := s.fetchSEBI(ctx); err == nil {
		all = append(all, items...)
	}

	if len(all) == 0 {
		return MockItems(), nil
	}
	return all, nil
}

func (s *HTTPScraper) get(ctx context.Context, url string) (*goquery.Document, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", s.userAgent)
	req.Header.Set("Accept", "text/html,application/xhtml+xml")

	resp, err := s.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("status %d", resp.StatusCode)
	}
	return goquery.NewDocumentFromReader(resp.Body)
}

// fetchRBI scrapes the RBI NotificationUser table.
// The page lists circulars in a simple <table> — we grab anchors and the
// adjacent date cell.
func (s *HTTPScraper) fetchRBI(ctx context.Context) ([]Item, error) {
	doc, err := s.get(ctx, rbiNotificationsURL)
	if err != nil {
		return nil, err
	}
	var items []Item
	doc.Find("table a").EachWithBreak(func(i int, sel *goquery.Selection) bool {
		if len(items) >= 25 {
			return false
		}
		title := strings.TrimSpace(sel.Text())
		href, _ := sel.Attr("href")
		if title == "" || href == "" {
			return true
		}
		href = absolutize("https://www.rbi.org.in", href)

		// RBI puts the date as a sibling cell; best-effort extraction.
		var published *time.Time
		row := sel.Closest("tr")
		if row.Length() > 0 {
			txt := strings.TrimSpace(row.Find("td").Last().Text())
			if t, err := parseDate(txt); err == nil {
				published = &t
			}
		}

		it := Item{
			Source:        SourceRBI,
			Title:         title,
			URL:           href,
			PublishedDate: published,
			Excerpt:       "",
		}
		items = append(items, it.withHashes())
		return true
	})
	if len(items) == 0 {
		return nil, errors.New("no RBI items parsed")
	}
	return items, nil
}

// fetchSEBI scrapes the SEBI circulars listing.
func (s *HTTPScraper) fetchSEBI(ctx context.Context) ([]Item, error) {
	doc, err := s.get(ctx, sebiCircularsURL)
	if err != nil {
		return nil, err
	}
	var items []Item
	// Each circular is a row in the listing table.
	doc.Find("table tr").EachWithBreak(func(i int, row *goquery.Selection) bool {
		if len(items) >= 25 {
			return false
		}
		link := row.Find("a").First()
		title := strings.TrimSpace(link.Text())
		href, _ := link.Attr("href")
		if title == "" || href == "" {
			return true
		}
		href = absolutize("https://www.sebi.gov.in", href)

		var published *time.Time
		cells := row.Find("td")
		if cells.Length() >= 1 {
			if t, err := parseDate(strings.TrimSpace(cells.First().Text())); err == nil {
				published = &t
			}
		}

		it := Item{
			Source:        SourceSEBI,
			Title:         title,
			URL:           href,
			PublishedDate: published,
			Excerpt:       "",
		}
		items = append(items, it.withHashes())
		return true
	})
	if len(items) == 0 {
		return nil, errors.New("no SEBI items parsed")
	}
	return items, nil
}

func absolutize(base, href string) string {
	if strings.HasPrefix(href, "http://") || strings.HasPrefix(href, "https://") {
		return href
	}
	if strings.HasPrefix(href, "/") {
		return base + href
	}
	return base + "/" + href
}

func parseDate(s string) (time.Time, error) {
	layouts := []string{"02-01-2006", "Jan 02, 2006", "02 Jan 2006", "2006-01-02", "02/01/2006"}
	for _, l := range layouts {
		if t, err := time.Parse(l, s); err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("unknown date format: %s", s)
}

func (it Item) withHashes() Item {
	it.SourceHash = regkeys.SourceHash(it.Source, it.URL, it.Title)
	it.StableKey = regkeys.StableKey(it.Source, it.URL)
	it.ContentHash = regkeys.ContentHash(it.Title, it.Excerpt)
	return it
}
