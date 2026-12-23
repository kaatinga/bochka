package bochka_test

import (
	"context"
	"net"
	"testing"
	"time"

	"github.com/kaatinga/bochka"
)

// freePort returns a host port that was free a moment ago, for tests that need
// to request an explicit one.
func freePort(t *testing.T) uint16 {
	t.Helper()

	l, err := net.Listen("tcp", ":0")
	if err != nil {
		t.Fatalf("failed to find a free port: %v", err)
	}
	defer func() { _ = l.Close() }()

	return l.Addr().(*net.TCPAddr).AddrPort().Port()
}

func Test_DefaultPortsDoNotCollide(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 60*time.Second)
	defer cancel()

	first := bochka.NewRedis(t, ctx)
	second := bochka.NewRedis(t, ctx)
	for _, helper := range []*bochka.Bochka[*bochka.RedisService]{first, second} {
		if err := helper.Start(); err != nil {
			t.Fatalf("failed to start Redis container: %v", err)
		}
	}

	if first.Service().Port() == second.Service().Port() {
		t.Errorf("both containers report host port %d", first.Service().Port())
	}
}
