package relay

import (
	"errors"
	"net"
	"net/url"

	"k8s.io/apimachinery/pkg/util/httpstream"
	"k8s.io/client-go/rest"
)

// NewDialer builds a port-forward dialer for a pod's portforward URL.
//
// TODO: SPDY dialer (spdy.RoundTripperFor + spdy.NewDialer), optionally with
// the SPDY-over-WebSocket fallback used by kubectl.
func NewDialer(cfg *rest.Config, u *url.URL) (httpstream.Dialer, error) {
	return nil, errors.New("relay.NewDialer: not implemented")
}

// Tunnel is one long-lived, multiplexed port-forward connection to a pod.
// Each client connection becomes a new stream pair on it.
type Tunnel struct {
	Pod string
	ID  int
}

// Usable reports whether the tunnel can accept new connections.
func (t *Tunnel) Usable() bool { return false }

// Active is the number of in-flight connections on this tunnel.
func (t *Tunnel) Active() int64 { return 0 }

// Forward proxies client through a new stream to port on the pod. started is
// false if setup failed before any bytes moved, so the caller can retry
// on another tunnel.
//
// TODO: create error + data streams, copy both ways.
func (t *Tunnel) Forward(client net.Conn, port int32) (started bool, err error) {
	return false, errors.New("relay.Tunnel.Forward: not implemented")
}

// Close tears the tunnel down.
func (t *Tunnel) Close() {}
