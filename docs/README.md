# ChatJimmy CLI — Design Documentation

**Status**: Draft  
**Date**: 01 March 2026

Golang-based CLI for [chatjimmy.ai](https://chatjimmy.ai) — Taalas HC1 inference (~17k tokens/sec, no auth). Design follows patterns from [deepseek-cli](https://github.com/morpheum-labs/deepseek-cli), [filebase-cli](https://github.com/morpheum-labs/filebase-cli), [filebrowser-cli](https://github.com/morpheum-labs/filebrowser-cli), and [chatjimmy-api](https://github.com/0xMH/chatjimmy-api).

---

## Document Index

**Start here**: [00-business-purpose-and-design-goal.md](00-business-purpose-and-design-goal.md) for scope and goals, then [03-cli-context-structure.md](03-cli-context-structure.md) for implementation details.

| # | Document | Description |
|---|----------|-------------|
| **00** | [00-business-purpose-and-design-goal.md](00-business-purpose-and-design-goal.md) | Business purpose, design goals, success criteria |
| **01** | [01-overview.md](01-overview.md) | Architecture overview, component layout, data flow |
| **02** | [02-api-reference.md](02-api-reference.md) | chatjimmy.ai API (endpoints, request/response, stats parsing) |
| **03** | [03-cli-context-structure.md](03-cli-context-structure.md) | Cross-platform, version tag, cosign, logo, commands |
| **04** | [04-agent-skill-set.md](04-agent-skill-set.md) | Cursor agent skill for chatjimmy-cli usage |

---

## Quick Reference

### Commands (Planned)

| Command | Description |
|---------|-------------|
| `chatjimmy` | Interactive REPL |
| `chatjimmy ask <prompt>` | Single-turn question |
| `chatjimmy chat` | Multi-turn chat |
| `chatjimmy stream <prompt>` | Stream response |
| `chatjimmy health` | Check API health |
| `chatjimmy models` | List models |
| `chatjimmy --version` | Print version |

### One-Line Prompts

Use `ask` or `stream` for one-shot prompts. Bare `chatjimmy` always starts interactive mode.

```bash
chatjimmy ask "What is recursion?"
chatjimmy stream "Write a haiku"
echo "prompt" | chatjimmy ask -
```

### File Attachment

Attach a text file as context with `--file` / `-f`:

```bash
chatjimmy ask "Summarize this" --file doc.txt
chatjimmy stream "Key points?" -f report.md
```

### References

- [chatjimmy-api](https://github.com/0xMH/chatjimmy-api) — Python API wrapper
- [chatjimmy.ai](https://chatjimmy.ai) — Public demo
- [Taalas](https://taalas.com) — HC1 inference provider
- [deepseek-cli](https://github.com/morpheum-labs/deepseek-cli) — Go CLI reference (cobra, config, commands)
- [filebase-cli](https://github.com/morpheum-labs/filebase-cli) — CLI structure reference
- [filebrowser-cli](https://github.com/morpheum-labs/filebrowser-cli) — CLI structure reference
