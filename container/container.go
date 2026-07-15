package container

import (
	"fmt"
	"os"

	"github.com/opencontainers/runtime-spec/specs-go"
	"github.com/thanhpk/randstr"
	"go.podman.io/common/libnetwork/types"
	"go.podman.io/podman/v6/pkg/bindings/containers"
	"go.podman.io/podman/v6/pkg/bindings/images"
	"go.podman.io/podman/v6/pkg/specgen"
	"panel.dylancode.dev/podman"
)

type Container struct {
	Id                      string
	Name                    string
	MemoryLimitBytes        int64
	ImagePath               string
	RestartOnExitEnabled    bool
	RestartOnExitMaxRetries uint
	StartupCommand          string
	PortBindings            []uint16
	PodmanId                string
}

func (container *Container) CreatePod() error {
	conn := podman.TryConnection()

	_, err := images.Pull(conn, container.ImagePath, nil)
	if err != nil {
		return err
	}

	s := specgen.NewSpecGenerator(container.ImagePath, false)
	s.Name = container.Id
	s.ResourceLimits = &specs.LinuxResources{
		Memory: &specs.LinuxMemory{
			Limit: &container.MemoryLimitBytes,
		},
	}
	s.Command = []string{"/bin/sh", "-c", container.StartupCommand}
	s.PortMappings = []types.PortMapping{}
	for _, port := range container.PortBindings {
		s.PortMappings = append(s.PortMappings, types.PortMapping{
			HostPort:      port,
			ContainerPort: port,
		})
	}
	if container.RestartOnExitEnabled {
		s.RestartPolicy = "on-failure"
	} else {
		s.RestartPolicy = "no"
	}
	s.RestartRetries = &container.RestartOnExitMaxRetries

	r, err := containers.CreateWithSpec(conn, s, nil)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	container.PodmanId = r.ID

	return nil
}

func GenerateId() string {
	return randstr.Hex(8)
}
