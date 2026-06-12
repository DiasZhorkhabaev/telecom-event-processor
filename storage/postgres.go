package storage

import (
	"database/sql"
	"telecom-event-processor/models"
)

type PostgresStorage struct {
	DB *sql.DB
}

func (p *PostgresStorage) SaveEvent(
	event models.Event,
) error {

	tx, err := p.DB.Begin()

	if err != nil {
		return err
	}

	_, err = tx.Exec(
		`
		INSERT INTO events
		(phone, country, duration, event_type)
		VALUES ($1, $2, $3, $4)
		`,
		event.Phone,
		event.Country,
		event.Duration,
		event.EventType,
	)

	if err != nil {
		tx.Rollback()
		return err
	}

	_, err = tx.Exec(
		`
		UPDATE statistics
		SET total_events = total_events + 1
		WHERE id = 1
		`,
	)

	if err != nil {
		tx.Rollback()
		return err
	}

	return tx.Commit()
}

func (p *PostgresStorage) GetEvents(
	country string,
	limit int,
) (
	[]models.Event,
	error,
) {
	rows, err := p.DB.Query(
		`
    SELECT
        e.id,
        e.phone,
        c.name,
        e.duration,
        e.event_type
    FROM events e
    JOIN countries c
        ON e.country_id = c.id
    WHERE c.name = $1
    ORDER BY e.id DESC
    LIMIT $2
    `,
		country,
		limit,
	)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var events []models.Event

	for rows.Next() {

		var event models.Event

		err := rows.Scan(
			&event.ID,
			&event.Phone,
			&event.Country,
			&event.Duration,
			&event.EventType,
		)

		if err != nil {
			return nil, err
		}

		events = append(
			events,
			event,
		)
	}

	return events, nil
}

func (p *PostgresStorage) GetTotalEvents() (
	int,
	error,
) {

	var total int

	err := p.DB.QueryRow(
		`
		SELECT total_events
		FROM statistics
		WHERE id = 1
		`,
	).Scan(&total)

	if err != nil {
		return 0, err
	}

	return total, nil
}
