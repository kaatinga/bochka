package bochka

import (
	"context"
	"strings"

	faststrconv "github.com/kaatinga/strconv"
	"github.com/moby/moby/api/types/container"
	"github.com/moby/moby/api/types/network"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

// containerSpec describes a service container: the user-supplied configuration
// plus everything that is specific to the service.
type containerSpec struct {
	waitFor     wait.Strategy
	network     *testcontainers.DockerNetwork
	config      ContainerConfig
	alias       string
	exposedPort network.Port
}

// request translates the spec into a testcontainers request.
func (s containerSpec) request() testcontainers.ContainerRequest {
	return testcontainers.ContainerRequest{
		Image:        s.config.Image + ":" + s.config.Version,
		Cmd:          s.config.Cmd,
		ExposedPorts: []string{s.exposedPort.String()},
		Env:          s.config.EnvVars,
		Files:        containerFiles(s.config.Files),
		WaitingFor:   s.waitFor,
		Networks:     []string{s.network.Name},
		NetworkAliases: map[string][]string{
			s.network.Name: {s.alias},
		},
		HostConfigModifier: func(hostConfig *container.HostConfig) {
			// No AutoRemove: it races with Terminate ("removal already in
			// progress"); the reaper cleans up if the test crashes.
			hostConfig.PortBindings = network.PortMap{
				s.exposedPort: {{HostIP: AnyIP, HostPort: s.config.HostPort}},
			}
		},
	}
}

// startContainer starts the container and resolves its host and mapped port.
// The returned container may be non-nil even on error, in which case the caller
// is responsible for terminating it.
func startContainer(ctx context.Context, spec containerSpec) (testcontainers.Container, string, uint16, error) {
	ctr, err := testcontainers.GenericContainer(
		ctx,
		testcontainers.GenericContainerRequest{
			ContainerRequest: spec.request(),
			Started:          true,
		})
	if err != nil {
		return ctr, "", 0, err
	}

	host, err := ctr.Host(ctx)
	if err != nil {
		return ctr, "", 0, err
	}

	mappedPort, err := ctr.MappedPort(ctx, spec.exposedPort.String())
	if err != nil {
		return ctr, "", 0, err
	}

	port, err := faststrconv.GetUint16(mappedPort.Port())
	if err != nil {
		return ctr, "", 0, err
	}

	return ctr, host, port, nil
}

func containerFiles(files map[string]string) []testcontainers.ContainerFile {
	if len(files) == 0 {
		return nil
	}
	out := make([]testcontainers.ContainerFile, 0, len(files))
	for path, content := range files {
		out = append(out, testcontainers.ContainerFile{
			Reader:            strings.NewReader(content),
			ContainerFilePath: path,
			FileMode:          0o644,
		})
	}
	return out
}
