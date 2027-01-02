# Increment 772 — Mixed composite BOS failure rollback fuzzing

- [x] Archived this plan before implementation on main.
- [x] Add `FuzzParserMixedCompositeBOSErrorRollback` to the existing `parser/parser_test.go`; keep Parser tests consolidated.
- [x] Generate mixed nested Array, Procedure, and Dictionary wrappers (at least two distinct composite kinds per case), with valid scalar prefixes.
- [x] Place a BOS object table inside the innermost wrapper; vary root count/index and a malformed negative or beyond-end Type 9 zero-length reference.
- [x] Assert nil partial Program, exact BOS SyntaxError/source position, cursor rollback to the outermost composite opener, depth zero, and cached error identity after retry.
- [ ] Keep production code unchanged unless a reproducible parser defect is exposed.
- [ ] Run gofmt, focused fuzz, `go test ./parser`, `go test ./...`, race, and vet when a runnable Go environment is available; do not claim unexecuted checks passed.
- [x] Recorded Actions results independently; Go CI and Runner Diagnostic both failed, with no step details/logs exposed. CI failures do not block the next increment.

## Completion

- Status: implemented; runtime verification pending.
- Branch: main.
- Runtime verification: pending; no local Go execution was available in this workflow. Go CI and Runner Diagnostic both failed; job step details/logs were unavailable.
- Implementation commit: `d8e08bd12226c8babd890b9df8572771df4c062f`.
