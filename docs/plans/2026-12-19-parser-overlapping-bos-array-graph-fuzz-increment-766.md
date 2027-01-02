# Increment 766 — overlapping BOS array-reference graph fuzzing

- [x] Add a bounded fuzz target in `parser/parser_test.go` for multiple top-level BOS array roots whose referenced ranges overlap and nest.
- [x] Generate valid array-reference records mixed with primitive leaves; vary leaf kinds/payloads and array executable bits.
- [x] Include a shared nested range and a cycle-closing array reference, ensuring each top-level root expands independently and cycles terminate as finite leaves.
- [x] Verify exact AST shape/order for each root, nested array executable attributes, leaf token kinds/values, and source spans.
- [x] Verify BOS top-level count is respected, EOF is excluded, parser cursor reaches EOF, and depth returns to zero.
- [ ] Keep the fuzz target in `parser/parser_test.go`; avoid new test files and avoid production changes unless a concrete defect is found.
- [ ] Run gofmt, fuzz seeds/focused fuzz, `go test ./parser`, `go test ./...`, race, and vet when possible; do not mark unexecuted checks as passed.
- [ ] Record CI results separately; CI failures do not block progress.

## Completion
- Status: fuzz target implemented; runtime verification pending.
- Runtime verification: pending.
- Branch: `main`.

- Implementation commits: `faddae8d3adac48724567d3a6a26db4e02fac307`, `143ca99d8047630a62485875a8ad99713b365ec2`.
- Runtime verification: pending; no test pass claimed.

- CI result: Runner Diagnostic #2208 and Go CI #2594 failed; both jobs returned `steps=null` and `logs_url=null`, so no actionable diagnostic was exposed. CI failure does not block development.
