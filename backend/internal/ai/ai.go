// Package ai wraps the Gemini Generative Language API.
//
// Design notes:
//   - We call the REST endpoint directly via net/http (no SDK dependency).
//   - We force JSON output using `responseMimeType=application/json` plus a
//     structured JSON-schema `responseSchema` — Gemini is extremely
//     deterministic in this mode so parsing is reliable.
//   - If GEMINI_API_KEY is not configured, Analyze falls back to a local
//     heuristic analyzer (heuristic.go) so the dashboard has data during dev.
package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type RiskLevel string

const (
	RiskLow    RiskLevel = "LOW"
	RiskMedium RiskLevel = "MEDIUM"
	RiskHigh   RiskLevel = "HIGH"
)

// Analysis is the structured JSON the model returns.
// Keep this in sync with the responseSchema below.
type Analysis struct {
	Summary        string    `json:"summary"`
	AffectedAreas  []string  `json:"affected_areas"`
	RiskLevel      RiskLevel `json:"risk_level"`
	RiskScore      int       `json:"risk_score"`
	ImpactFactor   int       `json:"impact_factor"`
	UrgencyFactor  int       `json:"urgency_factor"`
	PenaltyFactor  int       `json:"penalty_factor"`
	Rationale      string    `json:"rationale"`
	Tasks          []Task    `json:"tasks"`
}

type Task struct {
	Title        string `json:"title"`
	Description  string `json:"description"`
	Owner        string `json:"owner"`
	DeadlineDays int    `json:"deadline_days"`
}

// Analyzer is the interface the orchestrator depends on.
type Analyzer interface {
	Analyze(ctx context.Context, source, title, url, excerpt string) (*Analysis, error)
	AnalyzeChange(ctx context.Context, source, title, url, oldTitle, oldExcerpt, newTitle, newExcerpt string) (*ChangeAnalysis, error)
}

type GeminiClient struct {
	apiKey string
	model  string
	client *http.Client
}

func NewGemini(apiKey, model string) *GeminiClient {
	if model == "" {
		model = "gemini-2.0-flash"
	}
	return &GeminiClient{
		apiKey: apiKey,
		model:  model,
		client: &http.Client{Timeout: 45 * time.Second},
	}
}

// Analyze builds a structured prompt and parses the JSON response.
func (g *GeminiClient) Analyze(ctx context.Context, source, title, url, excerpt string) (*Analysis, error) {
	prompt := buildPrompt(source, title, url, excerpt)

	reqBody := geminiRequest{
		Contents: []geminiContent{{
			Role:  "user",
			Parts: []geminiPart{{Text: prompt}},
		}},
		GenerationConfig: generationConfig{
			Temperature:       0.2,
			TopP:              0.9,
			MaxOutputTokens:   2048,
			ResponseMimeType:  "application/json",
			ResponseSchema:    responseSchema(),
		},
		SafetySettings: defaultSafety(),
	}

	raw, err := g.call(ctx, reqBody)
	if err != nil {
		return nil, err
	}

	var an Analysis
	if err := json.Unmarshal(raw, &an); err != nil {
		return nil, fmt.Errorf("parse gemini response: %w (raw=%s)", err, truncate(string(raw), 500))
	}
	normalize(&an)
	return &an, nil
}

func (g *GeminiClient) call(ctx context.Context, body geminiRequest) (json.RawMessage, error) {
	url := fmt.Sprintf("https://generativelanguage.googleapis.com/v1beta/models/%s:generateContent?key=%s", g.model, g.apiKey)

	buf, _ := json.Marshal(body)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(buf))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := g.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("gemini http: %w", err)
	}
	defer resp.Body.Close()
	respBody, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("gemini status %d: %s", resp.StatusCode, truncate(string(respBody), 300))
	}

	var parsed geminiResponse
	if err := json.Unmarshal(respBody, &parsed); err != nil {
		return nil, fmt.Errorf("decode wrapper: %w", err)
	}
	if len(parsed.Candidates) == 0 || len(parsed.Candidates[0].Content.Parts) == 0 {
		return nil, fmt.Errorf("empty gemini response")
	}
	return json.RawMessage(parsed.Candidates[0].Content.Parts[0].Text), nil
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}

// normalize clamps numeric fields and enforces invariants, so downstream code
// can trust the values. Belt-and-suspenders — responseSchema already guards
// most of this but the model can still surprise us.
func normalize(a *Analysis) {
	if a.RiskScore < 0 {
		a.RiskScore = 0
	}
	if a.RiskScore > 100 {
		a.RiskScore = 100
	}
	clamp := func(v *int) {
		if *v < 1 {
			*v = 1
		}
		if *v > 10 {
			*v = 10
		}
	}
	clamp(&a.ImpactFactor)
	clamp(&a.UrgencyFactor)
	clamp(&a.PenaltyFactor)

	switch a.RiskLevel {
	case RiskLow, RiskMedium, RiskHigh:
	default:
		switch {
		case a.RiskScore >= 70:
			a.RiskLevel = RiskHigh
		case a.RiskScore >= 40:
			a.RiskLevel = RiskMedium
		default:
			a.RiskLevel = RiskLow
		}
	}

	for i := range a.Tasks {
		if a.Tasks[i].DeadlineDays <= 0 {
			a.Tasks[i].DeadlineDays = 30
		}
		if a.Tasks[i].Owner == "" {
			a.Tasks[i].Owner = "Compliance Team"
		}
	}
}
