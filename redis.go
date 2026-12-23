package bochka

import (
	"context"
	"testing"

	faststrconv "github.com/kaatinga/strconv"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

const (
	redisHostAlias = "redis"
	redisPort      = "6379"
)

var redisExposedPort = mustParsePort(redisPort)

// RedisService implements ContainerService for Redis.
type RedisService struct {
	Container testcontainers.Container
	network   *testcontainers.DockerNetwork
	config    ContainerConfig
	host      string
	port      uint16
}

// Start starts the Redis container and sets up connection details. Returns error on failure.
func (r *RedisService) Start(ctx context.Context) error {
	var err error
	r.Container, r.host, r.port, err = startContainer(ctx, containerSpec{
		config:      r.config,
		network:     r.network,
		alias:       redisHostAlias,
		exposedPort: redisExposedPort,
		waitFor: wait.ForAll(
			wait.ForLog("Ready to accept connections"),
			wait.ForListeningPort(redisExposedPort.String()),
		),
	})

	return err
}

// Close terminates the Redis container. It is safe to call even if the
// container was never started.
func (r *RedisService) Close() error {
	if r.Container == nil {
		return nil
	}
	return r.Container.Terminate(context.Background())
}

// NetworkName returns the name of the Docker network used by the container.
func (r *RedisService) NetworkName() string {
	return r.network.Name
}

// Host returns the host address of the Redis container.
func (r *RedisService) Host() string {
	return r.host
}

// Port returns the mapped port of the Redis container.
func (r *RedisService) Port() uint16 {
	return r.port
}

// HostAlias returns the network alias for the Redis container.
func (r *RedisService) HostAlias() string {
	return redisHostAlias
}

// GetContainer returns the underlying container service.
func (r *RedisService) GetContainer() testcontainers.Container {
	return r.Container
}

// Addr returns host:port for Redis connections.
func (r *RedisService) Addr() string {
	return r.Host() + ":" + faststrconv.Uint162String(r.Port())
}

// NewRedis creates a new Redis test helper.
func NewRedis(t *testing.T, ctx context.Context, settings ...Option) *Bochka[*RedisService] {
	opts := options{
		image:   "redis",
		version: "7-alpine",
		port:    "6380",
	}

	opts.applyOptions(settings)

	net := opts.network
	networkOwned := false
	if net == nil {
		var err error
		net, err = NewNetwork(ctx)
		if err != nil {
			t.Fatalf("failed to create network: %v", err)
		}
		networkOwned = true
	}

	service := &RedisService{
		network: net,
		config: ContainerConfig{
			Image:    opts.image,
			Version:  opts.version,
			HostPort: opts.port,
			EnvVars:  opts.extraEnvVars,
			Cmd:      opts.cmd,
			Files:    opts.files,
		},
	}

	b := &Bochka[*RedisService]{
		t:            t,
		Context:      ctx,
		network:      net,
		networkOwned: networkOwned,
		service:      service,
	}

	return b
}
