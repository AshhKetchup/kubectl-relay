package cli

import (
	"reflect"
	"strings"
	"testing"
)

func TestParseArgs(t *testing.T) {
	for _, tc := range []struct {
		name, input, selector, target string
		ports                         []PortMapping
		problem                       string
	}{
		{"target", "svc/api 80 8080:http :443", "", "svc/api", []PortMapping{{80, "80"}, {8080, "http"}, {0, "443"}}, ""},
		{"selector", "8080:80", "app=api", "", []PortMapping{{8080, "80"}}, ""},
		{"two ephemeral", "svc/api :80 :90", "", "svc/api", []PortMapping{{0, "80"}, {0, "90"}}, ""},
		{"bounds", "svc/api 1:65535 65535:1", "", "svc/api", []PortMapping{{1, "65535"}, {65535, "1"}}, ""},
		{"both", "svc/api 80", "app=api", "", nil, "selector"},
		{"neither", "80", "", "", nil, "TYPE/NAME"},
		{"missing name", "svc/ 80", "", "", nil, "svc/"},
		{"extra slash", "svc/api/web 80", "", "", nil, "svc/api/web"},
		{"no ports", "svc/api", "", "", nil, "port"},
		{"bare name", "svc/api http", "", "", nil, "http"},
		{"duplicate local", "svc/api 80 80:81", "", "", nil, "duplicate"},
		{"local zero", "svc/api 0:80", "", "", nil, "0:80"},
		{"remote zero", "svc/api :0", "", "", nil, ":0"},
		{"local overflow", "svc/api 65536:80", "", "", nil, "65536:80"},
		{"remote overflow", "svc/api 80:65536", "", "", nil, "80:65536"},
		{"negative", "svc/api 80:-1", "", "", nil, "80:-1"},
		{"non-numeric local", "svc/api web:80", "", "", nil, "web:80"},
		{"extra colon", "svc/api 80:90:100", "", "", nil, "80:90:100"},
		{"empty remote", "svc/api 80:", "", "", nil, "80:"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			target, ports, err := parseArgs(strings.Fields(tc.input), tc.selector)
			if tc.problem != "" {
				if err == nil || !strings.Contains(err.Error(), tc.problem) {
					t.Fatalf("expected error containing %q, got %v", tc.problem, err)
				}
				return
			}
			if err != nil || target != tc.target || !reflect.DeepEqual(ports, tc.ports) {
				t.Fatalf("got %q, %v, %v; want %q, %v", target, ports, err, tc.target, tc.ports)
			}
		})
	}
}

func TestRunReturnsMappingError(t *testing.T) {
	err := (&options{}).run(nil, []string{"svc/api", "80:65536"})
	if err == nil || !strings.Contains(err.Error(), "80:65536") {
		t.Fatalf("expected the invalid mapping in the error, got %v", err)
	}
}
