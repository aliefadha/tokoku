# Tokoku

An ecommerce app built to learn Go, Svelte, and microservices.

## Architecture

```
Browser → SvelteKit (:5173) → catalog (:8080)
```

SvelteKit fetches from the backend on the server, so the browser never calls the Go services directly.

| Folder | What it is | Port |
|---|---|---|
| web/ | SvelteKit storefront | 5173 |
| services/ | Go service for backend | 8080 |

Each service in `services/` is its own Go module, so it can be built and deployed independently.

## Requirements

- Go 1.26.2 or newer
- Node.js 22.19 or newer (22.x)
- pnpm 10.15.1 or newer (10.x)

## Running locally

Start the catalog service:

```sh
cd services/catalog
go run .
```

In a second terminal, start the frontend:

```sh
cd web
pnpm install
pnpm dev
```



## Commit messages

Commits and pull request titles follow [Conventional Commits](https://www.conventionalcommits.org), without a scope, for example `feat: add products endpoint`.

Turn on the local check once per clone:

```sh
git config core.hooksPath .githooks
```

GitHub Actions runs the same check on every pull request.
