package bochka

import (
	"context"
	"testing"
	"time"

	faststrconv "github.com/kaatinga/strconv"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

const (
	natsHostAlias = "nats"
	natsPort      = "4222"
)

var natsExposedPort = mustParsePort(natsPort)

// NatsService implements ContainerService for NATS
type NatsService struct {
	Container testcontainers.Container
	network   *testcontainers.DockerNetwork
	config    ContainerConfig
	host      string
	port      uint16
}

// Start starts the NATS container and sets up connection details. Returns error on failure.
func (n *NatsService) Start(ctx context.Context) error {
	config := n.config
	if len(config.Cmd) == 0 {
		config.Cmd = []string{"nats-server", "-js"}
	}

	var err error
	n.Container, n.host, n.port, err = startContainer(ctx, containerSpec{
		config:      config,
		network:     n.network,
		alias:       natsHostAlias,
		exposedPort: natsExposedPort,
		waitFor: wait.ForAll(
			wait.ForLog("Server is ready").WithStartupTimeout(30*time.Second),
			wait.ForListeningPort(natsExposedPort.String()),
		),
	})

	return err
}

// Close terminates the NATS container. It is safe to call even if the
// container was never started.
func (n *NatsService) Close() error {
	if n.Container == nil {
		return nil
	}
	return n.Container.Terminate(context.Background())
}

// NetworkName returns the name of the Docker network used by the container.
func (n *NatsService) NetworkName() string {
	return n.network.Name
}

// Host returns the host address of the NATS container.
func (n *NatsService) Host() string {
	return n.host
}

// Port returns the mapped port of the NATS container.
func (n *NatsService) Port() uint16 {
	return n.port
}

// HostAlias returns the network alias for the NATS container.
func (n *NatsService) HostAlias() string {
	return natsHostAlias
}

// Addr returns host:port for NATS client connections.
func (n *NatsService) Addr() string {
	return n.host + ":" + faststrconv.Uint162String(n.port)
}

// GetContainer returns the underlying container service
func (n *NatsService) GetContainer() testcontainers.Container {
	return n.Container
}

// NewNats creates a new NATS test helper.
func NewNats(t *testing.T, ctx context.Context, settings ...Option) *Bochka[*NatsService] {
	opts := options{
		// default settings
		image:   "docker.io/library/nats",
		version: "2-alpine",
		// not the standard 4222 to avoid clashing with a locally running NATS
		port: "14222",
	}

	opts.applyOptions(settings)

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

	service := &NatsService{
		network: network,
		config: ContainerConfig{
			Image:    opts.image,
			Version:  opts.version,
			HostPort: opts.port,
			EnvVars:  opts.extraEnvVars,
			Cmd:      opts.cmd,
			Files:    opts.files,
		},
	}

	bochka := &Bochka[*NatsService]{
		t:            t,
		Context:      ctx,
		network:      network,
		networkOwned: networkOwned,
		service:      service,
	}

	return bochka
}
