# booking-api

Go API generated from [go-starter](https://github.com/de2z/go-starter) (gin template).

## Quick start

    cp .env.example .env
    make db-up
    make migrate-up
    make run

Check it is up:

    curl localhost:9090/readyz

## Make commands

| Command | Description |
|---|---|
| `make run` | Run the API |
| `make build` | Build the binary to `bin/api` |
| `make test` | Run all tests |
| `make lint` | Run golangci-lint |
| `make up` | Build the image and start API + PostgreSQL in Docker |
| `make migrate-create name=add_users` | Create a new SQL migration |

## Project structure

    cmd/api/        main: wires everything together
    internal/       HTTP layer (gin): handlers, middleware, router
    core/           framework-agnostic: config, database, logging, server
    migrations/     goose SQL migrations
