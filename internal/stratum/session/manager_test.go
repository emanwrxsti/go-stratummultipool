package session

import (
	"net"
	"testing"
)

func TestManagerForEachSnapshotsAllSessions(t *testing.T) {
	m := NewManager(0)

	c1, c2 := net.Pipe()
	defer c1.Close()
	defer c2.Close()

	c3, c4 := net.Pipe()
	defer c3.Close()
	defer c4.Close()

	s1 := NewSession("s1", "pool-a", c1)
	s2 := NewSession("s2", "pool-b", c3)

	if !m.Add(s1) {
		t.Fatal("expected s1 to be added")
	}

	if !m.Add(s2) {
		t.Fatal("expected s2 to be added")
	}

	seen := map[string]bool{}

	m.ForEach(func(s *Session) {
		seen[s.ID] = true
	})

	if !seen["s1"] {
		t.Fatal("expected s1 to be seen")
	}

	if !seen["s2"] {
		t.Fatal("expected s2 to be seen")
	}
}

func TestManagerForEachAllowsRemoveInsideCallback(t *testing.T) {
	m := NewManager(0)

	c1, c2 := net.Pipe()
	defer c1.Close()
	defer c2.Close()

	s1 := NewSession("s1", "pool-a", c1)

	if !m.Add(s1) {
		t.Fatal("expected s1 to be added")
	}

	m.ForEach(func(s *Session) {
		m.Remove(s)
	})

	if got := m.Count(); got != 0 {
		t.Fatalf("expected 0 sessions after remove in callback, got %d", got)
	}
}
