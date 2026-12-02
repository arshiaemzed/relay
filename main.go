package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"
)

type Health struct {
	Status string `json:"status"`
}

type Event struct {
	Type string `json:"type"`
	Payload json.RawMessage `json:"payload"`
}


type OrderPayLoad struct {
	OrderId string `json:"order_id"`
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

		if err != nil {
			http.Error(w, "Invalid json", http.StatusBadRequest)
			return
		}
		
		eventTypeErr := assertEventType(event.Type)

		if eventTypeErr != nil {
			http.Error(w, eventTypeErr.Error(), http.StatusBadRequest)
			return
		}


		payloadErr := assertPayload(event.Payload)


		if payloadErr != nil {
			http.Error(w, payloadErr.Error(), http.StatusBadRequest)
			return
		}

		w.WriteHeader(202)

		fmt.Fprintf(w, "Successfully created a order worker")
	})
	
	log.Fatal(server.ListenAndServe())
}


func assertEventType(eventType string) error {
	if eventType != "order.created" || strings.TrimSpace(eventType) == ""  {
		return fmt.Errorf("Invalid event type")
	}

	return nil
}



func assertPayload(payload json.RawMessage) error {

	var order OrderPayLoad

	err := json.Unmarshal(payload, &order)


	if err != nil {
		return errors.New("Invalid payload.")
	}	


	if len(payload) == 0 {
		return errors.New("payload is required")
	}


	if bytes.Equal(bytes.TrimSpace(payload), []byte("null")) {
		return errors.New("payload cannot be null")
	}	

	return nil
}
