package main

import (
	"flag"
	"log"
	"net/http"

	"docindex/internal/console"
	"docindex/internal/schedule"
	"docindex/internal/store"
)

func main() {
	addr := flag.String("addr", ":8080", "listen address")
	data := flag.String("data", "./data", "data directory")
	flag.Parse()

	state := store.NewState(*data)
	if err := store.Reload(state); err != nil {
		log.Printf("reload: %v", err)
	}
	handler := console.NewAPI(state)

	runner := schedule.NewRunner(state, schedule.DefaultOptions())
	runner.Start()
	defer runner.Stop()

	log.Printf("DocIndex listening on %s with data dir %s", *addr, *data)
	if err := http.ListenAndServe(*addr, handler); err != nil {
		log.Fatal(err)
	}
}
