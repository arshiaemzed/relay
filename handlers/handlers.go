package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Health struct {
	Status string `json:"status"`
}

type User struct {
	Email string `json:"email"`
	Password string `json:"password"`
}

func RegisterHealthEndpoint() {
	http.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		w.WriteHeader(200)
		json.NewEncoder(w).Encode(Health{Status: "Ok"})
	})
}

func RegisterSignupEndpoint(pool *pgxpool.Pool) {
	http.HandleFunc("POST /auth/signup", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		var user User

		data, err := io.ReadAll(r.Body)

		if err != nil {
			http.Error(w, "Failed to read the request body.", http.StatusInternalServerError)
			return
		}

		err = json.Unmarshal(data, &user)

		if err != nil {
			http.Error(w, "Invalid json", 400)
			return
		}

		err = assertEmail(user.Email)

		if err != nil {
			http.Error(w, err.Error(), 400)
			return
		}

		err = assertPassword(user.Password)

		if err != nil {
			http.Error(w, err.Error(), 400)
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), 10 * time.Second)

		defer cancel()

        _, err = pool.Exec(
            ctx,
            "INSERT INTO users (email, password_hash) VALUES ($1, $2)",
            user.Email,
            user.Password,
        )


		if err != nil {
			http.Error(w, "Failed to create user.", 500)
			return
		}

		w.WriteHeader(http.StatusCreated)

		json.NewEncoder(w).Encode(map[string]string{
			"message": "user created successfully",
		})

	})
}


func assertEmail(email string) error {
	trimmedEmail := strings.TrimSpace(email)

	if trimmedEmail == "" {
		return errors.New("Email is required.")
	}	

	return nil
}


func assertPassword(password string) error {
	trimmedPassword := strings.TrimSpace(password)

	if trimmedPassword == "" {
		return errors.New("Password is required.")
	}

	return nil
}
