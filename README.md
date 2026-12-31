# Full-stack calculator

A web calculator with seven operations: add, subtract, multiply, divide, power, square root and percentage. A React form sends each calculation to a Go REST API, which does the math and returns JSON.

**Stack:** React 19, TypeScript and Vite. Go, standard library only. Vitest and Testing Library. Docker and GitHub Actions.

## Quick start with Docker

```sh
git clone https://github.com/Miguelco23/fullstack-calculator.git
cd fullstack-calculator
docker build -t calculator .
docker run --rm -p 8080:8080 calculator
```

Open http://localhost:8080. Press Ctrl+C to stop.

## Development

You need Go 1.27 or later and Node 26, the versions that CI uses. Port 8080 must be free, so stop the Docker container first.

Start the backend, from the root of the repository:

```sh
cd backend
go run .
```

Start the frontend in a second terminal, also from the root:

```sh
cd frontend
npm ci
npm run dev
```

Open http://localhost:5173. Vite sends every `/api` request to the backend on port 8080.

## API examples

These work with Docker or with the development backend. On Windows, run them in Git Bash.

Add:

```sh
curl http://localhost:8080/api/v1/add -d '{"a": 2, "b": 3}'
```

```json
{"result":5}
```

Square root:

```sh
curl http://localhost:8080/api/v1/sqrt -d '{"value": 9}'
```

```json
{"result":3}
```

Percentage, 10% of 200:

```sh
curl http://localhost:8080/api/v1/percentage -d '{"percent": 10, "value": 200}'
```

```json
{"result":20}
```

An error, with status 422:

```sh
curl http://localhost:8080/api/v1/divide -d '{"a": 1, "b": 0}'
```

```json
{"error":{"code":"division_by_zero","message":"Cannot divide by zero."}}
```

The full contract, with every endpoint and error, is in [docs/api.md](docs/api.md).

## Tests and coverage

Backend, from `backend/`. The second command opens the HTML report in your browser:

```sh
go test -coverprofile coverage.out ./...
go tool cover -html coverage.out
```

Frontend, from `frontend/`, after `npm ci`. The report is written to `frontend/coverage/index.html`. Open that file in your browser:

```sh
npm run coverage
```

| Part | Statements covered |
|---|---|
| Backend: `internal/calculator` | 100% |
| Backend: `internal/api` | 100% |
| Backend: `internal/web` | 88.2% |
| Backend: `main.go` | 69.0% |
| **Backend total** | **91.5%** |
| **Frontend total** | **100%** |

The backend tests do not run the `main` function itself, which reads the settings and starts the server. The frontend figure leaves out `main.tsx`, which only mounts the app. CI builds the Docker image and checks the page and one calculation in it.

## Design decisions and assumptions

| Decision | Reason | Cost |
|---|---|---|
| One endpoint per operation | Each operation has its own clear fields: `a` and `b`, `value`, or `percent` and `value` | A new operation needs a new endpoint |
| `POST` for every operation | Operands go in a JSON body, with real number types | Browsers do not cache results, and a result cannot be shared as a link |
| `400` and `422` are different | `400` means the request is malformed. `422` means it is valid but has no valid result, such as `1 / 0` | Clients have two error statuses to handle |
| Numbers are float64 | JavaScript numbers are float64 too, so both sides agree and no library is needed | Decimals are not exact: the API returns `0.30000000000000004` for `0.1 + 0.2`, and the UI rounds it |
| Math rules live only in the API | There is one source of truth. The UI only checks that each input is a number | Errors such as division by zero need a request |
| Same origin instead of CORS | The Go server serves the built frontend, and Vite proxies `/api` in development. There is no CORS to configure | A frontend on another domain cannot call the API from the browser |
| Percentage means `percent` % of `value` | The assignment does not define it, so I assumed the most common meaning: 10% of 200 is 20 | It does not work like the `%` key of a pocket calculator, where `200 + 10%` is 220 |
| Go standard library only | Routing, JSON and tests need nothing more, and there are no dependencies to update | Decoding and validation are written by hand |

## Known limits

The API returns unrounded float64 results. The UI rounds them for display, normally to 9 decimals and 15 significant digits, and still shows `=`. No rounding is right for every input:

- **Very large results show float noise.** From 1e12 to 1e21 the UI does not round, because that would cut real decimals. `0.57 × 100000000000000` shows `56999999999999.99` instead of `57000000000000`.
- **Digits past the limit are lost.** `1 + 0.0000000000001` shows `1`, and `99999999.99999999 + 0` shows `100000000`. `999999.99 × 999999.77` shows `999999760000.002`, but the exact result is `999999760000.0023`.
- **Some subtractions of large numbers show float noise.** With two decimals, it can appear from 65,536 when the difference is below 1: `65536.01 - 65536` shows `0.00999999999` instead of `0.01`. In the millions it also affects larger differences: `9683928.48 - 9857344.62` shows `-173416.139999999` instead of `-173416.14`.

The next improvement would be to round sums and subtractions to the decimals of their operands, because the exact result never has more. Money would need integer cents or a decimal type, not float64.

The limits of the API itself, such as integers above 2^53, are in [docs/api.md](docs/api.md#numbers-and-precision).

## AI usage

The prompts used to build this project are in [PROMPTS.md](PROMPTS.md).
