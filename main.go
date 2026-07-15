package main

import (
	"log"
	"net/http"
)
import "panel.dylancode.dev/route"

func main() {
	log.Println("Starting the ParrotPanel API on localhost, port 3090...")

	mux := http.NewServeMux()

	mux.HandleFunc("POST /container/create", route.HandleContainerCreate)

	err := http.ListenAndServe(":3090", mux)
	if err != nil {
		panic(err)
	}
}
