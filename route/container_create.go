package route

import (
	"encoding/json"
	"fmt"
	"net/http"

	"panel.dylancode.dev/pkg"
)

type HandleContainerCreateRequest struct {
	Container pkg.ContainerRequest
}

func HandleContainerCreate(w http.ResponseWriter, r *http.Request) {
	var req HandleContainerCreateRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		fmt.Println("Error handling /container/create while decoding request:", err)
		return
	}

	cont := req.Container.Process()

	err = cont.CreatePod()
	if err != nil {
		http.Error(w, "Failed to create the container. More details have been logged on the server.", http.StatusInternalServerError)
		fmt.Println("Error handling /container/create while creating pod:", err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	pkg.AddContainer(&cont)

	err = json.NewEncoder(w).Encode(cont)
	if err != nil {
		fmt.Println("Error handling /container/create while encoding response:", err)
		http.Error(w, "Error handling /container/create while encoding response. More details have been logged on the server.", http.StatusInternalServerError)
		return
	}
}
