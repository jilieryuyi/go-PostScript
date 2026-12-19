# Increment 776 — Sequential composite depth recovery and failure isolation

- [x] Archived this plan before implementation on main.
- [x] Add `FuzzParserSequentialCompositeDepthRecovery` to the existing `parser/parser_test.go`; do not create a new test file.
- [x] Generate multiple valid top-level composite siblings with heterogeneous Array, Procedure, and Dictionary nesting, followed by a separate composite whose nesting exceeds the configured limit.
- [ ] Vary the number and depth of successful siblings, composite-kind rotation, and the configured depth limit.
- [x] Assert the successful prefix is consumed exactly once, the failing top-level composite rolls its cursor back to its own opener (not the earlier successful prefix), Parse returns no partial Program, depth returns to zero, and repeated Parse preserves the cached error and state.
- [x] Construct a fresh Parser after the failure and verify an equivalent within-limit stream parses successfully, proving no depth state leaks between parser instances.
- [ ] Keep production code unchanged unless a reproducible defect is found.
- [ ] Run gofmt, focused fuzz, `go test ./parser`, `go test ./...`, race, and vet when a runnable Go environment is available; do not claim unexecuted checks passed.
- [x] Recorded Actions results independently; Go CI and Runner Diagnostic both failed, with no step details/logs exposed. CI failures do not block the next increment.

## Completion

- Status: implemented; runtime verification pending.
- Branch: main.
- Runtime verification: pending; no local Go execution was available in this workflow. Go CI and Runner Diagnostic both failed; job step details/logs were unavailable.
- Implementation commit: `518753913edc0fec562407a03c4ec4e07e670497`.
