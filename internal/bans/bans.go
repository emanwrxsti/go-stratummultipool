package bans

import (
	"sync"
	"time"
)

type Reason string

const (
	InvalidShare   Reason = "invalid_share"
	MalformedJSON  Reason = "malformed_json"
	AuthFailure    Reason = "auth_failure"
	DuplicateShare Reason = "duplicate_share"
	Manual         Reason = "manual"
)

type Config struct {
	BanDuration             time.Duration
	InvalidShareThreshold   int
	MalformedJSONThreshold  int
	AuthFailureThreshold    int
	DuplicateShareThreshold int
}

type Ban struct {
	Key       string
	Reason    Reason
	Until     time.Time
	CreatedAt time.Time
}

type Manager struct {
	mu  sync.Mutex
	cfg Config

	ipBans     map[string]Ban
	workerBans map[string]Ban

	ipViolations     map[string]map[Reason]int
	workerViolations map[string]map[Reason]int
}

func New(cfg Config) *Manager {
	if cfg.BanDuration <= 0 {
		cfg.BanDuration = 10 * time.Minute
	}
	if cfg.InvalidShareThreshold <= 0 {
		cfg.InvalidShareThreshold = 5
	}
	if cfg.MalformedJSONThreshold <= 0 {
		cfg.MalformedJSONThreshold = 5
	}
	if cfg.AuthFailureThreshold <= 0 {
		cfg.AuthFailureThreshold = 5
	}
	if cfg.DuplicateShareThreshold <= 0 {
		cfg.DuplicateShareThreshold = 5
	}

	return &Manager{
		cfg:              cfg,
		ipBans:           make(map[string]Ban),
		workerBans:       make(map[string]Ban),
		ipViolations:     make(map[string]map[Reason]int),
		workerViolations: make(map[string]map[Reason]int),
	}
}

func (m *Manager) RecordInvalidShare(ip, worker string) {
	m.record(InvalidShare, ip, worker)
}

func (m *Manager) RecordMalformedJSON(ip, worker string) {
	m.record(MalformedJSON, ip, worker)
}

func (m *Manager) RecordAuthFailure(ip, worker string) {
	m.record(AuthFailure, ip, worker)
}

func (m *Manager) RecordDuplicateShare(ip, worker string) {
	m.record(DuplicateShare, ip, worker)
}

func (m *Manager) BanIP(ip string, reason Reason) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.banIPLocked(ip, reason)
}

func (m *Manager) BanWorker(worker string, reason Reason) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.banWorkerLocked(worker, reason)
}

func (m *Manager) UnbanIP(ip string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.ipBans, ip)
	delete(m.ipViolations, ip)
}

func (m *Manager) UnbanWorker(worker string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.workerBans, worker)
	delete(m.workerViolations, worker)
}

func (m *Manager) IsIPBanned(ip string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.isIPBannedLocked(ip, time.Now())
}

func (m *Manager) IsWorkerBanned(worker string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.isWorkerBannedLocked(worker, time.Now())
}

func (m *Manager) CleanupExpired() {
	m.mu.Lock()
	defer m.mu.Unlock()
	now := time.Now()

	for ip, ban := range m.ipBans {
		if !ban.Until.After(now) {
			delete(m.ipBans, ip)
		}
	}
	for worker, ban := range m.workerBans {
		if !ban.Until.After(now) {
			delete(m.workerBans, worker)
		}
	}
}

func (m *Manager) ListIPBans() []Ban {
	m.mu.Lock()
	defer m.mu.Unlock()
	now := time.Now()

	out := make([]Ban, 0, len(m.ipBans))
	for ip, ban := range m.ipBans {
		if ban.Until.After(now) {
			out = append(out, ban)
		} else {
			delete(m.ipBans, ip)
		}
	}
	return out
}

func (m *Manager) ListWorkerBans() []Ban {
	m.mu.Lock()
	defer m.mu.Unlock()
	now := time.Now()

	out := make([]Ban, 0, len(m.workerBans))
	for worker, ban := range m.workerBans {
		if ban.Until.After(now) {
			out = append(out, ban)
		} else {
			delete(m.workerBans, worker)
		}
	}
	return out
}

func (m *Manager) record(reason Reason, ip, worker string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if ip != "" {
		if m.ipViolations[ip] == nil {
			m.ipViolations[ip] = make(map[Reason]int)
		}
		m.ipViolations[ip][reason]++
		if m.ipViolations[ip][reason] >= m.threshold(reason) {
			m.banIPLocked(ip, reason)
		}
	}

	if worker != "" {
		if m.workerViolations[worker] == nil {
			m.workerViolations[worker] = make(map[Reason]int)
		}
		m.workerViolations[worker][reason]++
		if m.workerViolations[worker][reason] >= m.threshold(reason) {
			m.banWorkerLocked(worker, reason)
		}
	}
}

func (m *Manager) threshold(reason Reason) int {
	switch reason {
	case InvalidShare:
		return m.cfg.InvalidShareThreshold
	case MalformedJSON:
		return m.cfg.MalformedJSONThreshold
	case AuthFailure:
		return m.cfg.AuthFailureThreshold
	case DuplicateShare:
		return m.cfg.DuplicateShareThreshold
	default:
		return 1
	}
}

func (m *Manager) banIPLocked(ip string, reason Reason) {
	if ip == "" {
		return
	}
	now := time.Now()
	m.ipBans[ip] = Ban{
		Key:       ip,
		Reason:    reason,
		CreatedAt: now,
		Until:     now.Add(m.cfg.BanDuration),
	}
	delete(m.ipViolations, ip)
}

func (m *Manager) banWorkerLocked(worker string, reason Reason) {
	if worker == "" {
		return
	}
	now := time.Now()
	m.workerBans[worker] = Ban{
		Key:       worker,
		Reason:    reason,
		CreatedAt: now,
		Until:     now.Add(m.cfg.BanDuration),
	}
	delete(m.workerViolations, worker)
}

func (m *Manager) isIPBannedLocked(ip string, now time.Time) bool {
	ban, ok := m.ipBans[ip]
	if !ok {
		return false
	}
	if !ban.Until.After(now) {
		delete(m.ipBans, ip)
		return false
	}
	return true
}

func (m *Manager) isWorkerBannedLocked(worker string, now time.Time) bool {
	ban, ok := m.workerBans[worker]
	if !ok {
		return false
	}
	if !ban.Until.After(now) {
		delete(m.workerBans, worker)
		return false
	}
	return true
}
