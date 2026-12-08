package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Health struct {
	Status string `json:"status"`
}

type Payload struct{
	Name string `json:"name"`
}

type Event struct {
	Type string `json:"type"`
	Payload json.RawMessage `json:"payload"`
}

type Endpoint struct {
	Url string `json:"url"`
	Event string `json:"event"`
}


var failedToEndoceErr error = errors.New("Failed to encode results.")


const maxBytes = 1 << 20


func RegisterHealthEndpoint() {
	http.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		err := json.NewEncoder(w).Encode(Health{Status: "Ok"})
		
		if err != nil {
			http.Error(w, failedToEndoceErr.Error(), 500)
			return
		}
	})
}

func RegisterEventEndpoint(pool *pgxpool.Pool) {
	http.HandleFunc("POST /events", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		r.Body = http.MaxBytesReader(w, r.Body, maxBytes)

		var event Event

		body, err := io.ReadAll(r.Body)

		if err != nil {
			var maxBytesErr *http.MaxBytesError

			if errors.As(err, &maxBytesErr) {
				http.Error(w, "Request body too large.", 400)
				return
			}

			http.Error(w, "Failed to read request body.", 500)
			return 
		}

		err = json.Unmarshal(body, &event)

		if err != nil {
			http.Error(w, "Invalid json.", 400)
			return
		}

		err = ValidateEventInput(&event)

		if err != nil {
			http.Error(w, err.Error(), 400)
			return
		}

		dbCtx, cancel := context.WithTimeout(r.Context(), 10 * time.Second)

		defer cancel()

		err = CreateEventDB(pool, dbCtx, &event)

		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}

		err = json.NewEncoder(w).Encode(event)

		if err != nil {
			http.Error(w, failedToEndoceErr.Error(), 500)
			return
		}
	})
}


func RegisterUrlEndpoint(pool * pgxpool.Pool) {
	http.HandleFunc("POST /endpoints", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		var endpoint Endpoint

		r.Body = http.MaxBytesReader(w, r.Body, maxBytes)

		body, err := io.ReadAll(r.Body)

		if err != nil {
			var maxBytesErr *http.MaxBytesError

			if errors.As(err, &maxBytesErr) {
				http.Error(w, "Reqest body too large.", 400)
				return
			}

			http.Error(w, "Failed to read the requet body.", 500)
			return
		}

		err = json.Unmarshal(body, &endpoint)

		if err != nil {
			http.Error(w, "Invalid json.", 400)
			return 
		}

		err = ValidateEndpointInput(&endpoint)

		if err != nil {
			http.Error(w, err.Error(), 400)
			return
		}

		dbCtx, cancel := context.WithTimeout(r.Context(), 10 * time.Second)

		defer cancel()

		err = CreateEndpointDB(pool, dbCtx, &endpoint)

		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}

		err = json.NewEncoder(w).Encode(endpoint)

		if err != nil {
			http.Error(w, failedToEndoceErr.Error(), 500)
			return
		}
	})
}

func ValidateEndpointInput(endpoint *Endpoint) error {
	if _, err := url.ParseRequestURI(endpoint.Url); err != nil {
		return errors.New("Invalid url.")
	} 

	trimmedEvent := strings.TrimSpace(endpoint.Event)

	if trimmedEvent == "" || len(trimmedEvent) == 0 {
		return errors.New("Invalid event.")
	}

	return nil
}

func ValidateEventInput(event *Event ) error {

	var payload map[string]json.RawMessage

	trimmedEventType := strings.TrimSpace(event.Type)

	if trimmedEventType == "" || len(trimmedEventType) == 0 {
		return errors.New("Invalid event type.")
	}

	if len(trimmedEventType) > 100 {
		return errors.New("Invalid event type length.")
	}

	if err := json.Unmarshal(event.Payload, &payload); err != nil {
		return errors.New("payload must be a JSON object")
	}

	if payload == nil {
		return errors.New("payload is required and cannot be null")
	}

	return nil
}

func CreateEndpointDB(pool *pgxpool.Pool, dbCtx context.Context, endpoint *Endpoint) error {
	tx, dbErr := pool.Begin(dbCtx)

	defer tx.Rollback(dbCtx)

	if dbErr != nil {
		return errors.New("Failed to register new endpoint.")
	}

	var endpointId string
		
	q1Err := tx.QueryRow(dbCtx, `insert into endpoints (url, enabled) values($1, $2) returning id;`, endpoint.Url, true).Scan(&endpointId)


	if q1Err != nil {
		tx.Rollback(dbCtx)
		return errors.New("Failed to register new endpoint.")
	}

	_, q2Err := tx.Exec(dbCtx, `insert into endpoint_subscriptions (endpoint_id, event) values ($1, $2);`, endpointId, endpoint.Event)


	if q2Err != nil {
		tx.Rollback(dbCtx)
		return errors.New("Failed to register new endpoint.")
	}

	commitErr := tx.Commit(dbCtx)

	if commitErr != nil {
		tx.Rollback(dbCtx)	
		return errors.New("Failed to register new endpoint.")
	}

	return nil
}

func CreateEventDB(pool *pgxpool.Pool, dbCtx context.Context, event *Event) error {
	sqlText := "insert into events (type, payload) values ($1, $2);"

	_, dbErr := pool.Exec(dbCtx, sqlText, event.Type, event.Payload)

	if dbErr != nil {
		return errors.New("Failed to create event.")
	}

	return nil
}