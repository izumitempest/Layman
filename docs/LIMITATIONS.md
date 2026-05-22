# Limitations and roadmap

## Architectural (unchanged)

- **`layman run` / `build` require Go** on the machine — the CLI transpiles to Go, then invokes `go run` / `go build`.
- **Runtime typing** uses `interface{}`; some errors appear as panics at run time.
- **Naming:** repo `DVN`, module/binary `layman`, extension `dvn`.

## Tooling status

| Feature | Status |
|---------|--------|
| CI + `layman test` | Done |
| arm64 release binaries | Done |
| Plain-English parse/lexer errors | Done (`plainerrors/`) |
| AST formatter (`PrettyPrint`) | Done (falls back to legacy if parse fails) |
| LSP diagnostics | Done |
| LSP completion | Done (keywords + local defs) |
| LSP go-to-definition | Done (functions + variables) |
| LSP hover | Done (plain-English hints) |
| Landing page examples | Done (Layman English style) |
| Legacy Python | Marked archived (`legacy_python/ARCHIVED.md`) |

## Still open

1. **LSP rename** and workspace-wide symbol search.
2. **Split `compiler.go`** into prelude / transpiler packages.
3. **Bundle Go** or ship prebuilt runtimes for users without Go installed.
4. **Transpiler:** fix remaining edge cases (inline JSON in strings — mostly fixed; complex `check` blocks in pretty-print).

## Skipped integration tests

See `tests/test_manifest.json` — interactive (`ask`), network (`fetch`), and library-only modules (`math.dvn`, `string_utils.dvn`).
