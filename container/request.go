package container

type ContainerRequest struct {
	Name                    string
	MemoryLimitBytes        int64
	ImagePath               string
	RestartOnExitEnabled    bool
	RestartOnExitMaxRetries int32
	StartupCommand          string
}

func (req ContainerRequest) Process() Container {
	return Container{
		Id:                      GenerateId(),
		Name:                    req.Name,
		MemoryLimitBytes:        req.MemoryLimitBytes,
		ImagePath:               req.ImagePath,
		RestartOnExitEnabled:    req.RestartOnExitEnabled,
		RestartOnExitMaxRetries: req.RestartOnExitMaxRetries,
		StartupCommand:          req.StartupCommand,
		PortBindings:            []uint16{},
	}
}
