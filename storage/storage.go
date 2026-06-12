package storage

import "telecom-event-processor/models"

type Storage interface {
	SaveEvent(event models.Event) error

	GetEvents(
		country string,
		limit int,
	) (
		[]models.Event,
		error,
	)

	GetTotalEvents() (
		int,
		error,
	)
}
