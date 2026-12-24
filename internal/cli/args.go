package cli

import (
	"fmt"
	"strconv"
	"strings"

	"k8s.io/apimachinery/pkg/util/validation"
)

// PortMapping pairs a local listener (zero selects a free port) with a pod port.
type PortMapping struct {
	Local  int
	Remote string
}

func parseArgs(args []string, selector string) (string, []PortMapping, error) {
	var target string
	if len(args) > 0 && strings.Contains(args[0], "/") {
		target, args = args[0], args[1:]
		kind, name, _ := strings.Cut(target, "/")
		if kind == "" || name == "" || strings.Contains(name, "/") {
			return "", nil, fmt.Errorf("invalid target %q: expected TYPE/NAME", target)
		}
	}
	if (target == "") == (strings.TrimSpace(selector) == "") {
		return "", nil, fmt.Errorf("specify exactly one of TYPE/NAME or --selector")
	}
	if len(args) == 0 {
		return "", nil, fmt.Errorf("provide at least one port mapping, for example 8080:80")
	}
	ports := make([]PortMapping, 0, len(args))
	seen := make(map[int]bool)
	for _, arg := range args {
		mapping, err := parseMapping(arg)
		if err != nil {
			return "", nil, err
		}
		if mapping.Local != 0 && seen[mapping.Local] {
			return "", nil, fmt.Errorf("invalid mapping %q: duplicate local port %d", arg, mapping.Local)
		}
		seen[mapping.Local] = true
		ports = append(ports, mapping)
	}
	return target, ports, nil
}

func parseMapping(arg string) (PortMapping, error) {
	local, remote, explicit := strings.Cut(arg, ":")
	if !explicit {
		remote = local
		if len(validation.IsValidPortName(remote)) == 0 {
			return PortMapping{}, fmt.Errorf("named port %q needs a local port, for example 8080:%s", arg, remote)
		}
	}
	var port uint64
	if local != "" {
		var err error
		port, err = strconv.ParseUint(local, 10, 16)
		if err != nil || port == 0 {
			return PortMapping{}, fmt.Errorf("invalid mapping %q: local port must be 1-65535 or empty", arg)
		}
	}
	if n, err := strconv.ParseUint(remote, 10, 16); (err != nil || n == 0) && len(validation.IsValidPortName(remote)) != 0 {
		return PortMapping{}, fmt.Errorf("invalid mapping %q: remote port must be 1-65535 or a valid Kubernetes port name", arg)
	}
	return PortMapping{Local: int(port), Remote: remote}, nil
}
