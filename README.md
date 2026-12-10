# CRUD de Usuários - Em memória

Validate and manage user profiles in memory.

## Run locally

With Go 1.25 or newer, run `go test -race ./...` and `go run .`.

Use GET or POST on http://127.0.0.1:8080/users with JSON such as `{"first_name":"Alex","last_name":"Doe","biography":"Writes software and tests."}`. GET, PUT and DELETE use the item ID as a path segment.

## Project structure

The internal domain owns validation. Application services depend on a repository interface. Storage and HTTP packages implement the outer boundaries.

## Verification

Run `go test -race ./...` and `go vet ./...`.
