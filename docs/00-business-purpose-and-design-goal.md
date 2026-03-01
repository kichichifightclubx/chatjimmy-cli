# ChatJimmy CLI — Business Purpose & Design Goal

**Version**: 0.1 (Draft)  
**Date**: 01 March 2026  
**Status**: Draft — Design phase

## 1. Business Purpose

### 1.1 Problem Statement

Developers and power users need **easy, scriptable access** to the [chatjimmy.ai](https://chatjimmy.ai) API — a high-speed inference demo running Llama 3.1 8B on Taalas HC1 silicon (~17,000 tokens/sec). The existing [chatjimmy-api](https://github.com/0xMH/chatjimmy-api) Python wrapper is library-oriented; there is no **CLI-first** experience for:

- One-off prompts from the terminal
- Interactive REPL sessions
- Shell scripting and automation
- CI/CD or pipeline integration

### 1.2 Target Users

| User Type | Use Case |
|-----------|----------|
| **Developers** | Quick answers, code snippets, debugging help without leaving the terminal |
| **DevOps / SRE** | Scripted prompts for log analysis, incident summaries, config generation |
| **Power users** | Interactive chat sessions with fast inference (no API key required) |
| **Automation** | Pipes, heredocs, and batch prompting in scripts |

### 1.3 Value Proposition

- **Zero friction**: No authentication, no API key, no rate limiting observed
- **Fast inference**: Taalas HC1 hardware at ~17k tokens/sec
- **Single binary**: Go-based CLI — cross-platform, easy install, no runtime deps
- **Scriptable**: Designed for pipes, heredocs, and automation

## 2. Design Goals

### 2.1 Primary Goals

| Goal | Rationale |
|------|------------|
| **CLI-first UX** | One command to ask, one command to chat; minimal cognitive load |
| **Cross-platform** | macOS, Linux, Windows — single binary via Go |
| **Production-grade packaging** | Git version tags, cosign-signed releases, reproducible builds |
| **Discoverability** | Clear `--help`, `--version`, startup logo, command menu |
| **Feature parity with Python API** | Ask, chat, stream, health, models, attachments |

### 2.2 Secondary Goals

| Goal | Rationale |
|------|------------|
| **Agent skill set** | Cursor/IDE agent skill for chatjimmy-cli usage patterns |
| **Consistency with morpheum-labs CLIs** | Align with [deepseek-cli](https://github.com/morpheum-labs/deepseek-cli), filebase-cli, filebrowser-cli patterns |
| **Extensibility** | Easy to add new commands (e.g., `attach`, `config`) without breaking UX |

### 2.3 Non-Goals (Out of Scope)

| Non-Goal | Reason |
|----------|--------|
| Python/Rust implementations | Go-only for simplicity and cross-platform consistency |
| Authentication layer | chatjimmy.ai API has no auth; keep it simple |
| Local model support | Unlike deepseek-cli, chatjimmy is cloud-only (Taalas HC1) |
| Multi-model switching | Single model (llama3.1-8B) available; no model selection needed for v1 |

## 3. Success Criteria

- [ ] `chatjimmy ask "prompt"` returns response in &lt;5s for typical prompts
- [ ] `chatjimmy` (no args) starts interactive REPL with startup logo
- [ ] `chatjimmy --version` prints semantic version + git tag
- [ ] Cross-platform builds (darwin/amd64, darwin/arm64, linux/amd64, windows/amd64)
- [ ] Cosign-signed release artifacts for supply-chain security
- [ ] Agent skill enables Cursor to suggest chatjimmy-cli usage when appropriate

## 4. References

- [chatjimmy-api](https://github.com/0xMH/chatjimmy-api) — Python wrapper (API surface reference)
- [chatjimmy.ai](https://chatjimmy.ai) — Public demo by Taalas
- [deepseek-cli](https://github.com/morpheum-labs/deepseek-cli) — Go CLI reference (cobra, config, commands)
- [Taalas](https://taalas.com) — HC1 inference provider
