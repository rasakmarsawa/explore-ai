# API Contract

Base URL: `http://localhost:8080`

## GET /health
Health check endpoint.

**Method:** `GET`

**Request body:** none

**Request parameters:** none

**Response body:**
```json
{
  "status": "ok"
}
```

**Response status:** `200 OK`

---

## POST /ask
Sends a message to OpenRouter (free model) and returns the assistant's reply.

**Method:** `POST`

**Request body:**
```json
{
  "message": "Explain dependency injection in Golang."
}
```

| Parameter | Type   | Required | Description               |
|-----------|--------|----------|---------------------------|
| message   | string | Yes      | User message to forward   |

**Behavior:** if `message` contains the word "sales" (case-insensitive), the handler first fetches data from `GET /sales` and includes it in the prompt sent to OpenRouter.

**Request headers:**
| Header           | Value                       |
|------------------|-----------------------------|
| Content-Type     | application/json            |

**Response body:** plain text containing `choices[0].message.content` from OpenRouter.

**Response status:**
- `200 OK` — returns the assistant message text
- `400 Bad Request` — invalid request body
- `500 Internal Server Error` — `OPENROUTER_API_KEY` not set
- `502 Bad Gateway` — upstream request failed or no choices returned

**Environment variable required:** `OPENROUTER_API_KEY`

---

## GET /sales
Returns hardcoded sales rows.

**Method:** `GET`

**Request body:** none

**Request parameters:** none

**Response body:**
```json
[
  {
    "date": "2026-01-01",
    "customer_id": "C001",
    "customer_name": "Alice",
    "sales_total": 120.5
  },
  {
    "date": "2026-01-02",
    "customer_id": "C002",
    "customer_name": "Bob",
    "sales_total": 85.0
  },
  {
    "date": "2026-01-03",
    "customer_id": "C003",
    "customer_name": "Carol",
    "sales_total": 200.0
  }
]
```

| Field | Type | Description |
|-------|------|-------------|
| date | string | Sale date |
| customer_id | string | Customer ID |
| customer_name | string | Customer name |
| sales_total | number | Sales total |

**Response status:** `200 OK`

---

## POST /ask_with_tools
Same as `/ask`, but uses OpenRouter tool calling. If the AI requests a tool call (e.g., `get_sales`), the backend executes the tool directly in-process (without hitting the HTTP API) and feeds the result back to OpenRouter for the final answer.

**Method:** `POST`

**Request body:**
```json
{
  "message": "Show me the sales data."
}
```

| Parameter | Type   | Required | Description               |
|-----------|--------|----------|---------------------------|
| message   | string | Yes      | User message to forward   |

**Behavior:**
1. Sends the message to OpenRouter with a `get_sales` tool definition.
2. If OpenRouter returns `tool_calls`, the backend executes the matching tool directly (e.g., `generateSalesRows()` for `get_sales`) without making an HTTP call to `/sales`.
3. The tool result is sent back to OpenRouter as a follow-up message.
4. The final answer from OpenRouter is returned.

**Request headers:**
| Header           | Value                       |
|------------------|-----------------------------|
| Content-Type     | application/json            |

**Response body:** plain text containing the final assistant message from OpenRouter.

**Response status:**
- `200 OK` — returns the assistant message text
- `400 Bad Request` — invalid request body
- `500 Internal Server Error` — `OPENROUTER_API_KEY` not set
- `502 Bad Gateway` — upstream request failed or no choices returned

**Environment variable required:** `OPENROUTER_API_KEY`
