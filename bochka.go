package bochka

import (
	"context"
	"io"
	"sync"
	"testing"
	"time"

	"github.com/testcontainers/testcontainers-go"
)

// ContainerService defines the interface that any container service must implement
type ContainerService interface {
	Start(ctx context.Context) error // Start is not supposed to be used. Use Bochka.Start()
	Close() error
	HostAlias() string
	GetContainer() testcontainers.Container
}

// ContainerConfig holds common configuration for any container
type ContainerConfig struct {
	EnvVars  map[string]string
	Files    map[string]string // container path -> content
	Cmd      []string
	Image    string
	Version  string
	HostPort string
}

// housekeepingTimeout bounds Docker calls that must work after the context
// passed to the constructor has expired.
const housekeepingTimeout = 30 * time.Second

// Bochka is a generic test helper for managing container lifecycles.
type Bochka[T ContainerService] struct {
	Context      context.Context // used by Start only; logs and cleanup must outlive it
	t            testing.TB
	network      *testcontainers.DockerNetwork
	networkOwned bool // true if the network was created by the helper and must be removed on Close
	service      T
	closeMu      sync.Mutex
}

// newBochka builds a helper around the service returned by newService, creating
// a network unless one was supplied, and registers its cleanup with t.
func newBochka[T ContainerService](
	t testing.TB,
	ctx context.Context,
	opts options,
	newService func(*testcontainers.DockerNetwork, ContainerConfig) T,
) *Bochka[T] {
	t.Helper()

	network := opts.network
	networkOwned := false
	if network == nil {
		var err error
		network, err = NewNetwork(ctx)
		if err != nil {
			t.Fatalf("failed to create network: %v", err)
		}
		networkOwned = true
	}

	b := &Bochka[T]{
		t:            t,
		Context:      ctx,
		network:      network,
		networkOwned: networkOwned,
		service: newService(network, ContainerConfig{
			Image:    opts.image,
			Version:  opts.version,
			HostPort: opts.port,
			EnvVars:  opts.extraEnvVars,
			Cmd:      opts.cmd,
			Files:    opts.files,
		}),
	}

	t.Cleanup(func() {
		if err := b.Close(); err != nil {
			t.Logf("failed to clean up %s container: %v", b.service.HostAlias(), err)
		}
	})

	return b
}

// NetworkName returns the name of the Docker network used by the container.
func (b *Bochka[T]) NetworkName() string {
	return b.network.Name
}

// Service returns the underlying container service
func (b *Bochka[T]) Service() T {
	return b.service
}

// Close terminates the container and removes the Docker network if it was
// created by the helper rather than supplied via WithNetwork.
//
// The constructors register Close with t.Cleanup, so calling it is only needed
// to release the resources earlier. It is safe to call more than once.
func (b *Bochka[T]) Close() error {
	b.closeMu.Lock()
	defer b.closeMu.Unlock()

	err := b.service.Close()
	if b.networkOwned && b.network != nil {
		ctx, cancel := context.WithTimeout(context.Background(), housekeepingTimeout)
		defer cancel()

		rmErr := b.network.Remove(ctx)
		if rmErr == nil {
			b.networkOwned = false // nothing left to remove on the next call
		} else if err == nil {
			err = rmErr
		}
	}
	return err
}

// Start starts the container. Whatever a failed start leaves behind is removed
// by the cleanup registered in the constructor.
func (b *Bochka[T]) Start() error {
	return b.Service().Start(b.Context)
}

// PrintLogs writes the container logs to the test output. Failures to fetch
// the logs are logged but do not fail the test.
func (b *Bochka[T]) PrintLogs() {
	ctr := b.service.GetContainer()
	if ctr == nil {
		b.t.Logf("no %s container logs: the container was not created", b.service.HostAlias())
		return
	}

	// Logs are most useful after a failed start, when b.Context has often
	// expired already.
	ctx, cancel := context.WithTimeout(context.Background(), housekeepingTimeout)
	defer cancel()

	logReader, err := ctr.Logs(ctx)
	if err != nil {
		b.t.Logf("failed to get %s container logs: %v", b.service.HostAlias(), err)
		return
	}

	defer func() {
		if err := logReader.Close(); err != nil {
			b.t.Logf("failed to close log reader: %v", err)
		}
	}()

	logs, err := io.ReadAll(logReader)
	if err != nil {
		b.t.Logf("failed to read %s container logs: %v", b.service.HostAlias(), err)
		return
	}

	b.t.Logf("%s container logs:\n%s", b.service.HostAlias(), logs)
}
