package ai

import "fmt"

// buildPrompt is our single source of truth for what we ask the model.
// It has 3 jobs:
//  1. Give the model enough context (source + title + excerpt + URL)
//  2. Constrain the output shape (reinforced by responseSchema below)
//  3. Define the risk formula so scores are reproducible
func buildPrompt(source, title, url, excerpt string) string {
	return fmt.Sprintf(`You are a senior financial-services compliance analyst reviewing regulatory updates from %s (Indian regulator).

REGULATION
----------
Title  : %s
Source : %s
URL    : %s
Excerpt: %s

TASK
----
Analyze the regulation and produce a single JSON object matching the response schema.

Rules:
1. "summary" must be 2-3 sentences, business-plain language, no legalese.
2. "affected_areas" must contain 1-5 items drawn from this canonical list where applicable:
   ["KYC","AML","Payments","Lending","Digital Lending","Cybersecurity","Data Privacy",
    "Reporting","Disclosure","Risk Management","Capital Adequacy","Outsourcing",
    "Customer Protection","Corporate Governance","Market Conduct","Broking","Mutual Funds",
    "FPI","Tax","HR/Training"].
   Only use a term outside this list if none fits.
3. Risk factors (each 1-10, higher = worse):
     impact_factor  — breadth of business areas touched
     urgency_factor — how soon action is required (≤30d = 9-10, ≤90d = 6-8, >90d = 1-5)
     penalty_factor — severity of non-compliance consequences (monetary + reputational)
4. risk_score = round( (impact_factor * urgency_factor * penalty_factor) * 100 / 1000 ).
   Clamp between 0-100.
5. risk_level: HIGH if risk_score >= 70, MEDIUM if 40-69, LOW if <40.
6. "tasks": 2-5 actionable items. Each task:
     - title        : imperative, short (<= 90 chars)
     - description  : concrete what/how (<= 400 chars)
     - owner        : one of ["Compliance Team","Legal Team","Engineering Team",
                               "Product Team","Risk Team","Operations Team",
                               "Finance Team","Customer Support"]
     - deadline_days: integer > 0, realistic calendar days from today.
7. Output ONLY the JSON object. No markdown, no commentary, no code fences.
8. "rationale" must be 1-2 sentences explaining the risk score.

Return valid JSON.`, source, title, source, url, truncateForPrompt(excerpt, 4000))
}

func truncateForPrompt(s string, n int) string {
	if s == "" {
		return "(no excerpt available — reason from the title)"
	}
	if len(s) <= n {
		return s
	}
	return s[:n]
}
