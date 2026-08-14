package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
)

// TeamImpact is one row in the regulatory change email: which internal team,
// how they are affected, what to change, and by when.
type TeamImpact struct {
	Team           string `json:"team"`
	HowAffected    string `json:"how_affected"`
	RequiredChange string `json:"required_change"`
	DeadlineDays   int    `json:"deadline_days"`
}

// ChangeAnalysis is returned when comparing a prior snapshot to new text.
// It carries the same task/risk payload as Analysis plus a crisp delta narrative.
type ChangeAnalysis struct {
	ChangeSummary       string       `json:"change_summary"`
	TeamImpacts         []TeamImpact `json:"team_impacts"`
	OverallDeadlineDays int          `json:"overall_deadline_days"`
	Summary             string       `json:"summary"`
	AffectedAreas       []string     `json:"affected_areas"`
	RiskLevel           RiskLevel    `json:"risk_level"`
	RiskScore           int          `json:"risk_score"`
	ImpactFactor        int          `json:"impact_factor"`
	UrgencyFactor       int          `json:"urgency_factor"`
	PenaltyFactor       int          `json:"penalty_factor"`
	Rationale           string       `json:"rationale"`
	Tasks               []Task       `json:"tasks"`
}

func changeResponseSchema() *schema {
	teamImpact := &schema{
		Type: "OBJECT",
		Properties: map[string]*schema{
			"team":            {Type: "STRING"},
			"how_affected":    {Type: "STRING"},
			"required_change": {Type: "STRING"},
			"deadline_days":   {Type: "INTEGER"},
		},
		Required: []string{"team", "how_affected", "required_change", "deadline_days"},
	}
	taskSchema := &schema{
		Type: "OBJECT",
		Properties: map[string]*schema{
			"title":         {Type: "STRING"},
			"description":   {Type: "STRING"},
			"owner":         {Type: "STRING"},
			"deadline_days": {Type: "INTEGER"},
		},
		Required: []string{"title", "description", "owner", "deadline_days"},
	}
	return &schema{
		Type: "OBJECT",
		Properties: map[string]*schema{
			"change_summary":         {Type: "STRING"},
			"team_impacts":           {Type: "ARRAY", Items: teamImpact},
			"overall_deadline_days":  {Type: "INTEGER"},
			"summary":                {Type: "STRING"},
			"affected_areas":         {Type: "ARRAY", Items: &schema{Type: "STRING"}},
			"risk_level":             {Type: "STRING", Enum: []string{"LOW", "MEDIUM", "HIGH"}},
			"risk_score":             {Type: "INTEGER"},
			"impact_factor":          {Type: "INTEGER"},
			"urgency_factor":         {Type: "INTEGER"},
			"penalty_factor":         {Type: "INTEGER"},
			"rationale":              {Type: "STRING"},
			"tasks":                  {Type: "ARRAY", Items: taskSchema},
		},
		Required: []string{"change_summary", "team_impacts", "overall_deadline_days", "summary",
			"affected_areas", "risk_level", "risk_score", "impact_factor", "urgency_factor",
			"penalty_factor", "tasks"},
	}
}

func buildChangePrompt(source, title, url, oldTitle, oldExcerpt, newTitle, newExcerpt string) string {
	return fmt.Sprintf(`You are a senior compliance officer. Compare TWO snapshots of the same %s regulation.

REGULATOR: %s
URL: %s

--- PREVIOUS VERSION (stored in our system) ---
Title: %s
Text: %s

--- CURRENT VERSION (just observed) ---
Title: %s
Text: %s

TASK
Produce ONE JSON object matching the schema.

1. "change_summary": 3-5 crisp sentences stating EXACTLY what changed (new obligations, tighter deadlines, new scope). If nothing material changed, say so and set team_impacts to minimal follow-ups.

2. "team_impacts": 2-6 items. Each maps to ONE internal team (Compliance, Legal, Engineering, Product, Risk, Operations, Finance, Customer Support).
   - how_affected: one sentence
   - required_change: concrete action that team must take
   - deadline_days: days from today to complete THAT action (integer > 0)

3. "overall_deadline_days": single number — the firm-wide deadline for full compliance (max of critical paths, realistic).

4. Also fill summary, affected_areas, risk factors, risk_score (formula: round(impact*urgency*penalty*100/1000) clamped 0-100), risk_level (HIGH if >=70), rationale, tasks (2-5 actionable tasks; may overlap team_impacts).

Output JSON only. No markdown.`, source, source, url, oldTitle, truncateForPrompt(oldExcerpt, 3500), newTitle, truncateForPrompt(newExcerpt, 3500))
}

// AnalyzeChange compares prior vs current text. Implemented on GeminiClient and HeuristicAnalyzer.
func (g *GeminiClient) AnalyzeChange(ctx context.Context, source, title, url, oldTitle, oldExcerpt, newTitle, newExcerpt string) (*ChangeAnalysis, error) {
	prompt := buildChangePrompt(source, title, url, oldTitle, oldExcerpt, newTitle, newExcerpt)
	reqBody := geminiRequest{
		Contents: []geminiContent{{Role: "user", Parts: []geminiPart{{Text: prompt}}}},
		GenerationConfig: generationConfig{
			Temperature:      0.15,
			TopP:             0.85,
			MaxOutputTokens:  3072,
			ResponseMimeType: "application/json",
			ResponseSchema:   changeResponseSchema(),
		},
		SafetySettings: defaultSafety(),
	}
	raw, err := g.call(ctx, reqBody)
	if err != nil {
		return nil, err
	}
	var ca ChangeAnalysis
	if err := json.Unmarshal(raw, &ca); err != nil {
		return nil, fmt.Errorf("parse change analysis: %w (raw=%s)", err, truncate(string(raw), 400))
	}
	normalizeChange(&ca)
	return &ca, nil
}

