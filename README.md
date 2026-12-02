# Job Tracker

A personal Kanban board for tracking job and internship applications. Keep company details, vacancy links, interview dates and notes in one place, and move applications through your job search.

Built with **Go (Gin), PostgreSQL, Redis and vanilla JavaScript**. The whole stack starts with one `docker compose` command.

## Features

- Five application stages: **Wishlist → Applied → Interview → Rejected / Offer**.
- Create, edit and delete application cards.
- Drag cards between columns to update their status.
- Change status through the edit form on touch devices or with a keyboard.
- Store company, position, vacancy URL, interview date and notes.
- Search by company or position and view counts per column.
- Responsive board with horizontal scrolling on smaller screens.
- **Redis cache** for the applications list with automatic invalidation on every change.
- **Interview reminders**: a background goroutine finds interviews in the next 24 hours and passes them through a channel to a second goroutine that logs a reminder. The board also shows reminder popups in the bottom-right corner.
- Graceful shutdown on `SIGINT` / `SIGTERM`.
- Server-side input validation and plain-text error responses.
- Failed status changes restore the previous column in the interface.

## Tech stack

| Layer | Technology |
| --- | --- |
| Backend | Go 1.26, [Gin](https://github.com/gin-gonic/gin) |
| Database | PostgreSQL 16, `pgx/v5`, connection pooling |
| Cache | Redis 7, `go-redis/v9` |
| Frontend | HTML, CSS, JavaScript ES modules, HTML5 Drag and Drop |
| Infrastructure | Docker (multi-stage build), Docker Compose |

## Project structure

```text
job-tracker/
├── cmd/server/main.go          # Entry point, wiring, graceful shutdown
├── internal/
│   ├── model/application.go    # Application model and status constants
│   ├── storage/
│   │   ├── postgres.go         # Database connection pool
│   │   └── application.go      # SQL queries
│   ├── cache/cache.go          # Redis cache (safe to use when disabled)
│   ├── reminder/reminder.go    # Background interview reminders
│   └── handler/
│       ├── application.go      # Gin handlers, validation, cache invalidation
│       └── router.go           # API routes and static file serving
├── migrations/001_init.sql     # Database schema
├── web/                        # Frontend (index.html, css/, js/)
├── Dockerfile                  # Multi-stage image build
├── docker-compose.yml          # PostgreSQL, Redis and the app
├── .env.example                # Required environment variables
├── go.mod
└── go.sum
```

## Getting started

### Requirements

- Docker with Docker Compose.
- Go 1.26 or later (only to run the app outside Docker).

### Run everything with Docker (recommended)

1. Create your environment file and set your own database password:

   ```bash
   cp .env.example .env
   ```

   Replace `CHANGE_ME` with the same password in both `DB_PASSWORD` and `DATABASE_URL`.

2. Build and start PostgreSQL, Redis and the application:

   ```bash
   docker compose up -d --build
   docker compose ps
   ```

3. Open **http://localhost:8081/**.

The schema from `migrations/` is applied automatically the first time PostgreSQL starts with an empty volume.

Stop the stack with `docker compose down`. To also delete the database data, use `docker compose down -v`.

### Run the Go server locally

Start only the database, then run the server on the host:

```bash
docker compose up -d db
go run ./cmd/server
```

Make sure the `app` container is not running, because both use port 8081. The server loads `.env` automatically if it exists. Redis is optional: when `REDIS_ADDR` is not set, the app works without a cache.

## Configuration

| Variable | Description | Default |
| --- | --- | --- |
| `DATABASE_URL` | PostgreSQL connection string (required). | — |
| `DB_USER`, `DB_PASSWORD`, `DB_NAME` | Credentials used by Docker Compose to create the database. | — |
| `ADDR` | Address the HTTP server listens on. Compose sets `:8081`. | `localhost:8081` |
| `REDIS_ADDR` | Redis address. Leave empty to disable caching. | empty |
| `GIN_MODE` | Set to `release` in production. Compose sets it for the app. | `debug` |

## REST API

| Method | Endpoint | Successful response |
| --- | --- | --- |
| GET | `/api/applications` | `200 OK`, JSON array |
| POST | `/api/applications` | `201 Created`, created card |
| PUT | `/api/applications/{id}` | `200 OK`, updated card |
| PATCH | `/api/applications/{id}/status` | `204 No Content` |
| DELETE | `/api/applications/{id}` | `204 No Content` |
| GET | `/api/reminders` | `200 OK`, JSON array of interviews in the next 24 hours |

Invalid input returns `400`; a missing card returns `404`; an unexpected server error returns `500`. Error bodies are plain text. Responses with status `204` have no body.

### Create an application

```bash
curl -i -X POST http://localhost:8081/api/applications \
  -H 'Content-Type: application/json' \
  -d '{"company":"Example Company","position":"Go Intern","notes":"Prepare resume"}'
```

`company` and `position` are required. Omitted status defaults to `wishlist`.

### Change status

Replace `123` with an ID returned by the API:

```bash
curl -i -X PATCH http://localhost:8081/api/applications/123/status \
  -H 'Content-Type: application/json' \
  -d '{"status":"applied"}'
```

Allowed statuses: `wishlist`, `applied`, `interview`, `rejected`, `offer`.

### Update an application

PUT replaces all editable fields. Omitted optional fields are cleared. Send `position_in_column` with its existing value when editing a card. Do not send `id`, `created_at` or `updated_at` in the request body.

```json
{
  "company": "Example Company",
  "position": "Go Backend Intern",
  "url": "https://example.com/jobs/123",
  "status": "interview",
  "interview_date": "2026-12-01T14:00:00+05:00",
  "notes": "Prepare for the interview",
  "position_in_column": 0
}
```

Interview dates use RFC3339 with a time zone, or `null` when unset. The frontend displays dates in the browser's local time zone.

## How it works

### Caching

`GET /api/applications` is served from Redis under the key `applications:all` with a 60-second TTL. Every successful create, update, status change or delete removes the key, so the next read loads fresh data from PostgreSQL. If Redis is unavailable, errors are logged and requests fall back to the database.

Inspect the cache:

```bash
docker compose exec redis redis-cli keys '*'
docker compose exec redis redis-cli ttl applications:all
```

### Interview reminders

On startup the server launches two goroutines connected by a buffered channel. The first checks PostgreSQL every minute for cards in the **Interview** column whose interview date falls within the next 24 hours and sends new ones to the channel. The second reads the channel and writes a `REMINDER:` line to the log:

```bash
docker compose logs -f app
```

Sent reminders are tracked in memory, so they repeat after a restart. Both goroutines stop when the server receives `SIGINT` or `SIGTERM`.

The frontend polls `GET /api/reminders` every minute and after every change to a card, and shows a popup in the bottom-right corner for each interview in the next 24 hours. A popup stays until you close it; closed reminders are remembered in the browser's local storage and are removed automatically when the card is moved, deleted or rescheduled.

## Current scope

- This is a single-user application without authentication or per-user data isolation. Place it behind access control before exposing a deployed instance.
- Drag and drop changes status only. Custom ordering within columns is not implemented.
- The schema is applied only when the database volume is first created. There is no migration runner for later schema changes.
- Reminders are shown on the board and written to the log. There is no email or Telegram delivery.
- API behavior has been checked manually with curl and the browser; automated tests are a planned improvement.

## Troubleshooting

| Problem | What to check |
| --- | --- |
| `DATABASE_URL environment variable is not set` | Create `.env` from `.env.example`, or export the variable in the terminal running Go. |
| `address already in use` | Another process uses port 8081, often the `app` container. Run `docker compose stop app` or change `ADDR`. |
| Password authentication failed | The database keeps the password it was first created with. Run `docker compose down -v` to recreate it. |
| Board shows "Failed to load applications" | Check `docker compose logs app`. The schema may be missing if the volume was created before `migrations/` was mounted. |
| `redis disabled: ...` in the log | Check that the `redis` container is healthy, or leave `REDIS_ADDR` empty. |

## Roadmap

- [x] Dockerfile and full Docker Compose setup.
- [x] Redis cache for the applications list.
- [x] Interview reminders in the background.
- [x] Gin-based HTTP layer.
- [ ] Persist custom card ordering.
- [ ] Add automated API and storage tests.
- [ ] Add automated migrations.
- [ ] Persist reminder state and send reminders to Telegram or email.
- [ ] Export applications to CSV.

## Author

Mukhammed Abu