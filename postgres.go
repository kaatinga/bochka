package bochka

import (
	"context"
	"maps"
	"testing"

	faststrconv "github.com/kaatinga/strconv"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

const (
	postgresLogin     = "test"
	postgresPassword  = "12345"
	postgresDBName    = "testdb"
	postgresHostAlias = "postgres"
	postgresPort      = "5432"
)

var postgresExposedPort = mustParsePort(postgresPort)

// PostgresService implements ContainerService for PostgreSQL
type PostgresService struct {
	Container testcontainers.Container
	network   *testcontainers.DockerNetwork
	config    ContainerConfig
	host      string
	port      uint16
}

// Start starts the PostgreSQL container and sets up connection details. Returns error on failure.
func (p *PostgresService) Start(ctx context.Context) error {
	config := p.config
	config.EnvVars = map[string]string{
		"POSTGRES_DB":       postgresDBName,
		"POSTGRES_USER":     postgresLogin,
		"POSTGRES_PASSWORD": postgresPassword,
	}
	maps.Copy(config.EnvVars, p.config.EnvVars)

	var err error
	p.Container, p.host, p.port, err = startContainer(ctx, containerSpec{
		config:      config,
		network:     p.network,
		alias:       postgresHostAlias,
		exposedPort: postgresExposedPort,
		waitFor: wait.ForAll(
			// Postgres emits this line twice: once from the temporary server
			// started by initdb and once from the real one.
			wait.ForLog("database system is ready to accept connections").WithOccurrence(2),
			wait.ForListeningPort(postgresExposedPort.String()),
		),
	})

	return err
}

// Close terminates the PostgreSQL container. It is safe to call even if the
// container was never started.
func (p *PostgresService) Close() error {
	if p.Container == nil {
		return nil
	}
	return p.Container.Terminate(context.Background())
}

// NetworkName returns the name of the Docker network used by the container.
func (p *PostgresService) NetworkName() string {
	return p.network.Name
}

// Host returns the host address of the PostgreSQL container.
func (p *PostgresService) Host() string {
	return p.host
}

// Port returns the mapped port of the PostgreSQL container.
func (p *PostgresService) Port() uint16 {
	return p.port
}

// HostAlias returns the network alias for the PostgreSQL container.
func (p *PostgresService) HostAlias() string {
	return postgresHostAlias
}

// User returns the username for the PostgreSQL instance.
func (p *PostgresService) User() string {
	return postgresLogin
}

// Password returns the password for the PostgreSQL instance.
func (p *PostgresService) Password() string {
	return postgresPassword
}

// DBName returns the database name for the PostgreSQL instance.
func (p *PostgresService) DBName() string {
	return postgresDBName
}

// GetContainer returns the underlying container service
func (p *PostgresService) GetContainer() testcontainers.Container {
	return p.Container
}

// DSN returns a connection string for the PostgreSQL instance.
func (p *PostgresService) DSN() string {
	return "postgres://" + p.User() + ":" + p.Password() + "@" + p.Host() + ":" + faststrconv.Uint162String(p.Port()) + "/" + p.DBName() + "?sslmode=disable"
}

// NewPostgres creates a new PostgreSQL test helper.
func NewPostgres(t *testing.T, ctx context.Context, settings ...Option) *Bochka[*PostgresService] {
	opts := options{
		// default settings
		image:   "postgres",
		version: "17.5",
		port:    "5433",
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

	service := &PostgresService{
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

	bochka := &Bochka[*PostgresService]{
		t:            t,
		Context:      ctx,
		network:      network,
		networkOwned: networkOwned,
		service:      service,
	}

	return bochka
}
