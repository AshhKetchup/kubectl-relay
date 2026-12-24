package balancer

import "testing"

func TestNamesNotEmpty(t *testing.T) {
	if len(Names()) == 0 {
		t.Fatal("no strategies registered")
	}
}
