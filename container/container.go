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

func (container *Container) PullImage() error {
	conn := podman.TryConnection()
	_, err := images.Pull(conn, container.ImagePath, nil)
	if err != nil {
		return err
	}
	return nil
}

func (container *Container) CreateContainerSpec() *specgen.SpecGenerator {
	containerSpec := specgen.NewSpecGenerator(container.ImagePath, false)
	containerSpec.Name = container.Id
	containerSpec.ResourceLimits = &specs.LinuxResources{
		Memory: &specs.LinuxMemory{
			Limit: &container.MemoryLimitBytes,
		},
	}
	containerSpec.Command = []string{"/bin/sh", "-c", container.StartupCommand}
	containerSpec.PortMappings = []types.PortMapping{}
	for _, port := range container.PortBindings {
		containerSpec.PortMappings = append(containerSpec.PortMappings, types.PortMapping{
			HostPort:      port,
			ContainerPort: port,
		})
	}
	if container.RestartOnExitEnabled {
		containerSpec.RestartPolicy = "on-failure"
	} else {
		containerSpec.RestartPolicy = "no"
	}
	containerSpec.RestartRetries = &container.RestartOnExitMaxRetries

	return containerSpec
}

func (container *Container) CreatePod() error {
	err := container.PullImage()
	if err != nil {
		return err
	}

	conn := podman.TryConnection()

	containerSpec := container.CreateContainerSpec()
	createResult, err := containers.CreateWithSpec(conn, containerSpec, nil)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	container.PodmanId = createResult.ID

	return nil
}

func GenerateId() string {
	return randstr.Hex(8)
}
