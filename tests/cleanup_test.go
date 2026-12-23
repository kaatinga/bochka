package bochka_test

import (
	"context"
	"testing"
	"time"

	"github.com/containerd/errdefs"
	"github.com/testcontainers/testcontainers-go"

	"github.com/kaatinga/bochka"
)

// assertRemoved fails the test if the container or the network still exists.
func assertRemoved(t *testing.T, ctr testcontainers.Container, networkName string) {
	t.Helper()

	if ctr == nil {
		t.Fatal("expected the helper to hold a container")
	}
	if _, err := ctr.State(t.Context()); !errdefs.IsNotFound(err) {
		t.Errorf("container is still there: err = %v, want not found", err)
	}

	provider, err := testcontainers.NewDockerProvider()
	if err != nil {
		t.Fatalf("failed to create docker provider: %v", err)
	}
	defer func() { _ = provider.Close() }()

	_, err = provider.GetNetwork(t.Context(), testcontainers.NetworkRequest{Name: networkName})
	if !errdefs.IsNotFound(err) {
		t.Errorf("network is still there: err = %v, want not found", err)
	}
}

func Test_CleanupWithoutClose(t *testing.T) {
	tests := map[string]struct {
		opts    []bochka.Option
		wantErr bool
	}{
		"successful start": {},
		// The container is created but exits right away, so Start fails.
		"failed start": {opts: []bochka.Option{bochka.WithCmd("false")}, wantErr: true},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			var helper *bochka.Bochka[*bochka.RedisService]

			t.Run("test using the helper", func(t *testing.T) {
				ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
				defer cancel()

				helper = bochka.NewRedis(t, ctx, append(tt.opts, bochka.WithPort(""))...)
				if err := helper.Start(); (err != nil) != tt.wantErr {
					t.Fatalf("Start() error = %v, wantErr %v", err, tt.wantErr)
				}
			})

			assertRemoved(t, helper.Service().GetContainer(), helper.NetworkName())
		})
	}
}

func Test_CloseIsIdempotent(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()

	neverStarted := bochka.NewRedis(t, ctx)
	started := bochka.NewRedis(t, ctx, bochka.WithPort(""))
	if err := started.Start(); err != nil {
		t.Fatalf("failed to start Redis container: %v", err)
	}

	for range 2 {
		if err := neverStarted.Close(); err != nil {
			t.Errorf("Close() of a never started helper: %v", err)
		}
		if err := started.Close(); err != nil {
			t.Errorf("Close() of a started helper: %v", err)
		}
	}
	assertRemoved(t, started.Service().GetContainer(), started.NetworkName())
}
