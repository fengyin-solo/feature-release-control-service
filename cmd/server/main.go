package main

import (
	"encoding/json"
	"log"
	"net/http"

	"featureflag/internal/model"
	"featureflag/internal/service"
	"featureflag/internal/store"
)

func main() {
	registry := store.NewRegistry()
	registry.Put(model.SnapshotFlag{Key: "welcome-banner", Enabled: true})
	snapshots := service.NewSnapshotService(registry)
	http.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("ok")) })
	http.HandleFunc("/flags", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(snapshots.EnabledKeys())
	})
	log.Fatal(http.ListenAndServe(":8080", nil))
}
