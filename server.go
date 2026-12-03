package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/jackc/pgx/v5"
)


var MyServer http.Server = http.Server{
	Addr: ":5000",
}

func main() {

	ctx := context.Background()

	ctxWithTimeout, cancel := context.WithTimeout(ctx, 2 * time.Second)

	defer cancel()
	
	conn, err := pgx.Connect(ctxWithTimeout, os.Getenv("DATABASE_URL"))

	if err != nil {

		if ctxWithTimeout.Err() == context.DeadlineExceeded {
			log.Fatal("Database connection timed out")
		}

		log.Fatalf("Unable to connect to database: %v", err)

		os.Exit(1)
	}

	defer conn.Close(ctx)

	fmt.Println("Database connection established.")

	RegisterRegisterEndpoint()
	RegisterHealthEndpoint()
	log.Fatal(MyServer.ListenAndServe())
}