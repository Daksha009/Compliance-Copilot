// Package services holds the business-logic orchestrators.
//
// IngestService composes scraper + AI + repos + notifier:
//
//	mock/HTTP scrape -> lookup by stable URL key -> compare content hash ->
//	if new: full AI analysis + persist + email
//	if changed: AI change analysis + persist + email
//	if unchanged: skip
package services

import (
	"context"
	"log/slog"
	"time"

	"github.com/compliance-copilot/backend/internal/ai"
	"github.com/compliance-copilot/backend/internal/db"
	"github.com/compliance-copilot/backend/internal/models"
	"github.com/compliance-copilot/backend/internal/notifications"
	"github.com/compliance-copilot/backend/internal/regkeys"
	"github.com/compliance-copilot/backend/internal/scraper"
)

type IngestService struct {
	Scraper       scraper.Scraper
	Analyzer      ai.Analyzer
	Regs          *db.RegulationRepo
	Impacts       *db.ImpactRepo
	Risks         *db.RiskRepo
	Tasks         *db.TaskRepo
	Notifications *db.NotificationRepo
	Notifier      notifications.Notifier
	Recipients    []string
	Log           *slog.Logger
}

type IngestResult struct {
	Fetched   int `json:"fetched"`
	New       int `json:"new"`
	Updated   int `json:"updated"`
	Unchanged int `json:"unchanged"`
	Failed    int `json:"failed"`
	EmailSent int `json:"email_sent"`
}

func (s *IngestService) Run(ctx context.Context) (*IngestResult, error) {
	res := &IngestResult{}
	items, err := s.Scraper.FetchAll(ctx)
	if err != nil {
		return res, err
	}
	res.Fetched = len(items)
	s.Log.Info("scrape_complete", "count", len(items))

	for _, it := range items {
		if err := s.processOne(ctx, it, res); err != nil {
			res.Failed++
			s.Log.Error("process_item_failed", "title", it.Title, "err", err)
		}
	}
	s.Log.Info("ingest_complete",
		"fetched", res.Fetched, "new", res.New, "updated", res.Updated, "unchanged", res.Unchanged,
		"email_sent", res.EmailSent, "failed", res.Failed)
	return res, nil
}

func (s *IngestService) processOne(ctx context.Context, it scraper.Item, res *IngestResult) error {
	it.SourceHash = regkeys.SourceHash(it.Source, it.URL, it.Title)
	it.StableKey = regkeys.StableKey(it.Source, it.URL)
	it.ContentHash = regkeys.ContentHash(it.Title, it.Excerpt)
	existing, err := s.Regs.GetByStableKey(ctx, it.StableKey)
	if err != nil {
		return err
	}
	if existing != nil && existing.ContentHash == it.ContentHash {
		res.Unchanged++
		return nil
	}

	reg := &models.Regulation{
		Source:        it.Source,
		Title:         it.Title,
		URL:           it.URL,
		SourceHash:    it.SourceHash,
		StableKey:     it.StableKey,
		ContentHash:   it.ContentHash,
		PublishedDate: it.PublishedDate,
		RawExcerpt:    it.Excerpt,
	}

	if existing == nil {
		return s.ingestNew(ctx, reg, it, res)
	}
	return s.ingestUpdate(ctx, existing, reg, it, res)
}

func (s *IngestService) ingestNew(ctx context.Context, reg *models.Regulation, it scraper.Item, res *IngestResult) error {
	regID, err := s.Regs.Insert(ctx, reg)
	if err != nil {
		return err
	}
	reg.ID = regID
	res.New++

	an, err := s.Analyzer.Analyze(ctx, it.Source, it.Title, it.URL, it.Excerpt)
	if err != nil {
		s.Log.Error("ai_analyze_failed", "reg_id", regID, "err", err)
		return err
	}
	if err := s.Regs.MarkProcessed(ctx, regID, an.Summary); err != nil {
		return err
	}
	reg.Summary = an.Summary
	reg.AIProcessed = true

	if err := s.Impacts.InsertMany(ctx, regID, an.AffectedAreas); err != nil {
		return err
	}
	if err := s.Risks.Upsert(ctx, regID,
		models.RiskLevel(an.RiskLevel), an.RiskScore,
		an.ImpactFactor, an.UrgencyFactor, an.PenaltyFactor,
		an.Rationale); err != nil {
		return err
	}

	taskModels := s.buildTasks(regID, an.Tasks)
	if err := s.Tasks.InsertMany(ctx, regID, taskInputsFromAI(an.Tasks)); err != nil {
		return err
	}

	risk := &models.Risk{
		RegulationID: regID, Level: models.RiskLevel(an.RiskLevel), Score: an.RiskScore,
		ImpactFactor: an.ImpactFactor, UrgencyFactor: an.UrgencyFactor,
		PenaltyFactor: an.PenaltyFactor, Rationale: an.Rationale,
	}
	summary := "This circular was ingested for the first time. " + an.Summary
	s.sendRegulatoryEmail(ctx, reg, true, summary, ai.TeamImpactsFromAnalysis(an), overallDaysFromTasks(an.Tasks), risk, taskModels, an.AffectedAreas, res)

	s.Log.Info("reg_inserted", "reg_id", regID, "source", it.Source, "risk", an.RiskLevel)
	return nil
}

