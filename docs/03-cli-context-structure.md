# ChatJimmy CLI — CLI Context Structure

**Version**: 0.1 (Draft)  
**Date**: 01 March 2026  
**Status**: Draft — Design phase

## 1. Cross-Platform Support

### 1.1 Target Platforms

| OS | Arch | Binary Name | Notes |
|----|------|-------------|-------|
| darwin | amd64 | `chatjimmy-darwin-amd64` | Intel Mac |
| darwin | arm64 | `chatjimmy-darwin-arm64` | Apple Silicon (M1/M2/M3) |
| linux | amd64 | `chatjimmy-linux-amd64` | x86_64 Linux |
| windows | amd64 | `chatjimmy-windows-amd64.exe` | Windows x64 |

### 1.2 Build Matrix (Go)

```bash
GOOS=darwin GOARCH=arm64 go build -o chatjimmy-darwin-arm64 ./cmd/chatjimmy
GOOS=darwin GOARCH=amd64 go build -o chatjimmy-darwin-amd64 ./cmd/chatjimmy
GOOS=linux GOARCH=amd64 go build -o chatjimmy-linux-amd64 ./cmd/chatjimmy
GOOS=windows GOARCH=amd64 go build -o chatjimmy-windows-amd64.exe ./cmd/chatjimmy
```

