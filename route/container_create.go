package route

import (
	"encoding/json"
	"fmt"
	"net/http"

	"panel.dylancode.dev/container"
)

type HandleContainerRequest struct {
	Container container.ContainerRequest
}

func HandleContainerCreate(w http.ResponseWriter, r *http.Request) {
	var req HandleContainerRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		fmt.Println("Error handling /container/create while decoding request:", err)
		return
	}

	newContainer := req.Container.Process()

	// 1. Perform the infrastructure creation FIRST
	err = newContainer.CreatePod()
	if err != nil {
		http.Error(w, "Failed to create the container. More details have been logged to stderr.", http.StatusInternalServerError)
		fmt.Println("Error handling /container/create while creating pod:", err)
		return
	}

	// 2. Only write success headers and body if CreatePod succeeded
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	err = json.NewEncoder(w).Encode(newContainer)
	if err != nil {
		fmt.Println("Error handling /container/create while encoding response:", err)
		return
	}
}