func (s *IngestService) ingestUpdate(ctx context.Context, prev, reg *models.Regulation, it scraper.Item, res *IngestResult) error {
	res.Updated++

	if err := s.Tasks.DeleteNonCompletedForRegulation(ctx, prev.ID); err != nil {
		return err
	}
	if err := s.Impacts.DeleteByRegulation(ctx, prev.ID); err != nil {
		return err
	}

	ca, err := s.Analyzer.AnalyzeChange(ctx, it.Source, it.Title, it.URL,
		prev.Title, prev.RawExcerpt, it.Title, it.Excerpt)
	if err != nil {
		s.Log.Error("ai_change_failed", "reg_id", prev.ID, "err", err)
		return err
	}

	reg.ID = prev.ID
	if err := s.Regs.UpdateIngest(ctx, prev.ID, reg); err != nil {
		return err
	}
	if err := s.Regs.MarkProcessed(ctx, prev.ID, ca.Summary); err != nil {
		return err
	}
	reg.Summary = ca.Summary
	reg.AIProcessed = true

	if err := s.Impacts.InsertMany(ctx, prev.ID, ca.AffectedAreas); err != nil {
		return err
	}
	if err := s.Risks.Upsert(ctx, prev.ID,
		models.RiskLevel(ca.RiskLevel), ca.RiskScore,
		ca.ImpactFactor, ca.UrgencyFactor, ca.PenaltyFactor,
		ca.Rationale); err != nil {
		return err
	}

	taskModels := s.buildTasks(prev.ID, ca.Tasks)
	if err := s.Tasks.InsertMany(ctx, prev.ID, taskInputsFromAI(ca.Tasks)); err != nil {
		return err
	}

	risk := &models.Risk{
		RegulationID: prev.ID, Level: models.RiskLevel(ca.RiskLevel), Score: ca.RiskScore,
		ImpactFactor: ca.ImpactFactor, UrgencyFactor: ca.UrgencyFactor,
		PenaltyFactor: ca.PenaltyFactor, Rationale: ca.Rationale,
	}
	s.sendRegulatoryEmail(ctx, reg, false, ca.ChangeSummary, ca.TeamImpacts, ca.OverallDeadlineDays, risk, taskModels, ca.AffectedAreas, res)

	s.Log.Info("reg_updated", "reg_id", prev.ID, "source", it.Source, "risk", ca.RiskLevel)
	return nil
}

func taskInputsFromAI(tasks []ai.Task) []db.TaskInput {
	now := time.Now()
	out := make([]db.TaskInput, 0, len(tasks))
	for _, t := range tasks {
		d := now.AddDate(0, 0, t.DeadlineDays)
		out = append(out, db.TaskInput{
			Title: t.Title, Description: t.Description, Owner: t.Owner, Deadline: &d,
		})
	}
	return out
}

func (s *IngestService) buildTasks(regID int64, tasks []ai.Task) []models.Task {
	now := time.Now()
	var out []models.Task
	for _, t := range tasks {
		d := now.AddDate(0, 0, t.DeadlineDays)
		out = append(out, models.Task{
			RegulationID: regID,
			Title:        t.Title, Description: t.Description, Owner: t.Owner,
			Deadline: &d, Status: models.StatusPending,
		})
	}
	return out
}

func overallDaysFromTasks(tasks []ai.Task) int {
	max := 0
	for _, t := range tasks {
		if t.DeadlineDays > max {
			max = t.DeadlineDays
		}
	}
	if max == 0 {
		return 30
	}
	return max
}

func (s *IngestService) sendRegulatoryEmail(
	ctx context.Context,
	reg *models.Regulation,
	isNew bool,
	changeSummary string,
	teams []ai.TeamImpact,
	overallDays int,
	risk *models.Risk,
	tasks []models.Task,
	areas []string,
	res *IngestResult,
) {
	if s.Notifier == nil || len(s.Recipients) == 0 {
		return
	}
	if overallDays <= 0 {
		overallDays = 30
	}
	t := time.Now().AddDate(0, 0, overallDays)
	overall := &t
	payload := notifications.RegulationAlertPayload{
		IsNew:           isNew,
		Regulation:      reg,
		ChangeSummary:   changeSummary,
		TeamImpacts:     teams,
		OverallDeadline: overall,
		Risk:            risk,
		Tasks:           tasks,
		AffectedAreas:   areas,
	}
	status := "SENT"
	errMsg := ""
	if err := s.Notifier.NotifyRegulationAlert(ctx, payload); err != nil {
		status = "FAILED"
		errMsg = err.Error()
		s.Log.Error("email_failed", "reg_id", reg.ID, "err", err)
	} else {
		res.EmailSent++
	}
	subject := "[Compliance Copilot] alert"
	if isNew {
		subject = "[Compliance Copilot] NEW · " + reg.Source
	} else {
		subject = "[Compliance Copilot] UPDATED · " + reg.Source
	}
	_ = s.Notifications.Record(ctx, reg.ID, s.Recipients, subject, status, errMsg)
}
