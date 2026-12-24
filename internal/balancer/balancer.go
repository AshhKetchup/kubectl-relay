// Package balancer implements backend selection strategies.
//
// Strategies are index-based so they stay decoupled from backend types: the
// caller passes the number of candidates and a function returning the current
// in-flight load for candidate i, and gets back the chosen index.
package balancer

import "fmt"

// Balancer picks one of n candidates. n is always > 0.
type Balancer interface {
	Pick(n int, load func(i int) int64) int
	Name() string
}

// Strategy names accepted by New.
const (
	RoundRobin = "round-robin"
	LeastConn  = "least-conn"
	Random     = "random"
	P2C        = "p2c" // power of two choices
)

// Names lists the available strategies.
func Names() []string { return []string{RoundRobin, LeastConn, Random, P2C} }

// New returns the balancer for the given strategy name.
//
// TODO: implement the strategies.
func New(name string) (Balancer, error) {
	return nil, fmt.Errorf("balancer %q: not implemented", name)
}
