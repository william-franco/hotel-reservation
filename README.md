# Hotel Reservation Go API

REST API with **admin** individual room catalog, **client** date-range reservations (`check_in`, `check_out`, nightly pricing), ViaCEP, and reservation history. Port **8093**.

See [CHANGELOG.md](CHANGELOG.md) for release history.

## Run Project

```bash
APP_ENV=development JWT_SECRET=dev ADMIN_EMAIL=admin@example.com ADMIN_PASSWORD=admin123456 go run ./cmd/api
```

Default port is `8080`. SQLite defaults to `./data/hotel-reservation.db` (`DB_PATH`).

## API (`/api/v1`)

| Method | Path | Auth | Description |
|--------|------|------|-------------|
| GET | `/health` | — | Liveness |
| POST | `/auth/admin/login` | public | Admin JWT |
| POST | `/auth/client/register`, `/auth/client/login` | public | Client (CEP via ViaCEP on register) |
| GET | `/address/cep/{cep}` | public | ViaCEP |
| GET | `/rooms`, `/rooms/{id}` | public | Room catalog |
| POST/PUT/DELETE | `/rooms` | admin | Create/update/delete room |
| GET | `/reservations/{id}` | public | Reservation detail |
| POST | `/reservations` | client | Book room (`room_id`, `check_in`, `check_out`) |
| GET | `/clients/me` | client | Profile |
| GET | `/clients/me/reservations` | client | Reservation history |

Reservations use half-open dates: `check_out` is exclusive; total price is `nights * nightly_price_cents` at booking time.

## Environment

| Variable | Notes |
|----------|--------|
| `PORT` | HTTP port (default `8080`) |
| `APP_ENV` | `development` → Swagger + permissive CORS |
| `DB_PATH` | SQLite path |
| `JWT_SECRET` | Required in production |
| `ADMIN_EMAIL`, `ADMIN_PASSWORD` | Seed admin on startup |
| `CORS_ALLOWED_ORIGINS` | Production CORS |
| `LOG_FORMAT` | `json` or `text` |

## Unit tests

```bash
go test ./... -race -count=1
# or
make test
```

## Swagger

Swagger **HTTP routes** (`/swagger/*`) are registered only when `APP_ENV=development`. Generated files under `docs/` are versioned for CI.

```bash
go install github.com/swaggo/swag/cmd/swag@latest
make swagger
```

| Resource | URL when `APP_ENV=development` (compose :8093) |
|----------|-----------------------------------------------|
| Swagger UI | http://localhost:8093/swagger/index.html |
| OpenAPI JSON | http://localhost:8093/swagger/doc.json |

## Docker / Kiri

```bash
docker compose up -d   # host port 8093
make smoke
```

## Structure

```mermaid
flowchart TB
  subgraph common["internal/common"]
    Router[router.New]
    DB[database.Open]
    MW[middleware]
    Router --> MW
    Router --> DB
  end
  Router --> HealthH[health.handler]
  Router --> AuthH[auth.handler]
  Router --> AddressH[address.handler]
  Router --> RoomsH[rooms.handler]
  Router --> ReservationsH[reservations.handler]
  Router --> ClientsH[clients.handler]
  AuthH --> AuthSvc[auth.service]
  AuthSvc --> AuthRepo[auth.repository]
  RoomsH --> RoomsSvc[rooms.service]
  RoomsSvc --> RoomsRepo[rooms.repository]
  ReservationsH --> ReservationsSvc[reservations.service]
  ReservationsSvc --> ReservationsRepo[reservations.repository]
  ReservationsSvc --> RoomsRepo
  ClientsH --> ClientsSvc[clients.service]
  ClientsSvc --> AuthRepo
  AuthRepo --> SQLite[(SQLite)]
  RoomsRepo --> SQLite
  ReservationsRepo --> SQLite
```

## Stack

| Technology | Version |
|------------|---------|
| Go | 1.23 |
| Chi | v5.2.1 |
| go-chi/cors | v1.2.1 |
| golang-jwt/jwt | v5.2.2 |
| modernc.org/sqlite | v1.34.5 |
| Swag | v1.16.4 |
| http-swagger v2 | v2.0.2 |
| Compose host port | 8093 |

## Architecture

Feature-first MVC: HTTP handlers are thin controllers; services hold use cases; repositories execute SQL against SQLite via `internal/common/database`. DTOs and domain models live per feature under `internal/features/*/`. Shared config, middleware, ViaCEP client, HTTP helpers, and router wiring sit in `internal/common/`. Reservation date logic (`ParseDate`, `NightsBetween`) lives in `internal/features/reservations/service`.

```
internal/
├── common/
│   ├── config/
│   ├── database/
│   ├── httputil/
│   ├── integration/viacep/
│   ├── middleware/
│   └── router/
└── features/
    ├── address/
    │   ├── dto/
    │   └── handler/
    ├── auth/
    │   ├── dto/
    │   ├── handler/
    │   ├── model/
    │   ├── repository/
    │   └── service/
    ├── clients/
    │   ├── dto/
    │   ├── handler/
    │   └── service/
    ├── health/
    │   ├── dto/
    │   └── handler/
    ├── reservations/
    │   ├── dto/
    │   ├── handler/
    │   ├── model/
    │   ├── repository/
    │   └── service/
    └── rooms/
        ├── dto/
        ├── handler/
        ├── model/
        ├── repository/
        └── service/
```

## Commits

```
git add . && git commit -m ":rocket: Initial commit." && git push
git add . && git commit -m ":building_construction: Added initial project architecture." && git push
git add . && git commit -m ":building_construction: Update project architecture." && git push
git add . && git commit -m ":memo: Updated project documentation." && git push
git add . && git commit -m ":memo: Updated code documentation." && git push
git add . && git commit -m ":white_check_mark: Added feature xyz." && git push
git add . && git commit -m ":wrench: Fixed xyz usage." && git push
git add . && git commit -m ":heavy_minus_sign: Removed xyz." && git push
git add . && git commit -m ":memo: Adjusted project imports." && git push
git add . && git commit -m ":arrow_up: Updated dependencies." && git push
git add . && git commit -m ":arrow_down: Removed dependencies." && git push
git add . && git commit -m ":wastebasket: Removed unused code." && git push
git add . && git commit -m ":test_tube: Added test functionality xyz." && git push
git add . && git commit -m ":construction_worker: Building in progress." && git push
git add . && git commit -m ":construction_worker: Added CI build system." && git push
```

## License

MIT License

Copyright (c) 2026 William Franco

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.