CREATE TABLE IF NOT EXISTS events (
    id SERIAL PRIMARY KEY,
    phone TEXT NOT NULL,
    country TEXT NOT NULL,
    duration INT NOT NULL,
    event_type TEXT NOT NULL
);