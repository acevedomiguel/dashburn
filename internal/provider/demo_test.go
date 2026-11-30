package provider

import (
	"context"
	"testing"
	"time"

	"github.com/acevedomiguel/burnblocks/kimi"
)

func fixedNow() time.Time {
	return time.Date(2026, 11, 25, 15, 42, 0, 0, time.UTC)
}

// The demo fixtures back `dashburn demo`, the README screenshot and the project
// site preview, so their values must not drift silently.
func TestDemoKimiIsTheDocumentedFixture(t *testing.T) {
	now := fixedNow()
	result := DemoKimi(now)

	if result.Snapshot.GeneratedAt != now {
		t.Errorf("GeneratedAt = %s, want %s", result.Snapshot.GeneratedAt, now)
	}
	reading, ok := result.Snapshot.Quotas[kimi.QuotaLimit5h]
	if !ok {
		t.Fatalf("the 5-hour quota is missing: %v", result.Snapshot.Quotas)
	}
	if reading.UsedRatio == nil || *reading.UsedRatio != 0.25 {
		t.Errorf("used ratio = %v, want 0.25", reading.UsedRatio)
	}
	if reading.ResetAt == nil || !reading.ResetAt.Equal(now.Add(3*time.Hour)) {
		t.Errorf("reset = %v, want now + 3h", reading.ResetAt)
	}
	if len(result.Snapshot.Quotas) != 1 {
		t.Errorf("demo reports %d quotas, want only the 5-hour one", len(result.Snapshot.Quotas))
	}
}

func TestDemoOpenRouterIsTheDocumentedFixture(t *testing.T) {
	now := fixedNow()
	snapshot := DemoOpenRouter(now)

	if snapshot.Account.Remaining != 42.10 {
		t.Errorf("remaining = %v, want 42.10", snapshot.Account.Remaining)
	}
	if len(snapshot.Daily) != 30 {
		t.Fatalf("daily rows = %d, want 30", len(snapshot.Daily))
	}
	total := 0.0
	for _, day := range snapshot.Daily {
		total += day.CreditSpend
	}
	if got := total; got < 11.99 || got > 12.01 {
		t.Errorf("thirty-day spend = %v, want 12.00", got)
	}
	if snapshot.Runway.DaysRemaining == nil || *snapshot.Runway.DaysRemaining != 100 {
		t.Errorf("runway = %v, want 100 days", snapshot.Runway.DaysRemaining)
	}
}

func TestDemoFixturesAreDeterministic(t *testing.T) {
	now := fixedNow()

	first, second := DemoKimi(now), DemoKimi(now)
	a := first.Snapshot.Quotas[kimi.QuotaLimit5h]
	b := second.Snapshot.Quotas[kimi.QuotaLimit5h]
	if a.UsedRatio == nil || b.UsedRatio == nil || *a.UsedRatio != *b.UsedRatio {
		t.Error("DemoKimi is not deterministic for a fixed instant")
	}
	if a.ResetAt == nil || b.ResetAt == nil || !a.ResetAt.Equal(*b.ResetAt) {
		t.Error("DemoKimi reset is not deterministic for a fixed instant")
	}

	if DemoOpenRouter(now).Account.Remaining != DemoOpenRouter(now).Account.Remaining {
		t.Error("DemoOpenRouter is not deterministic for a fixed instant")
	}
}

// The demo must render on a machine where neither provider is set up, so the
// sources must answer without a credential, a configuration file, or a network
// call, and must never ask to be polled again.
func TestDemoSourcesReadOnceAndNeverPoll(t *testing.T) {
	now := fixedNow()
	kimiSource, orSource := DemoSources()

	kimiResult, err := kimiSource.Fetch(context.Background(), now)
	if err != nil {
		t.Fatalf("kimi fetch: %v", err)
	}
	if _, ok := kimiResult.Snapshot.Quotas[kimi.QuotaLimit5h]; !ok {
		t.Error("the kimi source did not serve the synthetic fixture")
	}

	orSnapshot, err := orSource.Fetch(context.Background(), now)
	if err != nil {
		t.Fatalf("openrouter fetch: %v", err)
	}
	if orSnapshot.Account.Remaining != 42.10 {
		t.Errorf("openrouter remaining = %v, want the synthetic 42.10", orSnapshot.Account.Remaining)
	}

	for name, next := range map[string]time.Time{
		"kimi":       kimiSource.NextRefreshAllowed(),
		"openrouter": orSource.NextRefreshAllowed(),
	} {
		if !next.After(now.AddDate(1, 0, 0)) {
			t.Errorf("%s next refresh = %s, want at least a year out", name, next)
		}
	}
}
