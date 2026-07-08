package stratum

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"testing"

	"github.com/emanwrxsti/icminers-stratum-v1/internal/coins"
	"github.com/emanwrxsti/icminers-stratum-v1/internal/config"
	"github.com/emanwrxsti/icminers-stratum-v1/internal/logging"
	"github.com/emanwrxsti/icminers-stratum-v1/internal/metrics"
	"github.com/emanwrxsti/icminers-stratum-v1/internal/pool"
	"github.com/emanwrxsti/icminers-stratum-v1/internal/stratum/protocol"
	"github.com/emanwrxsti/icminers-stratum-v1/internal/stratum/session"
)

type stubShareSink struct {
	result *coins.ShareResult
	err    error
}

func (s stubShareSink) SubmitShare(ctx context.Context, poolID string, submit coins.ShareSubmit) (*coins.ShareResult, error) {
	return s.result, s.err
}

func newTestSession(t *testing.T) *session.Session {
	t.Helper()

	clientConn, serverConn := net.Pipe()

	t.Cleanup(func() {
		_ = clientConn.Close()
		_ = serverConn.Close()
	})

	// The handler writes JSON-RPC responses to the session connection.
	// net.Pipe blocks writes unless the other side is being read.
	go func() {
		_, _ = io.Copy(io.Discard, serverConn)
	}()

	sess := session.NewSession("sess", "pool", clientConn)
	sess.Subscribe("en1")
	sess.Authorize("worker")

	return sess
}

func newSubmitRequest() *protocol.Request {
	return &protocol.Request{
		ID:     json.RawMessage(`1`),
		Method: protocol.MethodSubmit,
		Params: json.RawMessage(`[
			"worker",
			"job",
			"ex2",
			"ntime",
			"nonce"
		]`),
	}
}

func TestHandlerSubmitMetricsAccepted(t *testing.T) {
	log := logging.New(logging.Options{})
	lifecycle := pool.NewManager(log, nil, []config.PoolConfig{{ID: "pool", Enabled: true}})
	collector := metrics.New()

	h := NewHandler(
		log,
		lifecycle,
		nil,
		nil,
		stubShareSink{result: &coins.ShareResult{}},
		collector,
	)

	sess := newTestSession(t)
	req := newSubmitRequest()

	if err := h.Handle(context.Background(), sess, req); err != nil {
		t.Fatalf("handle submit: %v", err)
	}

	snapshot := collector.Snapshot()
	if snapshot.AcceptedShares != 1 {
		t.Fatalf("expected accepted shares metric to increment, got %d", snapshot.AcceptedShares)
	}
	if snapshot.RejectedShares != 0 {
		t.Fatalf("expected rejected shares to remain 0, got %d", snapshot.RejectedShares)
	}
}

func TestHandlerSubmitMetricsRejected(t *testing.T) {
	log := logging.New(logging.Options{})
	lifecycle := pool.NewManager(log, nil, []config.PoolConfig{{ID: "pool", Enabled: true}})
	collector := metrics.New()

	h := NewHandler(
		log,
		lifecycle,
		nil,
		nil,
		stubShareSink{err: errors.New("boom")},
		collector,
	)

	sess := newTestSession(t)
	req := newSubmitRequest()

	if err := h.Handle(context.Background(), sess, req); err != nil {
		t.Fatalf("handle submit: %v", err)
	}

	snapshot := collector.Snapshot()
	if snapshot.RejectedShares != 1 {
		t.Fatalf("expected rejected shares metric to increment, got %d", snapshot.RejectedShares)
	}
	if snapshot.AcceptedShares != 0 {
		t.Fatalf("expected accepted shares to remain 0, got %d", snapshot.AcceptedShares)
	}
}

func TestServerSessionMetrics(t *testing.T) {
	collector := metrics.New()
	srv := &Server{metrics: collector}

	srv.trackSessionAdded()
	if got := collector.Snapshot().ConnectedMiners; got != 1 {
		t.Fatalf("expected connected miners metric to increment, got %d", got)
	}

	srv.trackSessionRemoved()
	if got := collector.Snapshot().ConnectedMiners; got != 0 {
		t.Fatalf("expected connected miners metric to decrement, got %d", got)
	}

	srv.trackSessionRemoved()
	if got := collector.Snapshot().ConnectedMiners; got != 0 {
		t.Fatalf("expected connected miners metric to stay at zero, got %d", got)
	}
}

func TestBanMetrics(t *testing.T) {
	// Create mock metrics collector
	collector := &metrics.Collector{}

	// Simulate ban events
	collector.IncBan("192.168.1.1")
	collector.IncBan("192.168.1.2")

	// Verify metrics counter
	if got, want := collector.BanCount(), int(2); got != want {
		t.Errorf("got %d bans, want %d", got, want)
	}
}
