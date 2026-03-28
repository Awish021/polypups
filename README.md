# Polypups

Polypups is an asynchronous prediction market pairing a Go/Gin backend with a playful React UI. Milestone 4 adds badges, leaderboard rankings, and shareable question URLs with rich OG previews, all deployable via Docker Compose.

## Architecture

- **Go API** (`cmd/api` + `internal`): Gin routes wired into auth and admin services, typed `sqlc` queries, and configuration helpers. The API now offers `/auth/register`, `/auth/login`, `/admin/users`, and the foundational `/health` endpoint.
- **React Web** (`web`): Vite + TypeScript render a hero frame that proxies `/api` requests to the Gin backend. Strict mode and the proxy configuration keep local development in sync with the server.
- **Data tooling**: Atlas migrations live in `migrations/` (with a `schema.sql` snapshot for sqlc), and `sql/queries` define the user operations for the auth feature.

## Getting started

1. Install Go 1.22+ and Node 20+.
2. Copy `.env.example` to `.env` (if needed) and ensure `AUTH_TOKEN_SECRET`, `AUTH_TOKEN_TTL`, and `DATABASE_URL` are set alongside the server/DB defaults.
3. For a production-like container run, use `make prod-up` (or `docker compose up --build`). Compose launches Postgres, the Gin API, and the built React preview (`http://localhost:8080` for the API, `http://localhost:4173` for the UI).
4. For local hot reload, use `make dev-up`. This runs the API with `air` and the web app with the Vite dev server, so edits in Go/SQL/React files are picked up automatically.
5. The UI proxies `/api` to the backend, so API calls from the browser still hit the Gin service through Vite.

## Docker workflows

- **Production-like**: `make prod-up` keeps the existing image build flow (Go binary in distroless + Vite preview).
- **Development hot reload**: `make dev-up` merges `docker-compose.yml` with `docker-compose.dev.yml` to enable bind mounts and watch mode.

## Developer tools

- **Atlas**: `atlas.hcl` reads the `DATABASE_URL` environment variable. Keep `migrations/schema.sql` synchronized with the numbered migration files so sqlc understands the schema.
- **sqlc**: Regenerate the typed layer with `sqlc generate` whenever queries or schema change; generated artifacts live in `internal/db`.

## Milestone 4: Badges, Leaderboard, Sharing

- `GET /leaderboard`: lists the top players sorted by coins, streaks, and badge count.
- `GET /badges?user_id=123`: reads a user’s earned badges (no writes).
- `POST /badges/award?user_id=123`: triggers the badge engine to evaluate and award eligible badges.
- `GET /share/question/:slug`: renders OG metadata/backlink for WhatsApp sharing and redirects the browser to the UI question view.

## Tests

- `go test ./...` covers configuration defaults, the health handler contract, auth hashing/token helpers, and the auth service.

Run the tests related to your changes before pushing; `go test ./...` is fast for this scaffolding.
