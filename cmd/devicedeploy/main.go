// Command devicedeploy runs the DeviceDeploy config rollout service.
package main

import (
	"flag"
	"log"
	"net/http"

	"devicedeploy/internal/console"
	"devicedeploy/internal/fleet"
	"devicedeploy/internal/store"
)

func main() {
	addr := flag.String("addr", ":8080", "listen address")
	dataDir := flag.String("data", "data", "data directory")
	flag.Parse()

	state := store.NewState(*dataDir)
	if err := state.Load(); err != nil {
		log.Fatalf("load state: %v", err)
	}
	if len(state.Groups()) == 0 {
		fleet.CreateGroup(state, "gateway")
		fleet.CreateGroup(state, "edge-box")
	}
	if len(state.Regions()) == 0 {
		fleet.CreateRegion(state, "cn-east", true)
		fleet.CreateRegion(state, "cn-south", true)
	}
	api := console.NewAPI(state)

	log.Printf("DeviceDeploy listening on %s (data: %s)", *addr, *dataDir)
	if err := http.ListenAndServe(*addr, api.Router()); err != nil {
		log.Fatal(err)
	}
}
