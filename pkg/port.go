package pkg

import (
	"math/rand/v2"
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
	newPort := uint16(rand.IntN(int(Config.Port.Maximum-Config.Port.Minimum)) + int(Config.Port.Minimum))
	if IsPortAllocatable(newPort) {
		return newPort
	}
	return GetAllocatablePort()
}
