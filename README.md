# kubectl-relay

A kubectl plugin that works as a client-side proxy and load balancer. It opens
port-forward tunnels to **every ready replica** of a service or workload and
spreads local connections across them.

```sh
kubectl relay svc/api 8080:80
kubectl relay deploy/api 8080:http --strategy least-conn --conns-per-pod 4
kubectl relay -l app=api 9090:9090
```

## Layout

```
cmd/kubectl-relay/    plugin entrypoint (binary name must be kubectl-relay)
internal/cli/         cobra command + kubectl config flags
internal/discovery/   target -> pod selector, informer watch of ready pods
internal/balancer/    round-robin / least-conn / random / p2c strategies
internal/relay/       local listeners, tunnel pool, per-pod SPDY tunnels
```

## Build

```sh
make build     # bin/kubectl-relay
make install   # go install, then `kubectl relay ...`
```
