# Increment 766 — overlapping BOS array-reference graph fuzzing

- [ ] Add a bounded fuzz target in `parser/parser_test.go` for multiple top-level BOS array roots whose referenced ranges overlap and nest.
- [ ] Generate valid array-reference records mixed with primitive leaves; vary leaf kinds/payloads and array executable bits.
- [ ] Include a shared nested range and a cycle-closing array reference, ensuring each top-level root expands independently and cycles terminate as finite leaves.
- [ ] Verify exact AST shape/order for each root, nested array executable attributes, leaf token kinds/values, and source spans.
- [ ] Verify BOS top-level count is respected, EOF is excluded, parser cursor reaches EOF, and depth returns to zero.
- [ ] Keep the fuzz target in `parser/parser_test.go`; avoid new test files and avoid production changes unless a concrete defect is found.
- [ ] Run gofmt, fuzz seeds/focused fuzz, `go test ./parser`, `go test ./...`, race, and vet when possible; do not mark unexecuted checks as passed.
- [ ] Record CI results separately; CI failures do not block progress.

## Completion
- Status: planned.
- Runtime verification: pending.
- Branch: `main`.
