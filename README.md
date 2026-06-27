# fileToProject

Clean-architecture MCP provider and safe agent tool for filesystem tree workflows.

## CLI

Legacy CLI entry:

```bash
go run ./cmd -mode 0 -input example.txt -output . -workspace .
go run ./cmd -mode 1 -path . -workspace .
```

New dedicated CLI entry:

```bash
go run ./cmd/cli -mode 0 -input example.txt -output . -workspace .
go run ./cmd/cli -mode 1 -path . -workspace .
```

## Server

Run server:

```bash
go run ./cmd/server -listen :8080 -workspace .
```

Main read endpoints:

- `GET /mcp/v1/manifest?root=.&page=1&limit=100`
- `GET /mcp/v1/tree?root=.`
- `GET /mcp/v1/files/{encoded-path}?offset=0&length=65536`
- `GET /mcp/v1/preview/{encoded-path}?lines=200`

Agent endpoints:

- `POST /agent/v1/dry-run`
- `POST /agent/v1/plan`
- `POST /agent/v1/execute` (`confirm=true` required)
- `GET /agent/v1/status/{plan_id}`
- `GET /agent/v1/operations/{plan_id}/audit`

## Security defaults

- Workspace-root sandbox enforced for all filesystem operations.
- Deny-list blocks sensitive paths such as `.git` and `.env`.
- API key auth supported through `FILETOPROJECT_API_KEYS`.
- Per-client rate limiting and max request body size middleware included.

## Docker

```bash
docker build -t filetoproject .
docker run --rm -p 8080:8080 -e FILETOPROJECT_WORKSPACE=/workspace -v "$PWD":/workspace filetoproject
```