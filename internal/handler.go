package internal

import (
	"encoding/json"
	"net/http"
	"strconv"

	"telecom-event-processor/models"
)

func (a *App) CreateEvent(
	w http.ResponseWriter,
	r *http.Request,
) {

	var event models.Event

	err := json.NewDecoder(
		r.Body,
	).Decode(&event)

	if err != nil {
		http.Error(
			w,
			"Bad Request",
			http.StatusBadRequest,
		)
		return
	}

	a.Service.AddEvent(event)

	w.WriteHeader(
		http.StatusCreated,
	)
}

func (a *App) GetEvents(
	w http.ResponseWriter,
	r *http.Request,
) {

	country := r.URL.Query().Get(
		"country",
	)

	limitStr := r.URL.Query().Get(
		"limit",
	)

	limit, err := strconv.Atoi(
		limitStr,
	)

	if err != nil {
		limit = 100
	}

	events, err :=
		a.Service.GetEvents(
			country,
			limit,
		)
	if err != nil {

		http.Error(
			w,
			"Internal Server Error",
			http.StatusInternalServerError,
		)

		return
	}

	json.NewEncoder(
		w,
	).Encode(events)
}

func (a *App) GetStatistics(
	w http.ResponseWriter,
	r *http.Request,
) {

	total, err :=
		a.Service.GetTotalEvents()

	if err != nil {
		http.Error(
			w,
			"Internal Server Error",
			http.StatusInternalServerError,
		)
		return
	}

	json.NewEncoder(w).Encode(
		map[string]int{
			"totalEvents": total,
		},
	)
}
