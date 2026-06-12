package main

import (
	"log"
	"net/http"
	"telecom-event-processor/database"
	"telecom-event-processor/internal"
	"telecom-event-processor/models"
	"telecom-event-processor/storage"
)

func main() {

	db, err := database.ConnectDB()

	if err != nil {
		log.Fatal(err)
	}

	internal.EventQueue = make(
		chan models.Event,
		100,
	)

	postgresStorage := &storage.PostgresStorage{
		DB: db,
	}

	app := &internal.App{
		Service: &internal.Service{
			Storage: postgresStorage,
		},
	}

	http.HandleFunc(
		"/events",
		app.GetEvents,
	)

	http.HandleFunc(
		"/event",
		app.CreateEvent,
	)

	http.HandleFunc(
		"/statistics",
		app.GetStatistics,
	)

	go func() {
		log.Println(
			"HTTP Server started :8080",
		)

		http.ListenAndServe(
			":8080",
			nil,
		)
	}()

	go internal.StartWorker(
		1,
		postgresStorage,
	)

	go internal.StartWorker(
		2,
		postgresStorage,
	)

	go internal.StartWorker(
		3,
		postgresStorage,
	)

	app.Service.AddEvent(
		models.Event{
			ID:        1,
			Phone:     "77001234567",
			Country:   "Germany",
			Duration:  25,
			EventType: "CALL",
		},
	)

	app.Service.AddEvent(
		models.Event{
			ID:        2,
			Phone:     "77005554433",
			Country:   "France",
			Duration:  10,
			EventType: "SMS",
		},
	)

	log.Println("Telecom Event Processor started")

	select {}

}
