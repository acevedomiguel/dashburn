package provider

import (
	"context"
	"time"

	"github.com/acevedomiguel/burnblocks/kimi"
	"github.com/acevedomiguel/burnblocks/openrouter"
)

// The demo fixtures are invented, but they are dated from the moment they are
// read so the countdowns and the daily table stay coherent however long the
// dashboard is left open. The amounts never change; only the dates follow the
// clock.

// DemoKimi is a deterministic, synthetic Kimi reading. Every value is invented:
// no configuration, credential, cache, clock, or network access is involved.
//
// The 5-hour quota is the only one reported, which is what a ratio-only account
// returns; the monthly membership stays absent, and the runway needs more
// samples than a demo run has.
func DemoKimi(now time.Time) KimiResult {
	used := 0.25
	reset := now.Add(3 * time.Hour)
	return KimiResult{
		Snapshot: kimi.Snapshot{
			GeneratedAt: now,
			Quotas: map[kimi.QuotaKey]kimi.QuotaReading{
				kimi.QuotaLimit5h: {UsedRatio: &used, ResetAt: &reset},
			},
			Runways: map[kimi.QuotaKey]kimi.RunwayEstimate{},
		},
	}
}

// DemoOpenRouter is a deterministic, synthetic OpenRouter reading: a credit
// balance, thirty days of spend, and a finite runway. Every value is invented.
func DemoOpenRouter(now time.Time) openrouter.Snapshot {
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	daily := make([]openrouter.DailyUsage, 0, 30)
	for i := 0; i < 30; i++ {
		daily = append(daily, openrouter.DailyUsage{
			Day:         today.AddDate(0, 0, i-29),
			CreditSpend: 0.4,
		})
	}
	days := 100.0
	return openrouter.Snapshot{
		GeneratedAt: now,
		Account:     openrouter.AccountCredits{Remaining: 42.10},
		Daily:       daily,
		TotalTokens: 1000,
		Runway:      openrouter.RunwayEstimate{Basis: openrouter.BasisFinite, DaysRemaining: &days},
	}
}

// demoHorizon pushes the next allowed read far enough out that the demo reads
// once on start and then never polls.
func demoHorizon(now time.Time) time.Time { return now.AddDate(100, 0, 0) }

// demoKimiSource serves the synthetic Kimi fixture and never schedules another
// read.
type demoKimiSource struct{}

func (demoKimiSource) Fetch(_ context.Context, now time.Time) (KimiResult, error) {
	return DemoKimi(now), nil
}

func (demoKimiSource) NextRefreshAllowed() time.Time { return demoHorizon(time.Now()) }

// demoOpenRouterSource serves the synthetic OpenRouter fixture and never
// schedules another read.
type demoOpenRouterSource struct{}

func (demoOpenRouterSource) Fetch(_ context.Context, now time.Time) (openrouter.Snapshot, error) {
	return DemoOpenRouter(now), nil
}

func (demoOpenRouterSource) NextRefreshAllowed() time.Time { return demoHorizon(time.Now()) }

// DemoSources returns the read-only sources `dashburn demo` renders. They
// consult no credential, configuration, cache, or network, so the command works
// on a machine where neither provider is set up.
func DemoSources() (KimiSource, OpenRouterSource) {
	return demoKimiSource{}, demoOpenRouterSource{}
}
