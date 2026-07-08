package regionhealth

import (
	"testing"
	"time"

	"github.com/emanwrxsti/icminers-stratum-v1/internal/metrics"
)

func TestSetAndCheckRegionHealth(t *testing.T) {
	c := metrics.New()
	m := New(Config{StaleTimeout: time.Minute}, c)

	m.SetRegionHealthy("us", true)

	if !m.IsRegionHealthy("us") {
		t.Fatal("expected us region to be healthy")
	}

	s := c.Snapshot()
	if !s.RegionHealth["us"] {
		t.Fatal("expected metrics collector to show us region healthy")
	}

	m.SetRegionHealthy("us", false)

	if m.IsRegionHealthy("us") {
		t.Fatal("expected us region to be unhealthy")
	}
}

func TestUnknownRegionIsUnhealthy(t *testing.T) {
	m := New(Config{StaleTimeout: time.Minute}, nil)

	if m.IsRegionHealthy("missing") {
		t.Fatal("missing region should be unhealthy")
	}
}

func TestRegionBecomesStale(t *testing.T) {
	c := metrics.New()
	m := New(Config{StaleTimeout: time.Second}, c)

	now := time.Date(2026, 7, 7, 12, 0, 0, 0, time.UTC)
	m.now = func() time.Time { return now }

	m.SetRegionHealthy("eu", true)

	m.now = func() time.Time { return now.Add(2 * time.Second) }

	if m.IsRegionHealthy("eu") {
		t.Fatal("stale region should be unhealthy")
	}

	s := m.Snapshot()
	if len(s.Regions) != 1 {
		t.Fatalf("expected 1 region, got %d", len(s.Regions))
	}
	if !s.Regions[0].Stale {
		t.Fatal("expected stale flag to be true")
	}
	if s.Regions[0].Healthy {
		t.Fatal("stale region snapshot should report unhealthy")
	}

	ms := c.Snapshot()
	if ms.RegionHealth["eu"] {
		t.Fatal("metrics collector should show stale region unhealthy")
	}
}

func TestMarkSeenRefreshesTimestamp(t *testing.T) {
	m := New(Config{StaleTimeout: time.Second}, nil)

	now := time.Date(2026, 7, 7, 12, 0, 0, 0, time.UTC)
	m.now = func() time.Time { return now }

	m.SetRegionHealthy("asia", true)

	m.now = func() time.Time { return now.Add(500 * time.Millisecond) }
	m.MarkSeen("asia")

	m.now = func() time.Time { return now.Add(1200 * time.Millisecond) }

	if !m.IsRegionHealthy("asia") {
		t.Fatal("region should still be healthy after MarkSeen refresh")
	}
}

func TestListIsSortedAndCopied(t *testing.T) {
	m := New(Config{StaleTimeout: time.Minute}, nil)

	m.SetRegionHealthy("z-region", true)
	m.SetRegionHealthy("a-region", false)

	regions := m.List()

	if len(regions) != 2 {
		t.Fatalf("expected 2 regions, got %d", len(regions))
	}
	if regions[0].Name != "a-region" {
		t.Fatalf("expected sorted regions, got first region %s", regions[0].Name)
	}

	regions[0].Healthy = true

	if m.IsRegionHealthy("a-region") {
		t.Fatal("mutating returned list should not mutate manager")
	}
}

func TestSnapshot(t *testing.T) {
	m := New(Config{StaleTimeout: time.Minute}, nil)

	m.SetRegionHealthy("us", true)
	m.SetRegionHealthy("eu", false)

	s := m.Snapshot()

	if len(s.Regions) != 2 {
		t.Fatalf("expected 2 regions, got %d", len(s.Regions))
	}
	if s.LastUpdate.IsZero() {
		t.Fatal("expected last update to be set")
	}
}

func TestCleanupStale(t *testing.T) {
	c := metrics.New()
	m := New(Config{StaleTimeout: time.Second}, c)

	now := time.Date(2026, 7, 7, 12, 0, 0, 0, time.UTC)
	m.now = func() time.Time { return now }

	m.SetRegionHealthy("old", true)
	m.SetRegionHealthy("fresh", true)

	m.now = func() time.Time { return now.Add(2 * time.Second) }
	removed := m.CleanupStale()

	if removed != 2 {
		t.Fatalf("expected 2 stale regions removed, got %d", removed)
	}
	if len(m.List()) != 0 {
		t.Fatal("expected all stale regions removed")
	}

	s := c.Snapshot()
	if s.RegionHealth["old"] {
		t.Fatal("expected old region metrics to be unhealthy")
	}
}

func TestConcurrentAccess(t *testing.T) {
	m := New(Config{StaleTimeout: time.Minute}, metrics.New())

	done := make(chan struct{})

	for i := 0; i < 20; i++ {
		go func() {
			for j := 0; j < 100; j++ {
				m.SetRegionHealthy("us", true)
				m.MarkSeen("us")
				_ = m.IsRegionHealthy("us")
				_ = m.List()
				_ = m.Snapshot()
			}
			done <- struct{}{}
		}()
	}

	for i := 0; i < 20; i++ {
		<-done
	}

	if !m.IsRegionHealthy("us") {
		t.Fatal("expected us region to remain healthy")
	}
}
