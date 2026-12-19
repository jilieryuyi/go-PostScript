# Increment 760 — top-level Program root order and atom semantics

- [ ] Add a table-driven `Parse` regression covering every supported atomic token kind at top level, including encoded system names.
- [ ] Assert each Program root preserves the exact source token (kind, payload, text, and span), expected executable semantics, and source order.
- [ ] Interleave atomic roots with empty/non-empty arrays, procedures, and dictionaries; assert composite kinds and child order remain stable.
- [ ] Assert EOF is consumed but never materialized as a Program root, and the final parser cursor/depth are correct.
- [ ] Keep tests in `parser/parser_test.go`; no new test file.
- [ ] Run gofmt, focused tests, `go test ./parser`, `go test ./...`, race, and vet when a runnable Go environment is available; no unexecuted checks may be marked passed.
- [ ] Review CI independently; failures do not block development.

## Completion
- Status: planned.
- Runtime verification: pending.
- Branch: `main`.
