# ChatJimmy CLI — Architecture Overview

**Version**: 0.1 (Draft)  
**Date**: 01 March 2026  
**Status**: Draft — Design phase

## 1. High-Level Architecture

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                        CHATJIMMY CLI                                        │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                              │
│  ┌──────────────────────┐     User input (stdin / args)                     │
│  │  CLI LAYER            │◄──────────────────────────────────────────────────│
│  │  (cobra, flags)       │     chatjimmy ask "..."                            │
│  ├──────────────────────┤     chatjimmy chat [...]                          │
│  │ - Root command        │     chatjimmy (interactive)                        │
│  │ - ask, chat, stream   │                                                    │
│  │ - health, models      │     ┌──────────────────────┐                       │
│  │ - --version, --help   │     │  CLIENT LAYER        │                       │
│  └──────────┬───────────┘     │  (HTTP client)      │                       │
│             │                 ├──────────────────────┤                       │
│             │  commands       │ - POST /api/chat     │                       │
│             │  invoke        │ - GET  /api/health   │                       │
│             │                 │ - GET  /api/models  │                       │
│             │                 └──────────┬───────────┘                       │
│             │                            │                                    │
│             │                 ┌──────────▼───────────┐                       │
│             │                 │  chatjimmy.ai API   │     HTTPS               │
│             │                 │  (Taalas HC1)       │◄────────────────────────│
│             │                 └─────────────────────┘                       │
│                                                                              │
└─────────────────────────────────────────────────────────────────────────────┘
```

## 2. Component Responsibilities

| Component | Path | Responsibility |
|-----------|------|----------------|
| **CLI** | `cmd/chatjimmy/` | Cobra root + subcommands; flag parsing; startup logo; version |
| **Commands** | `internal/commands/` | `ask`, `chat`, `stream`, `health`, `models`, `interactive` |
| **Client** | `internal/client/` | HTTP client; request/response types; streaming |
| **Config** | `internal/config/` | Base URL, timeout, env vars |

## 3. Data Flow

### 3.1 Ask (Single Turn) — One-Line Mode

One-shot prompts use `ask` or `stream`; bare `chatjimmy` always starts interactive REPL.

```
User: chatjimmy ask "What is recursion?"
  → CLI parses args
  → commands.Ask("What is recursion?")
  → client.Chat(messages=[{role:"user", content:"..."}])
  → POST https://chatjimmy.ai/api/chat
  → Parse streaming response; extract text + stats
  → Print to stdout
```

### 3.2 Interactive Mode

```
User: chatjimmy
  → Show startup logo + menu
  → REPL loop: read line → client.Chat(append to messages) → print
  → Maintain conversation history in memory
```

### 3.3 Stream Mode

```
User: chatjimmy stream "Write a haiku"
  → POST /api/chat (stream=true)
  → Iterate chunks; print to stdout as received
  → Parse <|stats|>...</|/stats|> at end for stats
```

## 4. Package Layout (Go)

```
chatjimmy-cli/
├── cmd/
│   └── chatjimmy/
│       └── main.go              # Entry; cobra root; flags
├── internal/
│   ├── client/
│   │   ├── client.go            # HTTP client, Chat, ChatStream, Health, Models
│   │   └── types.go             # ChatResponse, Stats, HealthStatus, Model
│   ├── commands/
│   │   ├── ask.go
│   │   ├── chat.go
│   │   ├── stream.go
│   │   ├── health.go
│   │   ├── models.go
│   │   └── interactive.go
│   └── config/
│       └── config.go            # BaseURL, Timeout, env
├── pkg/
│   └── ui/
│       └── logo.go              # Startup ASCII art / banner
├── Makefile
├── go.mod
├── .goreleaser.yml              # Cross-platform builds
└── docs/
    └── ...
```

## 5. Dependencies (Go)

| Package | Purpose |
|---------|---------|
| `github.com/spf13/cobra` | CLI framework |
| `net/http` | HTTP client (stdlib) |
| `encoding/json` | Request/response serialization |
| `github.com/fatih/color` (optional) | Colored output |
| `bufio`, `os`, `fmt` | I/O, REPL |

## 6. Build & Release Pipeline

```
Source (main)
  → go build -ldflags "-X main.Version=$(git describe --tags)"
  → goreleaser (darwin/amd64, darwin/arm64, linux/amd64, windows/amd64)
  → cosign sign-blob (optional, for supply-chain)
  → GitHub Release + artifacts
```

## 7. Design Principles

1. **Thin CLI**: CLI layer is thin; logic lives in `client` and `commands`
2. **No auth**: No API key handling; chatjimmy.ai is public
3. **Streaming by default for long responses**: Optional `--no-stream` for buffered
4. **Stats on demand**: `--stats` flag to print decode_rate, ttft, etc.
5. **Cross-platform**: Use only stdlib + minimal deps; avoid CGO
