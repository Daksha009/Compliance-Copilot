package api

import (
	"context"
	"net/http"

	"github.com/compliance-copilot/backend/internal/db"
	"github.com/gin-gonic/gin"
)

// GapArea represents a single compliance domain with its coverage status.
type GapArea struct {
	Area             string   `json:"area"`
	Status           string   `json:"status"` // "Compliant", "Partial", "Non-Compliant"
	RegulationCount  int      `json:"regulation_count"`
	HighRiskCount    int      `json:"high_risk_count"`
	OpenTasks        int      `json:"open_tasks"`
	CompletedTasks   int      `json:"completed_tasks"`
	RegulationTitles []string `json:"regulation_titles"`
}

// GapAnalysisResponse is the top-level response for the gap-analysis endpoint.
type GapAnalysisResponse struct {
	TotalAreas       int       `json:"total_areas"`
	CompliantAreas   int       `json:"compliant_areas"`
	PartialAreas     int       `json:"partial_areas"`
	NonCompliantAreas int      `json:"non_compliant_areas"`
	CoveragePercent  float64   `json:"coverage_percent"`
	CriticalGaps     int       `json:"critical_gaps"`
	Areas            []GapArea `json:"areas"`
}

// gapAnalysisHandler computes compliance coverage by aggregating data from
// regulations, impacts, risks, and tasks. No new database tables are needed —
// all metrics are derived from existing data, demonstrating data-driven
// analytical capability.
func gapAnalysisHandler(d *Deps) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx := c.Request.Context()
		areas, err := computeGapAreas(ctx, d.Regs, d.Tasks)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		compliant, partial, nonCompliant, critical := 0, 0, 0, 0
		for _, a := range areas {
			switch a.Status {
			case "Compliant":
				compliant++
			case "Partial":
				partial++
			case "Non-Compliant":
				nonCompliant++
			}
			if a.HighRiskCount > 0 && a.OpenTasks > 0 {
				critical++
			}
		}

		total := len(areas)
		coverage := 0.0
		if total > 0 {
			coverage = float64(compliant)*100.0/float64(total) +
				float64(partial)*50.0/float64(total)
		}

		c.JSON(http.StatusOK, GapAnalysisResponse{
			TotalAreas:        total,
			CompliantAreas:    compliant,
			PartialAreas:      partial,
			NonCompliantAreas: nonCompliant,
			CoveragePercent:   coverage,
			CriticalGaps:      critical,
			Areas:             areas,
		})
	}
}

// computeGapAreas derives compliance coverage from existing DB data.
// For each unique affected_area in the impacts table, it aggregates:
//   - how many regulations touch this area
//   - how many of those have HIGH risk
//   - how many tasks are open vs. completed
//
// Status logic:
//   - "Compliant": all tasks completed (or no open tasks with no high risk)
//   - "Partial": some tasks completed, some open
//   - "Non-Compliant": high risk + open tasks + nothing completed
func computeGapAreas(ctx context.Context, regs *db.RegulationRepo, tasks *db.TaskRepo) ([]GapArea, error) {
	// Fetch all regulations with their detail to get impacts and tasks.
	allRegs, err := regs.List(ctx, 200, 0, "")
	if err != nil {
		return nil, err
	}

	// Build a map: area -> aggregated metrics
	type areaStats struct {
		regCount       int
		highRisk       int
		openTasks      int
		completedTasks int
		titles         []string
	}
	areaMap := map[string]*areaStats{}

	for _, r := range allRegs {
		areas := r.AffectedAreas
		if len(areas) == 0 {
			continue
		}

		isHighRisk := r.RiskLevel == "HIGH"

		for _, area := range areas {
			stats, ok := areaMap[area]
			if !ok {
				stats = &areaStats{}
				areaMap[area] = stats
			}
			stats.regCount++
			if isHighRisk {
				stats.highRisk++
			}
			// Limit stored titles to avoid payload bloat
			if len(stats.titles) < 5 {
				stats.titles = append(stats.titles, r.Title)
			}
		}
	}

	// Fetch all tasks to compute open/completed per regulation, then map back to areas
	allTasks, err := tasks.List(ctx, "")
	if err != nil {
		return nil, err
	}

	// Build reg -> tasks map
	type taskAgg struct {
		open      int
		completed int
	}
	regTaskMap := map[int64]*taskAgg{}
	for _, t := range allTasks {
		agg, ok := regTaskMap[t.RegulationID]
		if !ok {
			agg = &taskAgg{}
			regTaskMap[t.RegulationID] = agg
		}
		if t.Status == "COMPLETED" {
			agg.completed++
		} else {
			agg.open++
		}
	}

	// Map task counts back to areas via regulations
	for _, r := range allRegs {
		agg := regTaskMap[int64(r.ID)]
		if agg == nil {
			continue
		}
		for _, area := range r.AffectedAreas {
			stats := areaMap[area]
			if stats == nil {
				continue
			}
			stats.openTasks += agg.open
			stats.completedTasks += agg.completed
		}
	}

	// Convert to response
	result := make([]GapArea, 0, len(areaMap))
	for area, stats := range areaMap {
		status := "Non-Compliant"
		totalTasks := stats.openTasks + stats.completedTasks
		if totalTasks == 0 && stats.highRisk == 0 {
			status = "Compliant"
		} else if stats.openTasks == 0 && stats.completedTasks > 0 {
			status = "Compliant"
		} else if stats.completedTasks > 0 && stats.openTasks > 0 {
			status = "Partial"
		}

		result = append(result, GapArea{
			Area:             area,
			Status:           status,
			RegulationCount:  stats.regCount,
			HighRiskCount:    stats.highRisk,
			OpenTasks:        stats.openTasks,
			CompletedTasks:   stats.completedTasks,
			RegulationTitles: stats.titles,
		})
	}

	return result, nil
}
