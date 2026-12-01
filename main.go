package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

type Health struct {
	Status string `json:"status"`
}

type Event struct {
	Type string `json:"type"`
	Payload Payload `json:"payload"`
}

type Payload struct {
	OrderId int `json:"order_id"` 
	Amount int `json:"amount"`
}


func main() {
	server := &http.Server{
		Addr: ":5000",
	}

	http.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		response := Health{Status: "ok"}

		err := json.NewEncoder(w).Encode(response)

		if err != nil {
			log.Printf("failed to encode health response: %v", err)
		}

	})

	http.HandleFunc("POST /events", func(w http.ResponseWriter, r *http.Request) {
		var event Event
		err := json.NewDecoder(r.Body).Decode(&event)


		if event.Type != "order.created" {
			http.Error(w, "Invalid event type !", http.StatusBadRequest)
			return
		}


		if err != nil {
			http.Error(w, "Invalid JSON", http.StatusBadRequest)
			return
		}

		fmt.Printf("Received Event: %+v\n", event)

		w.WriteHeader(202)
	})
	
	log.Fatal(server.ListenAndServe())
}