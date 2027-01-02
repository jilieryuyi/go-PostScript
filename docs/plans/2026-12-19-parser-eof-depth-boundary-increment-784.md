# Increment 784 — EOF sentinel and nesting-depth boundary matrix

- [x] Archive this plan before implementation on main.
- [x] Add fuzz targets to existing `parser/parser_test.go`; do not create a new test file.
- [x] Cover empty token streams, one EOF, repeated EOF, and ordinary objects followed by repeated EOF; assert stable diagnostics and cursor state.
- [x] Exercise nested composite depth immediately below, at, and above configured maxDepth; assert successful parse or exact depth error, rollback, and depth restoration.
- [x] Cover failure in one top-level composite followed by a valid composite in the same token stream; confirm parser-level all-or-nothing behavior and cached error stability.
- [x] Kept production code unchanged; this increment adds coverage only.
- [ ] Run gofmt, focused fuzz, `go test ./parser`, `go test ./...`, race, and vet when a runnable Go environment is available; do not claim unexecuted checks passed.
- [x] Record CI results independently; CI failures do not block the next increment. Go CI (run `50460922506`) and Runner Diagnostic (run `50460922479`) both failed for implementation commit `bb1bcd56668bdccf4d3abfd2fe29bc5504ea2887`; job records have no steps or logs URL, so the cause remains unverified.

## Completion

- Status: implemented; runtime verification pending.
- Branch: main.
- Test organization: extend the existing parser module test file.
