package workers

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type WorkUnit struct {
	ID           string          `json:"id"`
	EventID      string          `json:"event_id"`
	EndpointID   string          `json:"endpoint_id"`
	Status       string          `json:"status"`
	EventType    string          `json:"event_type"`
	EventPayload json.RawMessage `json:"event_payload"`
	EndpointURL  string          `json:"endpoint_url"`
	CreatedAt    time.Time       `json:"created_at"`
}

var works map[string]WorkUnit = make(map[string]WorkUnit)

// PROBLEM: Momkene ghabl az inke delivery be onvan inprogress dar database mark beshe query
// select * run beshe va yek race condition ijaad beshe
// Rah haal: Ezafe kardan map ke age yek delivery az ghabl ezafe shode bod dige on ro process nakonim
func CheckForDeliveries(pool *pgxpool.Pool) {

	for {
		time.Sleep(5 * time.Second)
		fmt.Println("CHECKING FOR PENDING WORKER .")
		time.Sleep(time.Millisecond * 500)
		fmt.Println("CHECKING FOR PENDING WORKER ..")
		time.Sleep(time.Millisecond * 500)
		fmt.Println("CHECKING FOR PENDING WORKER ...")
		time.Sleep(time.Millisecond * 500)
		ctx, cancel := context.WithCancel(context.Background())

		defer cancel()

		rows, err := pool.Query(ctx,
			`
				SELECT 
					d.id,
					d.event_id, 
					d.endpoint_id,
					d.status,
					ev.type,
					ev.payload,
					ep.url,
					d.created_at
				FROM deliveries d
				JOIN events ev ON ev.id = d.event_id
				JOIN endpoints ep ON ep.id = d.endpoint_id
				WHERE d.status = $1
			`,
			"pending",
		)

		if err != nil {
			log.Println(err)
			return
		}

		defer rows.Close()

	RowsNext:
		for rows.Next() {

			var workUnit WorkUnit

			err := rows.Scan(
				&workUnit.ID,
				&workUnit.EventID,
				&workUnit.EndpointID,
				&workUnit.Status,
				&workUnit.EventType,
				&workUnit.EventPayload,
				&workUnit.EndpointURL,
				&workUnit.CreatedAt,
			)

			if _, ok := works[workUnit.ID]; ok {
				return
			}

			if err != nil {
				log.Println(err)
				return
			}

			workerErr := LaunchWorker(pool, workUnit)

			if workerErr != nil {
				fmt.Printf("Worker failed: %v", workerErr)
				goto RowsNext
			}

			works[workUnit.ID] = workUnit
		}

	}
}

func LaunchWorker(pool *pgxpool.Pool, workUnit WorkUnit) error {

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)

	defer cancel()

	tx, err := pool.Begin(ctx)

	defer tx.Rollback(ctx)

	if err != nil {
		return fmt.Errorf("transaction failed %v", err)
	}

	// Update kardan query be onvan in progress
	q1, q1Err := tx.Exec(
		ctx,
		`
			UPDATE deliveries
				SET status = $1
			WHERE id = $2
			RETURNING id;
		`,
		"inprogress",
		workUnit.ID,
	)

	if q1Err != nil {
		return fmt.Errorf("query failed: %v", q1Err)
	}

	if q1.RowsAffected() == 0 {
		return fmt.Errorf("query failed %v", err)
	}

	reqErr := SendRequest(pool, &workUnit)

	if reqErr != nil {
		return fmt.Errorf("request failed: %v", reqErr)
	}

	_, err = tx.Exec(
		ctx,
		`
			UPDATE deliveries
				SET status = $1
			WHERE id = $2
		`,
		"succeed",
		workUnit.ID,
	)

	if err != nil {
		return fmt.Errorf("query failed: %v", err)
	}

	tx.Commit(ctx)

	return nil
}

func SendRequest(pool *pgxpool.Pool, workUnit *WorkUnit) error {

	type Event struct {
		ID      string          `json:"id"`
		Type    string          `json:"type"`
		Payload json.RawMessage `json:"payload"`
	}

	var event Event = Event{
		ID:      workUnit.ID,
		Type:    workUnit.EventType,
		Payload: workUnit.EventPayload,
	}

	data, err := json.Marshal(event)

	if err != nil {
		return fmt.Errorf("json marshal failed: %v", err)
	}

	resp, err := http.Post(workUnit.EndpointURL, "application/json", bytes.NewReader(data))

	if err != nil {
		return fmt.Errorf("http request failed: %v", err)
	}

	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("unexpected status code: %v", resp.StatusCode)
	}

	return nil
}
