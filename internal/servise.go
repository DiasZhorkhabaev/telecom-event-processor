package internal

import (
	"telecom-event-processor/models"
	"telecom-event-processor/storage"
)

type Service struct {
	Storage storage.Storage
}

func (s *Service) AddEvent(event models.Event) {
	EventQueue <- event
}

func (s *Service) GetEvents(
	country string,
	limit int,
) (
	[]models.Event,
	error,
) {
	return s.Storage.GetEvents(
		country,
		limit,
	)
}

func (s *Service) GetTotalEvents() (
	int,
	error,
) {
	return s.Storage.GetTotalEvents()
}
