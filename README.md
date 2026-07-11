# dev2-tickets

Helpdesk / ticket management service for the dev2.solutions platform.

A Go microservice that owns the full ticket lifecycle: CRUD, conversations, 
email notifications, and NATS event publishing.

## Architecture

```
┌─────────────┐  HTTP  ┌──────────────┐
│  Nuxt UI    │────────▶│ dev2-tickets │──▶ NATS: tickets.*
│             │         │ (Go :8080)   │──▶ SMTP: email notifications
└─────────────┘         └──────┬───────┘
                               │ NATS (future)
                               ▼
                        ┌──────────────┐
                        │ dev2-        │
                        │ knowledge    │
                        └──────────────┘
```

## Data Model

### Tickets Collection (`dev2knowledge.tickets`)

| Field        | Type      | Description                     |
|-------------|-----------|----------------------------------|
| `_id`       | string    | UUID v4                         |
| `company_id`| string    | Tenant-scoping                  |
| `title`     | string    | Required                        |
| `description`| string   | Optional                        |
| `type`      | string    | bug / feature / task / improvement |
| `status`    | string    | open / in_progress / resolved / closed |
| `priority`  | int       | 1-5                             |
| `created_by`| string    | User UUID (optional)            |
| `assigned_to`| string   | User UUID (optional)            |
| `requirements`| object  | Requirements intake workflow    |
| `tags`      | [string]  | Free-text tags                  |

### Ticket Conversations Collection (`dev2knowledge.ticket_conversations`)

| Field       | Type      | Description          |
|------------|-----------|----------------------|
| `_id`      | string    | UUID v4             |
| `ticket_id`| string    | FK to tickets       |
| `author_id`| string    | User UUID           |
| `body`     | string    | Message content     |

## API

| Method | Path                         | Description              |
|--------|------------------------------|--------------------------|
| GET    | /health                      | Health check             |
| GET    | /tickets                     | List tickets (paginated) |
| POST   | /tickets                     | Create ticket            |
| GET    | /tickets/stats               | Aggregated stats         |
| GET    | /tickets/{id}                | Get single ticket        |
| PATCH  | /tickets/{id}                | Update ticket            |
| DELETE | /tickets/{id}                | Delete ticket            |
| GET    | /tickets/{id}/comments       | List comments            |
| POST   | /tickets/{id}/comments       | Add comment              |
| POST   | /tickets/{id}/requirements   | Submit requirements      |

## Configuration

| Env Var              | Default                                              | Description         |
|----------------------|------------------------------------------------------|---------------------|
| `PORT`              | `8080`                                               | HTTP port           |
| `MONGO_URI`         | `mongodb://root:dev2@mongodb:27017/dev2knowledge`    | MongoDB connection  |
| `MONGO_DATABASE`    | `dev2knowledge`                                      | MongoDB database    |
| `NATS_URL`          | `nats://localhost:4223`                              | NATS server         |
| `SMTP_HOST`         | (empty)                                              | SMTP server         |
| `SMTP_PORT`         | `587`                                                | SMTP port           |
| `SMTP_USER`         | (empty)                                              | SMTP user           |
| `SMTP_PASSWORD`     | (empty)                                              | SMTP password       |
| `CONTACT_EMAIL`     | `noreply@dev2.solutions`                             | From address        |
| `SITE_URL`          | `https://dev2.solutions`                             | Frontend URL        |

NATS and SMTP are optional — the service functions without them (no events or email).

## Development

```bash
# Build
go build -o server ./cmd/server

# Run
MONGO_URI="mongodb://root:dev2@localhost:27017/dev2knowledge" ./server

# With NATS
NATS_URL="nats://localhost:4223" ./server
```

## Related Repos

- [dev2.solutions](https://github.com/Dev2dot-Solutions/dev2.solutions) — Nuxt frontend
- [dev2-nats](https://github.com/Dev2dot-Solutions/dev2-nats) — NATS subject schema
- [dev2-knowledge](https://github.com/Dev2dot-Solutions/dev2-knowledge) — Knowledge graph (future)
- [dev2-company-config](https://github.com/Dev2dot-Solutions/dev2-company-config) — Company config (Go)
