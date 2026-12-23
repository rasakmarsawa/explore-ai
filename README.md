# explore-ai

Go Gin backend with health check and OpenRouter chat proxy endpoints.

## Endpoints

| Method | Path | Description |
|--------|------|-------------|
| `GET` | `/health` | Health check returning `{"status":"ok"}` |
| `POST` | `/ask` | Proxies a message to OpenRouter free model and returns the assistant reply |

## Run

```bash
cd backend
cp .env.example .env
# edit .env and set your OPENROUTER_API_KEY
go run .
```

Then:

```bash
curl http://localhost:8080/health
curl -X POST http://localhost:8080/ask -H 'Content-Type: application/json' -d '{"message":"hello"}'
```

## Project config

- `.gitignore` — ignores sensitive files and build artifacts
- `AGENTS.md` — agent rules (keep it simple, never read `.env`, update `contract.md` on API changes)
- `contract.md` — API contract for all endpoints
