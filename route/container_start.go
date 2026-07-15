package route

import (
	"encoding/json"
	"fmt"
	"net/http"

	"panel.dylancode.dev/pkg"
)

type HandleContainerStartRequest struct {
	ContainerId string
}

func HandleContainerStart(w http.ResponseWriter, r *http.Request) {
	var req HandleContainerStartRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		fmt.Println("Error handling /container/start while decoding request:", err)
		return
	}

	cont, err := pkg.GetContainer(req.ContainerId)
	if err != nil {
		http.Error(w, "Container not found", http.StatusNotFound)
		return
	}

	err = cont.Start()
	if err != nil {
		http.Error(w, "Failed to start the container. More details have been logged on the server.", http.StatusInternalServerError)
		fmt.Println("Error handling /container/start while starting pod:", err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	err = json.NewEncoder(w).Encode(cont)
	if err != nil {
		fmt.Println("Error handling /container/start while encoding response:", err)
		http.Error(w, "Error handling /container/start while encoding response. More details have been logged on the server.", http.StatusInternalServerError)
		return
	}
}
