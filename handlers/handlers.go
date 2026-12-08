package handlers

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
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

func RegisterHealthEndpoint() {
	http.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		w.WriteHeader(200)
		json.NewEncoder(w).Encode(Health{Status: "Ok"})
	})
}


func RegisterEventEndpoint(pool *pgxpool.Pool) {
	http.HandleFunc("POST /events", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "applicaton/json")

		var event Event

		err := json.NewDecoder(r.Body).Decode(&event)

		dbCtx, cancel := context.WithTimeout(context.Background(), 10 * time.Second)

		defer cancel()

		if err != nil {
			cancel()
			http.Error(w, "Invalid json.", 400)
			return
		}

		var data map[string]any 

		err = json.Unmarshal(event.Payload, &data)

		if err != nil {
			cancel()
			http.Error(w, "Invalid payload.", 400)
			return
		}

		sqlText := "insert into events (type, payload) values ($1, $2);"

		_, dbErr := pool.Exec(dbCtx, sqlText, event.Type, event.Payload)

		if dbErr != nil {
			cancel()
			http.Error(w, "Failed to create event.", 500)
			return
		}

		w.WriteHeader(201)

		json.NewEncoder(w).Encode(event)

	})
}


func RegisterUrlEndpoint(pool * pgxpool.Pool) {
	http.HandleFunc("POST /endpoints", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "applicaton/json")

		var endpoint Endpoint

		decoder := json.NewDecoder(r.Body)

		err := decoder.Decode(&endpoint)

		if err != nil {
			http.Error(w, err.Error(), 400)
			return
		}

		var extra any

		err = decoder.Decode(&extra)

		if err != io.EOF {
			http.Error(w, "Invalid json.", 40)
			return
		}

		dbCtx, cancel := context.WithTimeout(r.Context(), 10 * time.Second)

		defer cancel()

		tx, dbErr := pool.Begin(dbCtx)

		if dbErr != nil {
			http.Error(w, "Failed to register new endpoint.", 500)
			return
		}

		var endpointId string
		
		q1Err := tx.QueryRow(dbCtx, `insert into endpoints (url, enabled) values($1, $2) returning id;`, endpoint.Url, true).Scan(&endpointId)
		
		if q1Err != nil {
			tx.Rollback(dbCtx)
			http.Error(w, "Failed to register new endpoint.", 500)
			return
		}

		_, q2Err := tx.Exec(dbCtx, `insert into endpoint_subscriptions (endpoint_id, event) values ($1, $2);`, endpointId, endpoint.Event)


		if q2Err != nil {
			tx.Rollback(dbCtx)
			http.Error(w, "Failed to register new endpoint.", 500)
			return
		}

		commitErr := tx.Commit(dbCtx)

		if commitErr != nil {
			tx.Rollback(dbCtx)	
			http.Error(w, "Failed to register new endpoint.", 500)
			return
		}


		w.WriteHeader(201)

		json.NewEncoder(w).Encode(endpoint)

	})
}





