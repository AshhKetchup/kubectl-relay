// Package cli wires the kubectl-relay command line.
package cli

import (
	"fmt"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"k8s.io/cli-runtime/pkg/genericclioptions"

	"github.com/kubectl-relay/kubectl-relay/internal/balancer"
)

type options struct {
	configFlags   *genericclioptions.ConfigFlags
	selector      string
	address       string
	connsPerPod   int
	strategy      string
	statsInterval time.Duration
	verbose       bool
}

// NewRootCommand builds the `kubectl relay` command.
func NewRootCommand() *cobra.Command {
	o := &options{configFlags: genericclioptions.NewConfigFlags(true)}

	cmd := &cobra.Command{
		Use:   "kubectl-relay [TYPE/NAME] [LOCAL_PORT:]REMOTE_PORT [...]",
		Short: "Client-side load-balancing port-forward across all replica pods",
		Long: `kubectl relay works like kubectl port-forward, but opens tunnels to every
ready pod behind a service or workload and load balances local connections
across them.`,
		Example: `  kubectl relay svc/api 8080:80
  kubectl relay deploy/api 8080:http --strategy least-conn --conns-per-pod 4
  kubectl relay -l app=api 9090:9090`,
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			return o.run(cmd, args)
		},
	}

	f := cmd.Flags()
	o.configFlags.AddFlags(f)
	f.StringVarP(&o.selector, "selector", "l", "", "Label selector for target pods (instead of TYPE/NAME)")
	f.StringVar(&o.address, "address", "127.0.0.1", "Local address to listen on")
	f.IntVar(&o.connsPerPod, "conns-per-pod", 2, "Number of tunnels to open per pod")
	f.StringVar(&o.strategy, "strategy", balancer.RoundRobin,
		"Load balancing strategy: "+strings.Join(balancer.Names(), ", "))
	f.DurationVar(&o.statsInterval, "stats-interval", 0, "Log per-pod stats at this interval (0 disables)")
	f.BoolVarP(&o.verbose, "verbose", "v", false, "Debug logging")
	return cmd
}

// run is the entrypoint.
//
// TODO:
//  1. build rest config + clientset from o.configFlags
//  2. discovery.Resolve -> Target
//  3. open local listeners, start relay.Serve per mapping
//  4. Target.Watch -> relay.Update
//  5. wait for SIGINT/SIGTERM
func (o *options) run(cmd *cobra.Command, args []string) error {
	if _, _, err := parseArgs(args, o.selector); err != nil {
		return err
	}
	return fmt.Errorf("not implemented yet")
}
