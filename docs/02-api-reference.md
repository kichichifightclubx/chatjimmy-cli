# ChatJimmy CLI — API Reference (chatjimmy.ai)

**Version**: 0.1 (Draft)  
**Date**: 01 March 2026  
**Status**: Draft — Based on [chatjimmy-api](https://github.com/0xMH/chatjimmy-api) Python client

## 1. Base URL & Headers

| Item | Value |
|------|-------|
| Base URL | `https://chatjimmy.ai` |
| Content-Type | `application/json` |
| User-Agent | `chatjimmy-cli/1.0` (or version from `--version`) |
| Authentication | None required |

## 2. Endpoints

### 2.1 POST /api/chat

**Purpose**: Send chat messages and receive streaming or buffered response.

**Request body**:

```json
{
  "messages": [
    { "role": "user", "content": "Explain recursion" }
  ],
  "chatOptions": {
    "selectedModel": "llama3.1-8B",
    "systemPrompt": "You are a computer science tutor.",
    "topK": 8
  },
  "attachment": null
}
```

| Field | Type | Default | Description |
|-------|------|---------|-------------|
| `messages` | array | required | `[{role, content}]` — `role`: "user" \| "assistant" |
| `chatOptions.selectedModel` | string | `llama3.1-8B` | Model ID (single model available) |
| `chatOptions.systemPrompt` | string | `""` | System prompt |
| `chatOptions.topK` | int | 8 | Top-K sampling |
| `attachment` | object \| null | null | `{name, size, content}` for file context |

**Response**: Streaming `text/plain` or similar. Final chunk may contain stats:

```
<|stats|>{"prefill_tokens":42,"decode_tokens":120,"decode_rate":17000,...}<|/stats|>
```

**Stats fields** (from Python `Stats`):

| Field | Type | Description |
|-------|------|-------------|
| `prefill_tokens` | int | Input tokens processed |
| `prefill_rate` | float | Input speed (tokens/sec) |
| `decode_tokens` | int | Output tokens generated |
| `decode_rate` | float | Output speed (tokens/sec) |
| `total_tokens` | int | prefill + decode |
| `ttft` | float | Time to first token (seconds) |
| `total_time` | float | Total inference time |
| `roundtrip_time` | float | Network round trip (ms) |
| `done_reason` | string | e.g. `"stop"` |

### 2.2 GET /api/health

**Purpose**: Check server health.

**Response**:

```json
{
  "status": "ok",
  "nextjs": "...",
  "backend": "healthy",
  "backendStatus": 0,
  "backendDetails": {},
  "timestamp": "2026-03-01T12:00:00.000Z"
}
```

| Field | Description |
|-------|-------------|
| `status` | `"ok"` when healthy |
| `backend` | `"healthy"` when inference backend is up |
| `timestamp` | ISO timestamp |

**Healthy**: `status == "ok"` and `backend == "healthy"`.

### 2.3 GET /api/models

**Purpose**: List available models.

**Response**:

```json
{
  "data": [
    {
      "id": "llama3.1-8B",
      "object": "model",
      "created": 0,
      "owned_by": "Taalas Inc."
    }
  ]
}
```

## 3. Known Limits

| Limit | Value |
|-------|-------|
| Input (prefill) | ~6,064 tokens. Exceeding returns empty 200 with no error |
| Output | No hard cap; stops via EOS (~1,200–2,400 tokens typical) |
| Rate limiting | None observed (20 concurrent + 30 sequential tested) |

## 4. Stats Parsing (Streaming)

The Python client uses regex to extract stats from the final buffer:

```go
// Pseudocode for Go
// Pattern: <|stats|>{...}<|/stats|>
var statsRe = regexp.MustCompile(`<\|stats\|>([\s\S]+?)<\|/stats\|>$`)
if m := statsRe.FindStringSubmatch(buffer); len(m) > 1 {
    json.Unmarshal([]byte(m[1]), &stats)
}
```

Text content is everything before the `<|stats|>` block.

## 5. Error Handling

- **4xx/5xx**: Propagate HTTP status and body to user
- **Empty 200**: May indicate input exceeded prefill limit; treat as soft error
- **Timeout**: Default 30s; configurable via `--timeout` or env
