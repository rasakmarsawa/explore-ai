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
