package pkg

import (
	"math/rand/v2"

	"panel.dylancode.dev/config"
)

func IsPortAllocatable(port uint16) bool {
	for _, cont := range Containers {
		for _, portBinding := range cont.PortBindings {
			if port == portBinding {
				return false
			}
		}
	}
	return true
}

func GetAllocatablePort() uint16 {
	newPort := uint16(rand.IntN(int(config.Config.Port.Maximum-config.Config.Port.Minimum)) + int(config.Config.Port.Minimum))
	if IsPortAllocatable(newPort) {
		return newPort
	}
	return GetAllocatablePort()
}
