# explore-ai

Go Gin backend with health check, OpenRouter chat proxy, and sales data endpoints.

## Endpoints

| Method | Path | Description |
|--------|------|-------------|
| `GET` | `/health` | Health check returning `{"status":"ok"}` |
| `POST` | `/ask` | Proxies a message to OpenRouter free model; if message contains "sales", fetches data from `/sales` and includes it in the prompt |
| `GET` | `/sales` | Returns 100 hardcoded sales rows (`date`, `customer_id`, `customer_name`, `sales_total`) |
| `POST` | `/ask_with_tools` | Proxies to OpenRouter with tool calling; if AI requests `get_sales` tool, backend executes it directly in-process and returns final answer |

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
curl -X POST http://localhost:8080/ask -H 'Content-Type: application/json' -d '{"message":"show me sales data"}'
curl http://localhost:8080/sales
curl -X POST http://localhost:8080/ask_with_tools -H 'Content-Type: application/json' -d '{"message":"show me sales data"}'
```

## Project config

- `.gitignore` — ignores sensitive files and build artifacts
- `AGENTS.md` — agent rules (keep it simple, never read `.env`, update `contract.md` on API changes, push to /dev branch only)
- `contract.md` — API contract for all endpoints
