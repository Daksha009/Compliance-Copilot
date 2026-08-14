package ai

import (
	"context"
	"log/slog"
)

// FallbackAnalyzer tries Gemini first; on any error it logs and uses the heuristic
// so ingestion (and SMTP alerts) still complete when the model ID is wrong, quota
// is exceeded, or the API is temporarily unavailable.
type FallbackAnalyzer struct {
	Gemini    *GeminiClient
	Heuristic *HeuristicAnalyzer
	Log       *slog.Logger
}

// NewFallback builds a composite analyzer. Pass nil Gemini to use heuristic only.
func NewFallback(gemini *GeminiClient, log *slog.Logger) *FallbackAnalyzer {
	return &FallbackAnalyzer{
		Gemini:    gemini,
		Heuristic: NewHeuristic(),
		Log:       log,
	}
}

func (f *FallbackAnalyzer) Analyze(ctx context.Context, source, title, url, excerpt string) (*Analysis, error) {
	if f.Gemini != nil {
		a, err := f.Gemini.Analyze(ctx, source, title, url, excerpt)
		if err == nil {
			return a, nil
		}
		if f.Log != nil {
			f.Log.Warn("gemini_analyze_failed_using_heuristic", "err", err)
		}
	}
	return f.Heuristic.Analyze(ctx, source, title, url, excerpt)
}

func (f *FallbackAnalyzer) AnalyzeChange(ctx context.Context, source, title, url, oldTitle, oldExcerpt, newTitle, newExcerpt string) (*ChangeAnalysis, error) {
	if f.Gemini != nil {
		a, err := f.Gemini.AnalyzeChange(ctx, source, title, url, oldTitle, oldExcerpt, newTitle, newExcerpt)
		if err == nil {
			return a, nil
		}
		if f.Log != nil {
			f.Log.Warn("gemini_analyze_change_failed_using_heuristic", "err", err)
		}
	}
	return f.Heuristic.AnalyzeChange(ctx, source, title, url, oldTitle, oldExcerpt, newTitle, newExcerpt)
}
