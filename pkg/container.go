package pkg

import (
	"fmt"

	"github.com/opencontainers/runtime-spec/specs-go"
	"github.com/thanhpk/randstr"
	"go.podman.io/common/libnetwork/types"
	"go.podman.io/podman/v6/pkg/bindings/containers"
	"go.podman.io/podman/v6/pkg/bindings/images"
	"go.podman.io/podman/v6/pkg/specgen"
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

var Containers map[string]*Container = make(map[string]*Container)

func GetContainer(id string) (*Container, error) {
	container := Containers[id]
	if container == nil {
		return nil, fmt.Errorf("container not found")
	}
	return container, nil
}

func AddContainer(container *Container) {
	Containers[container.Id] = container
}

func GenerateId() string {
	return randstr.Hex(8)
}

// Container methods:

func (container *Container) PullImage() error {
	conn := TryConnection()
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

func (container *Container) AddRandomPortBinding() {
	container.PortBindings = append(container.PortBindings, GetAllocatablePort())
}

func (container *Container) AddPortBinding(port uint16) error {
	if !IsPortAllocatable(port) {
		return fmt.Errorf("port %d is not allocatable", port)
	}
	container.PortBindings = append(container.PortBindings, port)
	return nil
}

func (container *Container) CreatePod() error {
	err := container.PullImage()
	if err != nil {
		return err
	}

	conn := TryConnection()

	containerSpec := container.CreateContainerSpec()
	createResult, err := containers.CreateWithSpec(conn, containerSpec, nil)
	if err != nil {
		return err
	}

	container.PodmanId = createResult.ID

	return nil
}

func (container *Container) Start() error {
	conn := TryConnection()
	return containers.Start(conn, container.PodmanId, nil)
}
