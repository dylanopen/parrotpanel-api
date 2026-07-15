package main

import (
	"log"
	"net/http"
	"strconv"

	"panel.dylancode.dev/config"
)
import "panel.dylancode.dev/route"

func main() {
	config.Config = config.LoadConfig()

	log.Println("Starting the ParrotPanel API on localhost, port " + strconv.Itoa(int(config.Config.Port.Api)) + "...")
	mux := http.NewServeMux()

	mux.HandleFunc("POST /container/create", route.HandleContainerCreate)
	mux.HandleFunc("POST /container/start", route.HandleContainerStart)

	err := http.ListenAndServe(":"+strconv.Itoa(int(config.Config.Port.Api)), mux)
	if err != nil {
		panic(err)
	}
}
