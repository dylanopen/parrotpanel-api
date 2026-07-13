package main

import "net/http"
import "panel.dylancode.dev/route"

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /container/create", route.HandleContainerCreate)
	err := http.ListenAndServe(":3090", mux)
	if err != nil {
		panic(err)
	}
}
