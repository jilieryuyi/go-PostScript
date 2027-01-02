# Increment 760 — top-level Program root order and atom semantics

- [x] Add a table-driven `Parse` regression covering every supported atomic token kind at top level, including encoded system names.
- [x] Assert each Program root preserves the exact source token (kind, payload, text, and span), expected executable semantics, and source order.
- [x] Interleave atomic roots with non-empty arrays, procedures, and dictionaries; assert composite kinds and child order remain stable.
- [x] Assert EOF is consumed but never materialized as a Program root, and the final parser cursor/depth are correct.
- [ ] Keep tests in `parser/parser_test.go`; no new test file.
- [ ] Run gofmt, focused tests, `go test ./parser`, `go test ./...`, race, and vet when a runnable Go environment is available; no unexecuted checks may be marked passed.
- [ ] Review CI independently; failures do not block development.

## Completion
- Status: regression test implemented; runtime verification pending.
- Runtime verification: pending; gofmt, focused tests, parser/full tests, race, and vet have not been executed; no pass claimed.
- Branch: `main`.

- Test commit: `9474e56b22273f46df83534deaf9732a97ddf4ae`.

- CI result: Go CI #2586 and Runner Diagnostic #2200 failed; both jobs returned `steps=null` and `logs_url=null`, so no actionable diagnostic was exposed. CI failure does not block development.
