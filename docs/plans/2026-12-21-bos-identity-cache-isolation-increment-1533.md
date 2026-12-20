# Increment 1533 — BOS identity cache isolation across sequences and ranges

- Branch: `main`
- Status: **PLANNED**
- Goal: prove the BOS array identity cache is scoped to the correct sequence and exact referenced range.

## Scope

1. Add end-to-end tests to existing `vm/vm_test.go`; no new test file.
2. Verify identical object-table offsets and lengths in two separate BOS tokens do not alias across sequence boundaries.
3. Verify references to the same object-table start but different array lengths remain distinct PostScript array objects.
4. Use `eq` to observe identity through `ParseSource → object.Convert → Interpreter.Execute`.
5. Change production code only if a regression demonstrates cache-key or lifecycle leakage.

## Acceptance criteria

- [ ] Separate BOS sequences with identical local reference coordinates produce distinct runtime arrays.
- [ ] Same-sequence references with different lengths remain distinct.
- [ ] Tests remain grouped in existing `vm/vm_test.go`; no new test file.
- [ ] `gofmt`, `go test ./...`, Lexer/Parser 100% statement coverage gates, Race, all three Fuzz targets, and Vet pass in hosted CI.
- [ ] Final main SHA and CI run recorded in this plan and development records.

## Guardrails

- Work directly on `main`; do not create or switch branches.
- Keep identity keyed by BOS sequence identity and full array reference range.
- Preserve recursive/shared reference behavior verified by increments 1531 and 1532.
- Monitor CI and repair failures before marking complete.
