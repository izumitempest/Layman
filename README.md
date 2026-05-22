# DVN / Layman

**DVN** (`.dvn` files) is an English-like programming language. The **Layman** toolchain transpiles DVN to Go and runs or compiles it with the Go toolchain.

## Prerequisites

- [Go](https://go.dev/dl/) 1.22+ (see `go.mod` for the version used in this repo)
- `go` must be on your `PATH` for `layman run` and `layman build`

## Quick start

```bash
git clone <repo-url>
cd DVN
go build -o layman .
./layman run tests/hello.dvn
```

## Commands

| Command | Description |
|---------|-------------|
| `layman run <file.dvn>` | Transpile and execute via `go run` |
| `layman build <file.dvn>` | Transpile and produce a native binary (requires Go at build time) |
| `layman fmt <file.dvn> [-w]` | Format (and optionally overwrite) a `.dvn` file |
| `layman lsp` | Language server on stdio (for editors) |
| `layman test` | Run integration tests under `tests/` |

Writing in plain English: [docs/SYNTAX.md](docs/SYNTAX.md) · Readability review: [docs/READABILITY.md](docs/READABILITY.md)

Editor support (VS Code): diagnostics, completion, go-to-definition, hover help, and AST-based formatting via `layman lsp`.

## Project layout

| Path | Purpose |
|------|---------|
| `lexer/`, `parser/` | Tokenizer and AST |
| `compiler/` | Linker, transpiler, formatter, type inference |
| `lsp/` | Language Server Protocol implementation |
| `tests/` | Example and regression `.dvn` scripts |
| `dvn-vscode/` | VS Code / Cursor extension |
| `landing-page/` | Marketing site (Vite + React) |
| `legacy_python/` | Deprecated Python implementation |

## Development

```bash
go test ./...
go build -o layman .
./layman test
./scripts/smoke_test.sh ./layman
```

Debug a single file through the pipeline:

```bash
go run ./cmd/debug_compile tests/hello.dvn
```

### Cursor / VS Code extension

**Installed locally** (from this repo):

```bash
go build -o layman .
cd dvn-vscode && npx @vscode/vsce package --allow-missing-repository
cursor --install-extension dvn-vscode/layman-lang-1.0.1.vsix --force
```

Reload the window (`Ctrl+Shift+P` → **Developer: Reload Window**), then open **`demo/showcase.dvn`**.

| Feature | How to try it |
|---------|----------------|
| **Syntax colors** | Open any `.dvn` file — keywords, strings, comments are colored |
| **Hover** | Hover over `say`, `set`, `how`, `if`, or a variable name |
| **Format** | `Shift+Alt+F` or save (format on save is enabled in `.vscode/settings.json`) |
| **Diagnostics** | In `showcase.dvn`, change `finish` to `finsh` — squiggle + Problems panel |
| **Completion** | `Ctrl+Space` after `set ` or `how to ` |
| **Go to definition** | F12 on `greet` after it is defined |

Workspace setting **`layman.languageServerPath`** points at `./layman` (build it first).

## Installation

Build locally and copy to your path, or use the install scripts (they expect GitHub release assets named `layman-linux-x86_64`, `layman-macos-x86_64`, `layman-windows.exe`).

```bash
go build -o layman .
sudo cp layman /usr/local/bin/
```

## Known limitations

See [docs/LIMITATIONS.md](docs/LIMITATIONS.md) for design flaws, naming inconsistencies, and a suggested improvement roadmap.

## License

Add a license file if you plan to distribute releases publicly.
