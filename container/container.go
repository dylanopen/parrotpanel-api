package container

import "github.com/thanhpk/randstr"

type Container struct {
	Id                      string
	Name                    string
	MemoryLimitBytes        int64
	ImagePath               string
	RestartOnExitEnabled    bool
	RestartOnExitMaxRetries int32
	StartupCommand          string
	PortBindings            []uint16
}

func GenerateId() string {
	return randstr.Hex(8)
}
