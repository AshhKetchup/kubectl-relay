// Package relay accepts local connections and load balances them across
// pooled port-forward tunnels to every ready pod.
package relay

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"time"

	"k8s.io/apimachinery/pkg/util/httpstream"

	"github.com/kubectl-relay/kubectl-relay/internal/balancer"
	"github.com/kubectl-relay/kubectl-relay/internal/discovery"
)

// DialerFactory returns a port-forward dialer for the named pod.
type DialerFactory func(pod string) (httpstream.Dialer, error)

// Config controls relay behaviour.
type Config struct {
	ConnsPerPod   int               // tunnels opened per pod
	Balancer      balancer.Balancer // backend selection strategy
	DrainTimeout  time.Duration     // grace period for removed pods
	StatsInterval time.Duration     // 0 disables periodic stats
}

// Relay owns the tunnel pool and the accept loops.
type Relay struct {
	cfg    Config
	dialer DialerFactory
	log    *slog.Logger
}

// New creates a Relay.
func New(cfg Config, dialer DialerFactory, log *slog.Logger) *Relay {
	return &Relay{cfg: cfg, dialer: dialer, log: log}
}

// Update reconciles the tunnel pool against the current ready endpoints.
//
// TODO: open ConnsPerPod tunnels for new pods, drain removed pods.
func (r *Relay) Update(eps []discovery.Endpoint) {}

// Serve accepts connections on ln and forwards them to the remote port at
// index portIdx of each endpoint.
//
// TODO: accept loop -> pick tunnel via balancer -> Tunnel.Forward, retry on
// setup failure.
func (r *Relay) Serve(ctx context.Context, ln net.Listener, portIdx int) error {
	return errors.New("relay.Serve: not implemented")
}
