# Plutus

Application to manage the assets and help future decisions.
Also, practicing Software Engineering, Go language and its default packages.

An HTTP API (Go, PostgreSQL, Redis) and a terminal UI ([Bubble Tea](https://github.com/charmbracelet/bubbletea)) that talks to it.

## Requirements

- Go 1.27+
- Docker (PostgreSQL and Redis run in containers)
- A [brapi.dev](https://brapi.dev) token, optional, for B3 market prices

## Setup

Create a `.env` in the project root. Every value is optional; the defaults are shown:

```sh
POSTGRES_USER=plutus
POSTGRES_PASSWORD=plutus
POSTGRES_DB=plutus
POSTGRES_PORT=5432
DATABASE_URL=postgres://plutus:plutus@localhost:5432/plutus?sslmode=disable
API_TOKEN=            # brapi.dev token; without it, prices are not fetched
```

Start the databases:

```sh
make db-up
```

## Run

In one terminal, start the API on `:8080`. It applies migrations and, at startup, fetches prices from brapi.dev for each asset not fetched in the last 24 hours:

```sh
make server
```

In another, start the TUI:

```sh
make tui                      # or: go run ./cmd/tui -api http://localhost:8080 -lang pt-BR
```

There is no endpoint to create users yet, so add your first one with SQL (swap in your `POSTGRES_USER` and `POSTGRES_DB` if you changed them):

```sh
docker exec -it plutus-db psql -U plutus -d plutus \
  -c "INSERT INTO users (email) VALUES ('you@example.com')"
```

Then pick the user in the TUI, open **Holdings** and press `a` to record a purchase.

## Useful commands

| Command | What it does |
|---|---|
| `make refresh` | Force the running API to fetch every price now, ignoring the 24-hour rule |
| `make test` | Run the tests |
| `make lint` | Run golangci-lint |
| `make db-down` | Stop the containers (data is kept in a Docker volume) |

## API

| Endpoint | Purpose |
|---|---|
| `GET /users` · `PATCH /users?user=<id>` | List users · set the investor profile |
| `GET /assets?user=<id>` | A user's holdings |
| `POST /assets?user=<id>` | Record a purchase: `{"symbol":"BBAS3","quantity":10,"totalCost":148.20}` (add `"type"` for an asset the API does not know) |
| `PATCH /assets?user=<id>` | Change a holding's quantity or cost |
| `GET /assets/known` | Every known asset with its latest price |
| `GET /symbols` · `POST /symbols/refresh` | Latest prices · fetch them again |
| `GET /history?user=<id>` | Daily portfolio value and money invested |

More detail is in the guides in [`docs/guides`](docs/guides).
