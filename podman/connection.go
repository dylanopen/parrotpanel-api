package podman

import (
	"context"
	"os"

	"go.podman.io/podman/v6/pkg/bindings"
)

func TryConnection() context.Context {
	sock_dir := os.Getenv("XDG_RUNTIME_DIR")
	socket := "unix:" + sock_dir + "/podman/podman.sock"
	context, err := bindings.NewConnection(context.Background(), socket)
	if err != nil {
		panic("Error creating connection to podman: " + err.Error())
	}
	return context
}
