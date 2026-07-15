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

func (container *Container) CreatePod() error {
	err := container.PullImage()
	if err != nil {
		return err
	}

	conn := podman.TryConnection()

	continerSpec := specgen.NewSpecGenerator(container.ImagePath, false)
	continerSpec.Name = container.Id
	continerSpec.ResourceLimits = &specs.LinuxResources{
		Memory: &specs.LinuxMemory{
			Limit: &container.MemoryLimitBytes,
		},
	}
	continerSpec.Command = []string{"/bin/sh", "-c", container.StartupCommand}
	continerSpec.PortMappings = []types.PortMapping{}
	for _, port := range container.PortBindings {
		continerSpec.PortMappings = append(continerSpec.PortMappings, types.PortMapping{
			HostPort:      port,
			ContainerPort: port,
		})
	}
	if container.RestartOnExitEnabled {
		continerSpec.RestartPolicy = "on-failure"
	} else {
		continerSpec.RestartPolicy = "no"
	}
	continerSpec.RestartRetries = &container.RestartOnExitMaxRetries

	createResult, err := containers.CreateWithSpec(conn, continerSpec, nil)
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
