// Command kubectl-relay is a kubectl plugin that acts as a client-side load
// balancer: it opens port-forward tunnels to every ready replica of a service
// or workload and spreads local connections across them.
package main

import (
	"os"

	"github.com/kubectl-relay/kubectl-relay/internal/cli"
)

func main() {
	if err := cli.NewRootCommand().Execute(); err != nil {
		os.Exit(1)
	}
}
