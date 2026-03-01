---
name: chatjimmy-cli
description: Use chatjimmy-cli for fast, no-auth prompting against chatjimmy.ai (Taalas HC1, ~17k tokens/sec). Use when the user wants terminal prompts, scripted AI responses, one-line command prompts, or quick inference without API keys.
---

# ChatJimmy CLI

## Quick Start

**One-line prompts** (use `ask` or `stream`; bare `chatjimmy` always goes interactive):
```bash
chatjimmy ask "What is recursion?"
chatjimmy stream "Write a haiku"
```

Interactive mode:
```bash
chatjimmy
```

Streaming:
```bash
chatjimmy stream "Write a haiku about code"
```

## Commands

| Command | Description |
|---------|-------------|
| `chatjimmy ask <prompt>` | Single-turn; one-line prompt; prints response |
| `chatjimmy stream <prompt>` | One-line prompt; stream tokens |
| `chatjimmy` | Interactive REPL |
| `chatjimmy health` | Check API |
| `chatjimmy models` | List models |

**One-line mode**: Use `ask` or `stream` for one-shot prompts. Bare `chatjimmy` (no subcommand) always starts the interactive REPL and does not accept a prompt as an argument.

## Piping & Stdin

```bash
echo "What is recursion?" | chatjimmy ask -
```

## Flags

- `--system <prompt>` — System prompt
- `--file` / `-f` — Attach text file as context (ask, stream)
- `--stats` — Print inference stats (decode_rate, ttft)
- `--timeout N` — Timeout in seconds (default 30)

## File Attachment

```bash
chatjimmy ask "Summarize this" --file doc.txt
chatjimmy stream "Key points?" -f report.md
```

## Limits

- Input: ~6,064 tokens
- No auth; public API
