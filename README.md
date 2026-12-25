# Tokoku

An ecommerce app built to learn Go, Svelte, and microservices.

## Architecture

```
Browser → SvelteKit (:5173) → catalog (:8080) → PostgreSQL (:5435)
```

SvelteKit fetches from the backend on the server, so the browser never calls the Go services directly.

| Folder | What it is | Port |
|---|---|---|
| `web/` | SvelteKit storefront and admin pages | 5173 |
| `services/catalog/` | Go service for products | 8080 |
| `compose.yaml` | PostgreSQL for local development | 5435 |

Each service in `services/` is its own Go module, so it can be built and deployed independently. Each service also has its own database on the shared PostgreSQL server. Catalog uses `tokoku_catalog`.

PostgreSQL is on port 5435 instead of the usual 5432, so it doesn't clash with one already installed on your machine.

## Requirements

- Go 1.26.2 or newer
- Node.js 22.19 or newer (22.x)
- pnpm 10.15.1 or newer (10.x)
- Docker with Docker Compose

## Running locally

Run each step from the project root.

### 1. Start the database

```sh
docker compose up -d
```

### 2. Start the catalog service

The first time only, create your local settings file:

```sh
cp services/catalog/.env.example services/catalog/.env
```

Then run the service. It reads `.env` from the folder you start it in:

```sh
cd services/catalog
go run .
```

It should log `connected to database`. If it logs `cannot connect to database`, PostgreSQL may still be starting, so wait a few seconds and try again.

A `DATABASE_URL` already set in your terminal is used instead of the one in `.env`. If your changes to `.env` seem to be ignored, run `unset DATABASE_URL`.

### 3. Check that it works

In a second terminal:

```sh
curl -i localhost:8080/api/health
```

It should return `200` and `{"status":"ok"}`. A `503` means the service is running but can't reach the database.

### 4. Start the frontend

```sh
cd web
pnpm install
pnpm dev
```

Then open <http://localhost:5173> for the store or <http://localhost:5173/admin> for the admin page.

### Stopping

Press Ctrl+C to stop the catalog service and the frontend. To stop the database:

```sh
docker compose down
```

This keeps your data. Adding `-v` deletes the data too.

## Commit messages

Commits and pull request titles follow [Conventional Commits](https://www.conventionalcommits.org), without a scope, for example `feat: add products endpoint`.

Turn on the local check once per clone:

```sh
git config core.hooksPath .githooks
```

GitHub Actions runs the same check on every pull request.
