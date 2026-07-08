package regionhealth

import (
	"sort"
	"sync"
	"time"

	"github.com/emanwrxsti/icminers-stratum-v1/internal/metrics"
)

const DefaultStaleTimeout = 5 * time.Minute

type Config struct {
	StaleTimeout time.Duration
}

type Region struct {
	Name     string
	Healthy  bool
	LastSeen time.Time
	Stale    bool
}

type Snapshot struct {
	Regions    []Region
	LastUpdate time.Time
}

type Manager struct {
	mu sync.RWMutex

	cfg       Config
	collector *metrics.Collector
	regions   map[string]Region

	lastUpdate time.Time
	now        func() time.Time
}

func New(cfg Config, collector *metrics.Collector) *Manager {
	if cfg.StaleTimeout <= 0 {
		cfg.StaleTimeout = DefaultStaleTimeout
	}

	return &Manager{
		cfg:       cfg,
		collector: collector,
		regions:   make(map[string]Region),
		now:       time.Now,
	}
}

func (m *Manager) SetRegionHealthy(name string, healthy bool) {
	if name == "" {
		return
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	now := m.now().UTC()

	m.regions[name] = Region{
		Name:     name,
		Healthy:  healthy,
		LastSeen: now,
		Stale:    false,
	}
	m.lastUpdate = now

	if m.collector != nil {
		m.collector.SetRegionHealthy(name, healthy)
	}
}

func (m *Manager) MarkSeen(name string) {
	if name == "" {
		return
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	now := m.now().UTC()

	r := m.regions[name]
	r.Name = name
	r.LastSeen = now
	r.Stale = false
	m.regions[name] = r
	m.lastUpdate = now

	if m.collector != nil {
		m.collector.SetRegionHealthy(name, r.Healthy)
	}
}

func (m *Manager) IsRegionHealthy(name string) bool {
	m.mu.RLock()
	r, ok := m.regions[name]
	staleTimeout := m.cfg.StaleTimeout
	now := m.now().UTC()
	m.mu.RUnlock()

	if !ok {
		return false
	}

	if now.Sub(r.LastSeen) > staleTimeout {
		if m.collector != nil {
			m.collector.SetRegionHealthy(name, false)
		}
		return false
	}

	return r.Healthy
}

func (m *Manager) List() []Region {
	m.mu.RLock()
	defer m.mu.RUnlock()

	now := m.now().UTC()
	out := make([]Region, 0, len(m.regions))

	for _, r := range m.regions {
		r.Stale = now.Sub(r.LastSeen) > m.cfg.StaleTimeout
		if r.Stale {
			r.Healthy = false
		}
		out = append(out, r)
	}

	sort.Slice(out, func(i, j int) bool {
		return out[i].Name < out[j].Name
	})

	return out
}

func (m *Manager) Snapshot() Snapshot {
	m.mu.RLock()
	lastUpdate := m.lastUpdate
	m.mu.RUnlock()

	return Snapshot{
		Regions:    m.List(),
		LastUpdate: lastUpdate,
	}
}

func (m *Manager) CleanupStale() int {
	m.mu.Lock()
	defer m.mu.Unlock()

	now := m.now().UTC()
	removed := 0

	for name, r := range m.regions {
		if now.Sub(r.LastSeen) > m.cfg.StaleTimeout {
			delete(m.regions, name)
			removed++

			if m.collector != nil {
				m.collector.SetRegionHealthy(name, false)
			}
		}
	}

	return removed
}
