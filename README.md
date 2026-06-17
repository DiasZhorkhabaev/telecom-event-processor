# Telecom Event Processor

## Description

Telecom Event Processor is a backend service written in Go that receives telecom events through a REST API, places them into a buffered channel, and asynchronously saves them to PostgreSQL using a worker pool.

The project demonstrates:

* REST API development
* JSON processing
* Dependency Injection (DI)
* Interfaces
* Goroutines
* Channels
* Worker Pool pattern
* PostgreSQL integration
* Layered architecture

---

## Architecture

```text
Client
 ↓
Handler
 ↓
Service
 ↓
EventQueue (Channel)
 ↓
Workers
 ↓
Storage
 ↓
PostgreSQL
```

### Request Flow

```text
POST /event
 ↓
Handler
 ↓
JSON -> Event
 ↓
Service
 ↓
EventQueue
 ↓
Worker
 ↓
Storage
 ↓
PostgreSQL
```

---

## Tech Stack

* Go
* PostgreSQL
* REST API
* Goroutines
* Channels
* Worker Pool
* Interfaces
* Dependency Injection
* Git
* GitHub

---

## API

### Create Event

**POST /event**

Request:

```json
{
  "phone": "77001234567",
  "duration": 120,
  "event_type": "call"
}
```

Response:

```json
{
  "message": "event accepted"
}
```

---

## Database

The project uses PostgreSQL.

Schema is located in:

```text
database/schema.sql
```

---

## Running the Project

### 1. Create database

```sql
CREATE DATABASE telecom;
```

### 2. Apply schema

```bash
psql -U postgres -d telecom -f database/schema.sql
```

### 3. Run application

```bash
go run cmd/main.go
```

Server starts on:

```text
localhost:8080
```

---

## Key Concepts Practiced

* HTTP Handlers
* JSON Decode
* Structs
* Interfaces
* Dependency Injection
* Service Layer
* Storage Layer
* Goroutines
* Channels
* Worker Pool
* PostgreSQL

---

## Learning Goals

This project was built to practice backend development in Go and understand how asynchronous event processing works using channels and workers.
