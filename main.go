package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/gorilla/mux"

	_ "github.com/lib/pq" // postgres driver

	"events/handler"
	"events/service"
	"events/store"
)

func main() {
	host := os.Getenv("POSTGRES_HOST")
	user := os.Getenv("POSTGRES_USER")
	port := os.Getenv("POSTGRES_PORT")
	password := os.Getenv("POSTGRES_PASSWORD")
	dbname := os.Getenv("POSTGRES_DB")

	db, err := sql.Open("postgres", fmt.Sprintf("host=%s user=%s dbname=%s password=%s port=%s sslmode=disable", host, user, dbname, password, port))
	if err != nil {
		log.Fatalf("could not connect to database: %v", err)
		return
	}

	defer db.Close()

	eStore := store.NewEventStore(db)
	eService := service.NewEvents(eStore)
	eHandler := handler.NewEvents(eService)

	r := mux.NewRouter()
	r.HandleFunc("/events", eHandler.Create).Methods("POST")
	r.HandleFunc("/events", eHandler.List).Methods("GET")
	r.HandleFunc("/events/{id}", eHandler.GetById).Methods("GET")

	err = http.ListenAndServe(":8080", r)
	if err != nil {
		log.Fatalf("could not start server: %v", err)
	}
}