Use [goreleaser](https://goreleaser.com) for automated multi-platform builds and GitHub releases.

### 1.3 Constraints

- **No CGO**: Pure Go to avoid platform-specific build issues
- **Stdlib HTTP**: No platform-specific networking
- **Line endings**: Handle `\r\n` in interactive mode on Windows

---

## 2. Git Version Tag & ldflags

### 2.1 Version Source

Version is injected at build time via `-ldflags`:

```bash
VERSION=$(git describe --tags --always --dirty 2>/dev/null || echo "dev")
go build -ldflags "-s -w -X main.Version=${VERSION}" -o chatjimmy ./cmd/chatjimmy
```

### 2.2 main.go Snippet

```go
var Version = "dev"  // Overridden by ldflags

func init() {
    rootCmd.Version = Version
}
```

### 2.3 Tag Convention

- Semantic versioning: `v0.1.0`, `v1.0.0`
- Tag format: `vMAJOR.MINOR.PATCH`
- `git describe --tags --always` yields: `v0.1.0` or `v0.1.0-3-gabc1234` (dirty)

---

## 3. Cosign (Supply-Chain Security)

### 3.1 Signing Release Artifacts

Sign binaries and checksums with [cosign](https://docs.sigstore.dev/cosign/overview/):

```bash
# Sign the binary (keyless or key-based)
cosign sign-blob chatjimmy-darwin-arm64 --output-signature=chatjimmy-darwin-arm64.sig

# Or use goreleaser + cosign plugin for automated signing
```

### 3.2 Verification (User)

```bash
cosign verify-blob --signature chatjimmy-darwin-arm64.sig chatjimmy-darwin-arm64
```

### 3.3 Release Checklist

- [ ] Build with `-ldflags` for version
- [ ] Generate checksums (SHA256)
- [ ] Sign each binary + checksums with cosign
- [ ] Attach `.sig` files to GitHub Release

---

## 4. Startup Screen Logo

### 4.1 When Shown

- **Interactive mode** (`chatjimmy` with no args): Show logo + menu before REPL
- **Other commands**: No logo (e.g. `chatjimmy ask "..."` goes straight to output)

### 4.2 Logo Format

ASCII art or minimal banner; keep it compact (~5–8 lines). Example:

```
  ____ _       _   _ __  __ __  __ __  __
 / ___| |__   | | | |  \/  |  \/  |  \/  |
| |   | '_ \  | |_| | |\/| | |\/| | |\/| |
| |___| | | | |  _  | |  | | |  | | |  | |
 \____|_| |_| |_| |_|_|  |_|_|  |_|_|  |_|
     Taalas HC1 • ~17k tokens/sec
```

### 4.3 Placement

- Printed to stderr (so pipes don't capture it)
- Followed by version line and command menu
- Optional: `--no-logo` flag to skip

---

## 5. --version Flag

### 5.1 Behavior

```bash
$ chatjimmy --version
chatjimmy version 0.1.0 (v0.1.0)
```

Or with git describe:

```bash
$ chatjimmy --version
chatjimmy version 0.1.0 (v0.1.0-2-gabc1234-dirty)
```

### 5.2 Implementation (Cobra)

```go
rootCmd.Version = Version
// Cobra handles --version automatically when Version is set
```

---

## 6. Command Menu

### 6.1 Full Command List

| Command | Short | Description |
|---------|-------|-------------|
| `chatjimmy` | — | Start interactive REPL (default) |
| `chatjimmy ask <prompt> [--file PATH]` | `-f` | Single-turn question; optional file attachment |
| `chatjimmy chat [--system <prompt>] [--top-k N]` | — | Multi-turn chat (stdin or args) |
| `chatjimmy stream <prompt> [--file PATH]` | `-f` | Stream response; optional file attachment |
| `chatjimmy health` | — | Check API health |
| `chatjimmy models` | — | List available models |
| `chatjimmy --version` | `-v` | Print version |
| `chatjimmy --help` | `-h` | Show help |

### 6.2 Global Flags

| Flag | Short | Default | Description |
|------|-------|---------|-------------|
| `--base-url` | — | `https://chatjimmy.ai` | API base URL |
| `--timeout` | — | 30 | Request timeout (seconds) |
| `--no-stream` | — | false | Buffer full response before printing |
| `--stats` | — | false | Print inference stats (decode_rate, ttft, etc.) |
| `--no-logo` | — | false | Skip startup logo in interactive mode |
| `--json` | — | false | Output machine-readable JSON (see §6.5) |

### 6.3 Interactive Mode Menu (Startup)

When user runs `chatjimmy` with no args, after logo:

```
Commands:
  ask <prompt>     Single question
  chat             Multi-turn (history in session)
  stream <prompt>  Stream tokens
  health           Check API
  models           List models
  clear / /clear   Reset conversation
  exit / quit      Exit

chatjimmy> _
```

### 6.4 Cobra Structure

```go
rootCmd := &cobra.Command{
    Use:   "chatjimmy",
    Short: "CLI for chatjimmy.ai (Taalas HC1 inference)",
    Long:  "Unofficial CLI for chatjimmy.ai — Llama 3.1 8B at ~17k tokens/sec. No auth required.",
    RunE:  runInteractive,
}

rootCmd.AddCommand(askCmd, chatCmd, streamCmd, healthCmd, modelsCmd)
```

### 6.5 --json Output

When `--json` is set, commands emit structured JSON to stdout instead of human-readable text. Use for scripting and tooling.

| Command | Without `--json` | With `--json` |
|---------|------------------|---------------|
| `health` | Pretty-printed status line | Raw API response JSON |
| `models` | Table or list | Raw API response JSON (`{"data": [...]}`) |
| `ask` | Plain text response | `{"content": "...", "stats": {...}}` |
| `stream` | Token-by-token text | NDJSON: one JSON object per chunk or final stats |
| `--version` | `chatjimmy version 0.1.0` | `{"version":"0.1.0","binary":"chatjimmy"}` |

- JSON is written to stdout; logs/errors remain on stderr.
- When `--json` is used, suppress logo and other non-JSON output.

### 6.6 One-Line Mode (Non-Interactive)

For one-shot prompts without entering interactive mode, use `ask` or `stream`:

```bash
# Single-turn (buffered or streaming)
chatjimmy ask "What is recursion?"

# Streaming response
chatjimmy stream "Write a haiku"
```

**Note**: Running `chatjimmy` with no subcommand always starts the interactive REPL; it does not accept a prompt as a positional argument. Use `ask` or `stream` for one-line usage.

**Stdin**: `ask` accepts `-` to read the prompt from stdin:

```bash
echo "What is recursion?" | chatjimmy ask -
```

### 6.7 File Attachment (--file / -f)

Attach a text file as context for `ask` and `stream`. The file content is sent to the API as an attachment alongside your prompt.

```bash
# Summarize a file
chatjimmy ask "Summarize this document" --file doc.txt

# Stream response with file context
chatjimmy stream "What are the key points?" -f report.md
```

The API expects `{name, size, content}` (see [02-api-reference](02-api-reference.md)). Text files are read as UTF-8. Respects the ~6,064 prefill token limit.

---

## 7. Summary Checklist

| Item | Status |
|------|--------|
| Cross-platform (darwin/linux/windows, amd64/arm64) | Design |
| Git version via ldflags | Design |
| Cosign signing for releases | Design |
| Startup logo (interactive only) | Design |
| `--version` flag | Design |
| Command menu (help + interactive) | Design |
| `--json` output for scripting | Design |
| `--file` / `-f` attachment for ask/stream | Implemented |
