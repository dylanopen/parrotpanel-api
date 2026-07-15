package main

import (
	"log"
	"net/http"
	"strconv"

	"panel.dylancode.dev/pkg"
)
import "panel.dylancode.dev/route"

func main() {
	pkg.Config = pkg.LoadConfig()

	log.Println("Starting the ParrotPanel API on localhost, port " + strconv.Itoa(int(pkg.Config.Port.Api)) + "...")
	mux := http.NewServeMux()

	mux.HandleFunc("POST /container/create", route.HandleContainerCreate)

	err := http.ListenAndServe(":"+strconv.Itoa(int(pkg.Config.Port.Api)), mux)
	if err != nil {
		panic(err)
	}
}
