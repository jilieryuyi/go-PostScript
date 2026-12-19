# Increment 773 — BOS and ordinary-token interleaving consistency fuzzing

- [x] Archived this plan before implementation on main.
- [x] Add `FuzzParserBOSOrdinaryTokenInterleaving` to the existing `parser/parser_test.go`; do not create a new test file.
- [x] Generate ordinary scalar tokens interleaved with multiple valid BOS tokens, followed by a BOS token containing a malformed Type 9 zero-length reference; include a trailing ordinary token after the failure point.
- [x] Vary valid BOS root counts, ordinary-token counts, malformed root index, and negative versus beyond-end offsets.
- [x] Assert valid preceding BOS tokens and ordinary tokens advance the cursor exactly once, the failing BOS leaves the cursor at its own index, Parse returns no partial Program, the SyntaxError points to the failing BOS, and repeated Parse returns the cached error without changing state.
- [ ] Preserve production behavior unless a reproducible defect is found.
- [ ] Run gofmt, focused fuzz, `go test ./parser`, `go test ./...`, race, and vet when a runnable Go environment is available; do not claim unexecuted checks passed.
- [x] Recorded Actions results independently; Go CI and Runner Diagnostic both failed, with no step details/logs exposed. CI failures do not block the next increment.

## Completion

- Status: implemented; runtime verification pending.
- Branch: main.
- Runtime verification: pending; no local Go execution was available in this workflow. Go CI and Runner Diagnostic both failed; job step details/logs were unavailable.
- Implementation commit: `fb1506cee9e119649bcf79838972b3c4c86ee820`.
