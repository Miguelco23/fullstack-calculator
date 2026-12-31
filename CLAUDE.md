# Full-stack calculator

React frontend and Go REST API. Requirements: `docs/assignment.md`. API contract: `docs/api.md`.

## Structure

- `backend/`: Go, standard library only
  - `main.go`: starts the server
  - `internal/calculator/`: math logic, no HTTP
  - `internal/api/`: routes and handlers. Decoding, validation and error responses live in one shared place, not in each handler
  - `internal/web/`: serves the built frontend from `STATIC_DIR`, if set
- `frontend/`: React + TypeScript, Vite
- `Dockerfile`: the Go server serves the built frontend

Same origin, no CORS: Vite proxies `/api` to the backend in development.

## Commands

Backend, from `backend/`:

- Run: `go run .`
- Check: `gofmt -l .` (must print nothing), `go vet ./...`, `go test -cover ./...`

Frontend, from `frontend/`:

- Run: `npm run dev`
- Check: `npm run format:check` (Prettier), `npm run lint` (Oxlint), `npm run build` (includes type check), `npm test` (Vitest), `npm run coverage`

Full stack, from the root: `docker build -t calculator .`, then `docker run -p 8080:8080 calculator`

## Rules

- Prefer the simplest solution that fully meets the requirement. No new dependency without asking.
- Math logic never depends on HTTP.
- Every behavior in `docs/api.md` has a test.
- Run formatters, linters and tests before saying something is done, and show the output.
- Small conventional commits, without AI attribution lines. Never push without my approval.
