package models

import "time"

type RiskLevel string

const (
	RiskLow    RiskLevel = "LOW"
	RiskMedium RiskLevel = "MEDIUM"
	RiskHigh   RiskLevel = "HIGH"
)

type TaskStatus string

const (
	StatusPending    TaskStatus = "PENDING"
	StatusInProgress TaskStatus = "IN_PROGRESS"
	StatusCompleted  TaskStatus = "COMPLETED"
)

// Regulation is one circular / update fetched from RBI or SEBI.
type Regulation struct {
	ID            int64      `json:"id"`
	Source        string     `json:"source"`
	Title         string     `json:"title"`
	URL           string     `json:"url"`
	SourceHash    string     `json:"source_hash"`
	StableKey     string     `json:"stable_key,omitempty"`
	ContentHash   string     `json:"content_hash,omitempty"`
	PublishedDate *time.Time `json:"published_date,omitempty"`
	Summary       string     `json:"summary"`
	RawExcerpt    string     `json:"raw_excerpt,omitempty"`
	AIProcessed   bool       `json:"ai_processed"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}

type Risk struct {
	ID            int64     `json:"id"`
	RegulationID  int64     `json:"regulation_id"`
	Level         RiskLevel `json:"risk_level"`
	Score         int       `json:"risk_score"`
	ImpactFactor  int       `json:"impact_factor"`
	UrgencyFactor int       `json:"urgency_factor"`
	PenaltyFactor int       `json:"penalty_factor"`
	Rationale     string    `json:"rationale,omitempty"`
	CreatedAt     time.Time `json:"created_at"`
}

type Task struct {
	ID           int64      `json:"id"`
	RegulationID int64      `json:"regulation_id"`
	Title        string     `json:"title"`
	Description  string     `json:"description"`
	Owner        string     `json:"owner"`
	Deadline     *time.Time `json:"deadline,omitempty"`
	Status       TaskStatus `json:"status"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

// RegulationDetail is the composite DTO returned by the detail endpoint.
// We flatten related rows into a single payload so the frontend needs one call.
type RegulationDetail struct {
	Regulation
	AffectedAreas []string `json:"affected_areas"`
	Risk          *Risk    `json:"risk,omitempty"`
	Tasks         []Task   `json:"tasks"`
}
