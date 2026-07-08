package bans

import (
	"sync"
	"testing"
	"time"
)

func TestIPBanAfterInvalidShareThreshold(t *testing.T) {
	m := New(Config{
		BanDuration:           time.Minute,
		InvalidShareThreshold: 2,
	})

	m.RecordInvalidShare("192.168.1.10", "worker1")
	if m.IsIPBanned("192.168.1.10") {
		t.Fatal("IP should not be banned before threshold")
	}

	m.RecordInvalidShare("192.168.1.10", "worker1")
	if !m.IsIPBanned("192.168.1.10") {
		t.Fatal("IP should be banned after threshold")
	}
}

func TestWorkerBanAfterAuthFailureThreshold(t *testing.T) {
	m := New(Config{
		BanDuration:          time.Minute,
		AuthFailureThreshold: 2,
	})

	m.RecordAuthFailure("10.0.0.1", "bad.worker")
	if m.IsWorkerBanned("bad.worker") {
		t.Fatal("worker should not be banned before threshold")
	}

	m.RecordAuthFailure("10.0.0.2", "bad.worker")
	if !m.IsWorkerBanned("bad.worker") {
		t.Fatal("worker should be banned after threshold")
	}
}

func TestMalformedJSONBan(t *testing.T) {
	m := New(Config{
		BanDuration:            time.Minute,
		MalformedJSONThreshold: 1,
	})

	m.RecordMalformedJSON("172.16.0.5", "")
	if !m.IsIPBanned("172.16.0.5") {
		t.Fatal("IP should be banned for malformed JSON threshold")
	}
}

func TestDuplicateShareBan(t *testing.T) {
	m := New(Config{
		BanDuration:             time.Minute,
		DuplicateShareThreshold: 1,
	})

	m.RecordDuplicateShare("172.16.0.8", "dup.worker")
	if !m.IsIPBanned("172.16.0.8") {
		t.Fatal("IP should be banned for duplicate share threshold")
	}
	if !m.IsWorkerBanned("dup.worker") {
		t.Fatal("worker should be banned for duplicate share threshold")
	}
}

func TestManualBanAndUnbanIP(t *testing.T) {
	m := New(Config{BanDuration: time.Minute})

	m.BanIP("203.0.113.1", Manual)
	if !m.IsIPBanned("203.0.113.1") {
		t.Fatal("IP should be manually banned")
	}

	m.UnbanIP("203.0.113.1")
	if m.IsIPBanned("203.0.113.1") {
		t.Fatal("IP should be unbanned")
	}
}

func TestManualBanAndUnbanWorker(t *testing.T) {
	m := New(Config{BanDuration: time.Minute})

	m.BanWorker("worker.manual", Manual)
	if !m.IsWorkerBanned("worker.manual") {
		t.Fatal("worker should be manually banned")
	}

	m.UnbanWorker("worker.manual")
	if m.IsWorkerBanned("worker.manual") {
		t.Fatal("worker should be unbanned")
	}
}

func TestBanExpires(t *testing.T) {
	m := New(Config{
		BanDuration:           30 * time.Millisecond,
		InvalidShareThreshold: 1,
	})

	m.RecordInvalidShare("198.51.100.9", "")
	if !m.IsIPBanned("198.51.100.9") {
		t.Fatal("IP should be banned immediately")
	}

	time.Sleep(60 * time.Millisecond)

	if m.IsIPBanned("198.51.100.9") {
		t.Fatal("IP ban should expire")
	}
}

func TestCleanupExpired(t *testing.T) {
	m := New(Config{
		BanDuration:           30 * time.Millisecond,
		InvalidShareThreshold: 1,
	})

	m.RecordInvalidShare("198.51.100.20", "")
	if len(m.ListIPBans()) != 1 {
		t.Fatal("expected one active IP ban")
	}

	time.Sleep(60 * time.Millisecond)
	m.CleanupExpired()

	if len(m.ListIPBans()) != 0 {
		t.Fatal("expected expired ban to be cleaned up")
	}
}

func TestListBans(t *testing.T) {
	m := New(Config{BanDuration: time.Minute})

	m.BanIP("192.0.2.10", Manual)
	m.BanWorker("listed.worker", Manual)

	ipBans := m.ListIPBans()
	if len(ipBans) != 1 {
		t.Fatalf("expected 1 IP ban, got %d", len(ipBans))
	}
	if ipBans[0].Key != "192.0.2.10" {
		t.Fatalf("unexpected IP ban key: %s", ipBans[0].Key)
	}

	workerBans := m.ListWorkerBans()
	if len(workerBans) != 1 {
		t.Fatalf("expected 1 worker ban, got %d", len(workerBans))
	}
	if workerBans[0].Key != "listed.worker" {
		t.Fatalf("unexpected worker ban key: %s", workerBans[0].Key)
	}
}

func TestConcurrentAccess(t *testing.T) {
	m := New(Config{
		BanDuration:          time.Minute,
		AuthFailureThreshold: 1000,
	})

	var wg sync.WaitGroup

	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 100; j++ {
				m.RecordAuthFailure("10.10.10.10", "concurrent.worker")
				_ = m.IsIPBanned("10.10.10.10")
				_ = m.IsWorkerBanned("concurrent.worker")
				_ = m.ListIPBans()
				_ = m.ListWorkerBans()
			}
		}()
	}

	wg.Wait()
}
