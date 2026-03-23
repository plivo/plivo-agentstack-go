// Callback Server -- Receives async HTTP callbacks from Plivo.
//
// Handles hangup, recording, and ring post-call events.
// Shared by all modes (managed, text, audio).
//
// Usage:
//
//	go run ./examples/callback_server
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

func main() {
	http.HandleFunc("/callbacks/hangup", func(w http.ResponseWriter, r *http.Request) {
		var body map[string]interface{}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		fmt.Printf("[callback] Hangup: call_uuid=%v duration=%vs cause=%v\n",
			body["call_uuid"], body["duration"], body["hangup_cause"])
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"status":"ok"}`)
	})

	http.HandleFunc("/callbacks/recording", func(w http.ResponseWriter, r *http.Request) {
		var body map[string]interface{}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		fmt.Printf("[callback] Recording ready: %v\n", body["recording_url"])
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"status":"ok"}`)
	})

	http.HandleFunc("/callbacks/ring", func(w http.ResponseWriter, r *http.Request) {
		var body map[string]interface{}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		fmt.Printf("[callback] Ring: call_uuid=%v direction=%v from=%v to=%v\n",
			body["call_uuid"], body["direction"], body["from"], body["to"])
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"status":"ok"}`)
	})

	log.Printf("Callback server listening on :9001")
	if err := http.ListenAndServe(":9001", nil); err != nil {
		log.Fatal(err)
	}
}
