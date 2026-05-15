# dz-pixel-collect

Pixel ingestion API (the hot path). Receives `GET /p?u=USER&e=EVENT`, returns a 1×1 transparent GIF, and fire-and-forgets the event to a Redis Stream (`pixel:events:stream`).

The `dz-pixel-worker` service consumes that stream and writes events to ClickHouse + Postgres.

## Environment Variables

| Variable | Default | Purpose |
|---|---|---|
| `PORT` | `8080` | HTTP port |
| `REDIS_HOST` | `localhost` | Redis hostname |
| `REDIS_PORT` | `6379` | Redis port |
| `REDIS_PASSWORD` | — | Redis password (from Secrets Manager in prod) |
| `APP_VERSION` | `dev` | Injected at build time |

## Local dev

```bash
docker run --rm -p 6379:6379 redis:7
go run .
curl "http://localhost:8080/p?u=test123&e=pageview" -o /dev/null -w "%{http_code}\n"
# Expect: 200
```

## Endpoints

- `GET /healthz` → 200 JSON status
- `GET /p?u=USER&e=EVENT` → 200 with 1×1 GIF
- `GET /` → readiness banner

## Deploy

Push to `main` → GitHub Actions builds and deploys to ECS automatically.
