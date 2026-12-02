package main

import (
	"log"
	"net/http"
)


var MyServer http.Server = http.Server{
	Addr: ":5000",
}

func main() {
	RegisterRegisterEndpoint()
	RegisterHealthEndpoint()
	log.Fatal(MyServer.ListenAndServe())
}