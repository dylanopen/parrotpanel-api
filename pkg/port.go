package pkg

import (
	"math/rand/v2"
)

func GetAllocatablePort() uint16 {
	newPort := uint16(rand.IntN(int(Config.Port.Maximum-Config.Port.Minimum)) + int(Config.Port.Minimum))
	for _, cont := range Containers {
		for _, portBinding := range cont.PortBindings {
			if newPort == portBinding {
				return GetAllocatablePort()
			}
		}
	}
	return newPort
}
