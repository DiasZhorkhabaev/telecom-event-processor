package internal

import (
	"log"

	"telecom-event-processor/storage"
)

func StartWorker(
	id int,
	storage storage.Storage,
) {

	for event := range EventQueue {

		err := storage.SaveEvent(event)

		if err != nil {
			log.Printf(
				"Worker %d failed: %v",
				id,
				err,
			)

			continue
		}

		log.Printf(
			"Worker %d processed event: %s",
			id,
			event.Phone,
		)
	}
}
