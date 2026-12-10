package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/arshiaemzed/relay/database"
	"github.com/arshiaemzed/relay/handlers"
	"github.com/arshiaemzed/relay/workers"
	"github.com/joho/godotenv"
)

var MyServer http.Server = http.Server{
	Addr: ":5000",
}

func main() {
	err := godotenv.Load()

	if err != nil {
		log.Fatal("Error loading .env file")
	}

	ctx := context.Background()

	ctxWithTimeout, cancel := context.WithTimeout(ctx, 10*time.Second)

	defer cancel()

	dbPool, dbPoolErr := database.NewPool(ctxWithTimeout)

	if dbPoolErr != nil {
		if ctxWithTimeout.Err() == context.DeadlineExceeded {
			log.Fatal("Database connection timed out")
		}

		log.Fatalf("Unable to connect to database: %v", dbPoolErr)

		os.Exit(1)
	}

	defer dbPool.Close()

	fmt.Println("Database connection established.")

	handlers.RegisterHealthEndpoint()
	handlers.RegisterEventEndpoint(dbPool)
	handlers.RegisterUrlEndpoint(dbPool)

	go workers.CheckForDeliveries(dbPool)
	log.Fatal(MyServer.ListenAndServe())
}
