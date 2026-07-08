package metrics

import (
	"sync"
	"testing"
)

func TestCounters(t *testing.T) {
	c := New()

	c.IncAcceptedShares()
	c.AddAcceptedShares(2)

	c.IncRejectedShares()
	c.AddRejectedShares(3)

	c.IncBans()
	c.AddBans(4)

	c.IncVardiffChanges()
	c.AddVardiffChanges(5)

	s := c.Snapshot()

	if s.AcceptedShares != 3 {
		t.Fatalf("accepted shares = %d, want 3", s.AcceptedShares)
	}
	if s.RejectedShares != 4 {
		t.Fatalf("rejected shares = %d, want 4", s.RejectedShares)
	}
	if s.Bans != 5 {
		t.Fatalf("bans = %d, want 5", s.Bans)
	}
	if s.VardiffChanges != 6 {
		t.Fatalf("vardiff changes = %d, want 6", s.VardiffChanges)
	}
}

func TestConnectedMinersGauge(t *testing.T) {
	c := New()

	c.MinerConnected()
	c.MinerConnected()
	c.MinerDisconnected()

	s := c.Snapshot()
	if s.ConnectedMiners != 1 {
		t.Fatalf("connected miners = %d, want 1", s.ConnectedMiners)
	}

	c.MinerDisconnected()
	c.MinerDisconnected()

	s = c.Snapshot()
	if s.ConnectedMiners != 0 {
		t.Fatalf("connected miners should not go negative, got %d", s.ConnectedMiners)
	}

	c.SetConnectedMiners(10)
	s = c.Snapshot()
	if s.ConnectedMiners != 10 {
		t.Fatalf("connected miners = %d, want 10", s.ConnectedMiners)
	}

	c.SetConnectedMiners(-5)
	s = c.Snapshot()
	if s.ConnectedMiners != 0 {
		t.Fatalf("negative connected miners should clamp to zero, got %d", s.ConnectedMiners)
	}
}

func TestRegionHealth(t *testing.T) {
	c := New()

	if c.RegionHealthy("us-east") {
		t.Fatal("missing region should be unhealthy")
	}

	c.SetRegionHealthy("us-east", true)
	c.SetRegionHealthy("eu-west", false)

	if !c.RegionHealthy("us-east") {
		t.Fatal("us-east should be healthy")
	}
	if c.RegionHealthy("eu-west") {
		t.Fatal("eu-west should be unhealthy")
	}

	s := c.Snapshot()
	if !s.RegionHealth["us-east"] {
		t.Fatal("snapshot us-east should be healthy")
	}
	if s.RegionHealth["eu-west"] {
		t.Fatal("snapshot eu-west should be unhealthy")
	}
}

func TestSnapshotIsCopy(t *testing.T) {
	c := New()
	c.SetRegionHealthy("us-east", true)

	s := c.Snapshot()
	s.RegionHealth["us-east"] = false

	if !c.RegionHealthy("us-east") {
		t.Fatal("mutating snapshot should not mutate collector")
	}
}

func TestExportMatchesSnapshot(t *testing.T) {
	c := New()
	c.IncAcceptedShares()
	c.SetRegionHealthy("asia", true)

	s := c.Snapshot()
	e := c.Export()

	if e.AcceptedShares != s.AcceptedShares {
		t.Fatalf("export accepted = %d, snapshot accepted = %d", e.AcceptedShares, s.AcceptedShares)
	}
	if e.RegionHealth["asia"] != s.RegionHealth["asia"] {
		t.Fatal("export region health should match snapshot")
	}
}

func TestConcurrentAccess(t *testing.T) {
	c := New()

	var wg sync.WaitGroup

	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()

			for j := 0; j < 100; j++ {
				c.IncAcceptedShares()
				c.IncRejectedShares()
				c.IncBans()
				c.IncVardiffChanges()
				c.MinerConnected()
				c.MinerDisconnected()
				c.SetRegionHealthy("us-east", true)
				_ = c.RegionHealthy("us-east")
				_ = c.Snapshot()
			}
		}()
	}

	wg.Wait()

	s := c.Snapshot()

	if s.AcceptedShares != 2000 {
		t.Fatalf("accepted shares = %d, want 2000", s.AcceptedShares)
	}
	if s.RejectedShares != 2000 {
		t.Fatalf("rejected shares = %d, want 2000", s.RejectedShares)
	}
	if s.Bans != 2000 {
		t.Fatalf("bans = %d, want 2000", s.Bans)
	}
	if s.VardiffChanges != 2000 {
		t.Fatalf("vardiff changes = %d, want 2000", s.VardiffChanges)
	}
	if !s.RegionHealth["us-east"] {
		t.Fatal("us-east should be healthy")
	}
}
