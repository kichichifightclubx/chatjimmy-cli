# ChatJimmy CLI — Agent Skill Set

**Version**: 0.1 (Draft)  
**Date**: 01 March 2026  
**Status**: Draft — For Cursor/IDE agent integration

## 1. Purpose

Provide a Cursor Agent Skill that teaches the AI when and how to use `chatjimmy-cli` for:
- Quick prompts from the terminal
- Interactive chat sessions
- Streaming responses
- File attachment as context (--file)
- Health checks and model listing

## 2. Skill Metadata

```yaml
---
name: chatjimmy-cli
description: Use the chatjimmy-cli tool for fast, no-auth prompting against chatjimmy.ai (Taalas HC1, ~17k tokens/sec). Use when the user wants to run prompts from the terminal, script AI responses, or needs quick inference without API keys. Covers ask, chat, stream, health, models commands.
---
```

## 3. Instructions

### 3.1 When to Use

- User asks to "prompt chatjimmy" or "ask chatjimmy"
- User wants a quick AI response from the terminal
- User needs to script or pipe prompts
- User wants **one-line command prompts** (use `ask` or `stream`, not bare `chatjimmy`)
- User mentions "chatjimmy" or "Taalas HC1"
- User wants fast inference without API key setup

### 3.2 When NOT to Use

- User has DeepSeek/Ollama/other model preference
- User needs local/offline inference
- User requires authentication or private API
- User asks for code that calls chatjimmy.ai via HTTP directly (suggest chatjimmy-cli instead)

### 3.3 Command Reference

| Task | Command |
|------|---------|
| **One-line prompt** (single-turn) | `chatjimmy ask "What is recursion?"` |
| **One-line prompt** (streaming) | `chatjimmy stream "Write a haiku"` |
| Interactive session | `chatjimmy` (then type prompts) |
| With system prompt | `chatjimmy ask "Explain X" --system "You are a tutor"` |
| **With file context** | `chatjimmy ask "Summarize this" --file doc.txt` |
| Show stats | `chatjimmy ask "Hi" --stats` |
| Health check | `chatjimmy health` |
| List models | `chatjimmy models` |

**One-line mode**: Use `ask` or `stream` for one-shot prompts. Bare `chatjimmy` (no subcommand) always starts the interactive REPL and does not accept a prompt as an argument.

### 3.4 Piping & Scripting

```bash
# Pipe prompt from file
cat prompt.txt | chatjimmy ask -

# Heredoc
chatjimmy ask <<EOF
Summarize this concept: ...
EOF
```

### 3.5 File Attachment

```bash
# Attach a text file as context (--file / -f)
chatjimmy ask "Summarize this document" --file doc.txt
chatjimmy stream "What are the key points?" -f report.md
```

Text files are read as UTF-8 and sent to the API. Respects the ~6,064 prefill token limit.

### 3.6 Known Limits

- Input: ~6,064 prefill tokens
- Output: ~1,200–2,400 tokens typical (EOS)
- No auth; public API; may change or go offline

## 4. Skill File Structure

```
.cursor/skills/chatjimmy-cli/
├── SKILL.md           # Main instructions (this content)
└── reference.md       # Optional: full CLI docs link
```

## 5. SKILL.md (Full Draft)

```markdown
---
name: chatjimmy-cli
description: Use chatjimmy-cli for fast, no-auth prompting against chatjimmy.ai (Taalas HC1, ~17k tokens/sec). Use when the user wants terminal prompts, scripted AI responses, or quick inference without API keys.
---

# ChatJimmy CLI

## Quick Start

**One-line prompts** (use `ask` or `stream`; bare `chatjimmy` always goes interactive):
\`\`\`bash
chatjimmy ask "What is recursion?"
chatjimmy stream "Write a haiku"
\`\`\`

Interactive mode:
\`\`\`bash
chatjimmy
\`\`\`

Streaming:
\`\`\`bash
chatjimmy stream "Write a haiku about code"
\`\`\`

## Commands

| Command | Description |
|---------|-------------|
| `chatjimmy ask <prompt>` | Single-turn; prints response |
| `chatjimmy` | Interactive REPL |
| `chatjimmy stream <prompt>` | Stream tokens |
| `chatjimmy health` | Check API |
| `chatjimmy models` | List models |

## Flags

- `--system <prompt>` — System prompt
- `--file` / `-f` — Attach text file as context (ask, stream)
- `--stats` — Print inference stats (decode_rate, ttft)
- `--timeout N` — Timeout in seconds (default 30)

## File Attachment

\`\`\`bash
chatjimmy ask "Summarize this" --file doc.txt
chatjimmy stream "Key points?" -f report.md
\`\`\`

## Limits

- Input: ~6,064 tokens
- No auth; public API
```

## 6. Integration with Design Docs

- **00-business-purpose**: Justifies skill scope
- **02-api-reference**: Backs command behavior
- **03-cli-context-structure**: Command menu aligns with skill

## 7. Maintenance

- Update skill when new commands are added
- Keep `--stats` and limits in sync with API
- Add examples for new use cases