func normalizeChange(c *ChangeAnalysis) {
	if c.OverallDeadlineDays <= 0 {
		c.OverallDeadlineDays = 30
	}
	if c.OverallDeadlineDays > 365 {
		c.OverallDeadlineDays = 365
	}
	an := Analysis{
		Summary: c.Summary, AffectedAreas: c.AffectedAreas, RiskLevel: c.RiskLevel, RiskScore: c.RiskScore,
		ImpactFactor: c.ImpactFactor, UrgencyFactor: c.UrgencyFactor, PenaltyFactor: c.PenaltyFactor,
		Rationale: c.Rationale, Tasks: c.Tasks,
	}
	normalize(&an)
	c.Summary, c.AffectedAreas = an.Summary, an.AffectedAreas
	c.RiskLevel, c.RiskScore = an.RiskLevel, an.RiskScore
	c.ImpactFactor, c.UrgencyFactor, c.PenaltyFactor = an.ImpactFactor, an.UrgencyFactor, an.PenaltyFactor
	c.Rationale = an.Rationale
	c.Tasks = an.Tasks
	for i := range c.TeamImpacts {
		if c.TeamImpacts[i].DeadlineDays <= 0 {
			c.TeamImpacts[i].DeadlineDays = c.OverallDeadlineDays
		}
		if c.TeamImpacts[i].Team == "" {
			c.TeamImpacts[i].Team = "Compliance Team"
		}
	}
	if c.ChangeSummary == "" {
		c.ChangeSummary = "Regulatory text was updated; review team impacts below."
	}
}

// --- Heuristic change path ---

func (h *HeuristicAnalyzer) AnalyzeChange(ctx context.Context, source, title, url, oldTitle, oldExcerpt, newTitle, newExcerpt string) (*ChangeAnalysis, error) {
	an, err := h.Analyze(ctx, source, newTitle, url, newExcerpt)
	if err != nil {
		return nil, err
	}
	diff := summarizeDiff(oldTitle+"\n"+oldExcerpt, newTitle+"\n"+newExcerpt)
	teams := teamImpactsFromTasks(an.Tasks, an.AffectedAreas)
	overall := maxDeadlineDays(teams, an.Tasks)
	ca := &ChangeAnalysis{
		ChangeSummary:         "Updated regulatory text detected. " + diff,
		TeamImpacts:         teams,
		OverallDeadlineDays: overall,
		Summary:             an.Summary,
		AffectedAreas:       an.AffectedAreas,
		RiskLevel:           an.RiskLevel,
		RiskScore:           an.RiskScore,
		ImpactFactor:        an.ImpactFactor,
		UrgencyFactor:       an.UrgencyFactor,
		PenaltyFactor:       an.PenaltyFactor,
		Rationale:           an.Rationale,
		Tasks:               an.Tasks,
	}
	normalizeChange(ca)
	return ca, nil
}

// TeamImpactsFromAnalysis maps a first-time Analysis into team-level rows for email alerts.
func TeamImpactsFromAnalysis(an *Analysis) []TeamImpact {
	if an == nil {
		return nil
	}
	return teamImpactsFromTasks(an.Tasks, an.AffectedAreas)
}

func teamImpactsFromTasks(tasks []Task, areas []string) []TeamImpact {
	var out []TeamImpact
	seen := map[string]struct{}{}
	for _, t := range tasks {
		team := t.Owner
		if team == "" {
			team = "Compliance Team"
		}
		if _, ok := seen[team]; ok {
			continue
		}
		seen[team] = struct{}{}
		out = append(out, TeamImpact{
			Team:           team,
			HowAffected:    "This team owns workstreams tied to: " + joinAreas(areas),
			RequiredChange: t.Description,
			DeadlineDays:   t.DeadlineDays,
		})
		if len(out) >= 6 {
			break
		}
	}
	if len(out) == 0 {
		out = append(out, TeamImpact{
			Team:           "Compliance Team",
			HowAffected:    "Primary owner for regulatory implementation.",
			RequiredChange: "Review the updated circular and align internal policy.",
			DeadlineDays:   14,
		})
	}
	return out
}

func joinAreas(a []string) string {
	if len(a) == 0 {
		return "general compliance"
	}
	b := bytes.Buffer{}
	for i, s := range a {
		if i > 0 {
			b.WriteString(", ")
		}
		b.WriteString(s)
	}
	return b.String()
}

func maxDeadlineDays(teams []TeamImpact, tasks []Task) int {
	max := 14
	for _, t := range teams {
		if t.DeadlineDays > max {
			max = t.DeadlineDays
		}
	}
	for _, t := range tasks {
		if t.DeadlineDays > max {
			max = t.DeadlineDays
		}
	}
	if max > 365 {
		return 365
	}
	return max
}

func summarizeDiff(oldText, newText string) string {
	if oldText == newText {
		return "No textual difference vs stored snapshot (hash may differ due to whitespace)."
	}
	// Very small heuristic diff for offline mode
	if len(newText) > len(oldText)+20 {
		return "The new version expands requirements or adds obligations compared to the prior text."
	}
	if len(newText)+20 < len(oldText) {
		return "The new version shortens or narrows the prior requirements; confirm which obligations still apply."
	}
	return "Content differs from the prior snapshot; compare both versions line-by-line in the source PDF."
}
