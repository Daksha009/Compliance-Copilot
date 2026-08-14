package ai

import (
	"context"
	"strings"
)

// HeuristicAnalyzer is a deterministic fallback used when no Gemini API key
// is configured. It keeps the demo working offline and behaves predictably
// for tests. The logic is intentionally simple: keyword matching maps to
// affected areas and factors, risk_score is derived by the same formula
// we tell Gemini to use.
type HeuristicAnalyzer struct{}

func NewHeuristic() *HeuristicAnalyzer { return &HeuristicAnalyzer{} }

var areaKeywords = map[string][]string{
	"KYC":               {"kyc", "know your customer", "cdd", "v-cip", "identification"},
	"AML":               {"aml", "money laundering", "pmla", "suspicious transaction"},
	"Payments":          {"payment", "upi", "prepaid", "ppi", "card", "imps", "neft"},
	"Lending":           {"lending", "loan", "advance", "credit", "nbfc"},
	"Digital Lending":   {"digital lending", "dlg", "first loss"},
	"Cybersecurity":     {"cyber", "security", "vulnerability", "phishing"},
	"Data Privacy":      {"data", "privacy", "personal information", "dpdp"},
	"Reporting":         {"report", "submission", "return", "disclosure"},
	"Disclosure":        {"disclosure", "transparency"},
	"Risk Management":   {"risk management", "risk framework"},
	"Capital Adequacy":  {"capital", "basel", "car", "crar"},
	"Outsourcing":       {"outsourc", "vendor", "third party"},
	"Customer Protection": {"consumer", "customer protection", "grievance"},
	"Market Conduct":    {"market conduct", "trading", "manipulation"},
	"Broking":           {"broker", "stock broker", "running account"},
	"Mutual Funds":      {"mutual fund", "mf ", "amc", "asset management"},
	"FPI":               {"foreign portfolio", "fpi"},
}

var highRiskSignals = []string{
	"mandatory", "immediate effect", "within 30 days", "penalty", "fine", "default",
	"suspend", "license", "cease", "prohibited", "non-compliance",
}

func (h *HeuristicAnalyzer) Analyze(ctx context.Context, source, title, url, excerpt string) (*Analysis, error) {
	blob := strings.ToLower(title + " " + excerpt)

	var areas []string
	for area, kws := range areaKeywords {
		for _, k := range kws {
			if strings.Contains(blob, k) {
				areas = append(areas, area)
				break
			}
		}
	}
	if len(areas) == 0 {
		areas = []string{"Compliance"}
	}
	if len(areas) > 5 {
		areas = areas[:5]
	}

	impact := 3 + len(areas)
	if impact > 10 {
		impact = 10
	}

	urgency := 5
	if strings.Contains(blob, "30 day") || strings.Contains(blob, "immediate") {
		urgency = 9
	} else if strings.Contains(blob, "90 day") || strings.Contains(blob, "quarter") {
		urgency = 7
	}

	penalty := 4
	for _, s := range highRiskSignals {
		if strings.Contains(blob, s) {
			penalty += 1
		}
	}
	if penalty > 10 {
		penalty = 10
	}

	score := impact * urgency * penalty * 100 / 1000
	if score > 100 {
		score = 100
	}
	var level RiskLevel
	switch {
	case score >= 70:
		level = RiskHigh
	case score >= 40:
		level = RiskMedium
	default:
		level = RiskLow
	}

	summary := excerpt
	if len(summary) > 240 {
		summary = summary[:240] + "…"
	}
	if summary == "" {
		summary = "Regulatory update from " + source + ": " + title
	}

	tasks := []Task{
		{
			Title:        "Review regulation and map to current policies",
			Description:  "Assign a compliance officer to read the full circular and identify gaps against existing internal policies.",
			Owner:        "Compliance Team",
			DeadlineDays: 7,
		},
		{
			Title:        "Update SOPs and training material",
			Description:  "Revise standard operating procedures for the affected areas: " + strings.Join(areas, ", ") + ".",
			Owner:        "Operations Team",
			DeadlineDays: 21,
		},
		{
			Title:        "Brief leadership on impact",
			Description:  "Prepare a one-page impact note covering business impact, required systems changes, and risk posture.",
			Owner:        "Compliance Team",
			DeadlineDays: 10,
		},
	}
	if level == RiskHigh {
		tasks = append(tasks, Task{
			Title:        "Engineering & Product gap analysis",
			Description:  "Identify system changes required and size the engineering effort. Produce a dated rollout plan.",
			Owner:        "Engineering Team",
			DeadlineDays: 14,
		})
	}

	return &Analysis{
		Summary:       summary,
		AffectedAreas: areas,
		RiskLevel:     level,
		RiskScore:     score,
		ImpactFactor:  impact,
		UrgencyFactor: urgency,
		PenaltyFactor: penalty,
		Rationale:     "Heuristic scoring based on keyword signals across title and excerpt.",
		Tasks:         tasks,
	}, nil
}
