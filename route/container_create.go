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
		fmt.Println("Error handling /container/create:", err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	newContainer := req.Container.Process()
	err = json.NewEncoder(w).Encode(newContainer)
	if err != nil {
		http.Error(w, err.Error()+": please contact the API administrator.", http.StatusInternalServerError)
		fmt.Println("Error handling /container/create:", err)
		return
	}
}
