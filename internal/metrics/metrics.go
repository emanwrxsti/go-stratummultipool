package metrics

import "sync"

// Snapshot is a point-in-time copy of all metrics.
type Snapshot struct {
	AcceptedShares  uint64
	RejectedShares  uint64
	Bans            uint64
	VardiffChanges  uint64
	ConnectedMiners int64
	RegionHealth    map[string]bool
}

// Collector stores lightweight in-process metrics.
// It is safe for concurrent use.
type Collector struct {
	mu sync.RWMutex

	acceptedShares uint64
	rejectedShares uint64
	bans           uint64
	vardiffChanges uint64

	connectedMiners int64
	regionHealth    map[string]bool
}

// New creates a new metrics collector.
func New() *Collector {
	return &Collector{
		regionHealth: make(map[string]bool),
	}
}

func (c *Collector) IncAcceptedShares() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.acceptedShares++
}

func (c *Collector) AddAcceptedShares(n uint64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.acceptedShares += n
}

// IncBan increments the ban counter
func (c *Collector) IncBan(reason string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.bans++
	// Log ban reason if needed
}

// BanCount returns the current ban count
func (c *Collector) BanCount() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return int(c.bans)
}

func (c *Collector) IncRejectedShares() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.rejectedShares++
}

func (c *Collector) AddRejectedShares(n uint64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.rejectedShares += n
}

func (c *Collector) IncBans() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.bans++
}

func (c *Collector) AddBans(n uint64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.bans += n
}

func (c *Collector) IncVardiffChanges() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.vardiffChanges++
}

func (c *Collector) AddVardiffChanges(n uint64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.vardiffChanges += n
}

// MinerConnected increments the connected miner gauge.
func (c *Collector) MinerConnected() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.connectedMiners++
}

// MinerDisconnected decrements the connected miner gauge.
// The value is never allowed to go below zero.
func (c *Collector) MinerDisconnected() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.connectedMiners > 0 {
		c.connectedMiners--
	}
}

// SetConnectedMiners sets the connected miner gauge.
// Negative values are clamped to zero.
func (c *Collector) SetConnectedMiners(n int64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if n < 0 {
		n = 0
	}
	c.connectedMiners = n
}

// SetRegionHealthy records health for a named region.
func (c *Collector) SetRegionHealthy(region string, healthy bool) {
	if region == "" {
		return
	}

	c.mu.Lock()
	defer c.mu.Unlock()
	c.regionHealth[region] = healthy
}

// RegionHealthy returns the health state for a named region.
// Missing regions are treated as unhealthy.
func (c *Collector) RegionHealthy(region string) bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.regionHealth[region]
}

// Snapshot returns a stable copy of current metrics.
func (c *Collector) Snapshot() Snapshot {
	c.mu.RLock()
	defer c.mu.RUnlock()

	regions := make(map[string]bool, len(c.regionHealth))
	for region, healthy := range c.regionHealth {
		regions[region] = healthy
	}

	return Snapshot{
		AcceptedShares:  c.acceptedShares,
		RejectedShares:  c.rejectedShares,
		Bans:            c.bans,
		VardiffChanges:  c.vardiffChanges,
		ConnectedMiners: c.connectedMiners,
		RegionHealth:    regions,
	}
}

// Export is an alias for Snapshot for callers that prefer export wording.
func (c *Collector) Export() Snapshot {
	return c.Snapshot()
}
