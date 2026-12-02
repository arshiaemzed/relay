package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
)

type Health struct {
	Status string `json:"status"`
}

type User struct {
	Email string `json:"email"`
	Password string `json:"password"`
}

var users []User = []User{}

func RegisterHealthEndpoint() {
	http.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		w.WriteHeader(200)
		json.NewEncoder(w).Encode(Health{Status: "Ok"})
	})
}

func RegisterRegisterEndpoint() {
	http.HandleFunc("POST /auth/register", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		var user User

		data, err := io.ReadAll(r.Body)

		if err != nil {
			http.Error(w, "Failed to read the request body.", http.StatusInternalServerError)
			return
		}

		unMarshalErr := json.Unmarshal(data, &user)

		if unMarshalErr != nil {
			http.Error(w, "Invalid json", http.StatusBadRequest)
			return
		}

		emailErr := assertEmail(user.Email)

		if emailErr != nil {
			http.Error(w, emailErr.Error(), http.StatusBadRequest)
			return
		}

		passErr := assertPassword(user.Password)

		if passErr != nil {
			http.Error(w, passErr.Error(), http.StatusBadRequest)
			return
		}

		users = append(users, user)

		w.WriteHeader(200)

		json.NewEncoder(w).Encode(user)

		fmt.Println(users)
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