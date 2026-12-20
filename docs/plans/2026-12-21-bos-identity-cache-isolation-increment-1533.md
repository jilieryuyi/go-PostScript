# Increment 1533 — BOS identity cache isolation across sequences and ranges

- Branch: `main`
- Status: **COMPLETED — HOSTED CI PASSED**
- Goal: prove the BOS array identity cache is scoped to the correct sequence and exact referenced range.

## Scope

1. Add end-to-end tests to existing `vm/vm_test.go`; no new test file.
2. Verify identical object-table offsets and lengths in two separate BOS tokens do not alias across sequence boundaries.
3. Verify references to the same object-table start but different array lengths remain distinct PostScript array objects.
4. Use `eq` to observe identity through `ParseSource → object.Convert → Interpreter.Execute`.
5. Change production code only if a regression demonstrates cache-key or lifecycle leakage.

## Acceptance criteria

- [x] Separate BOS sequences with identical local reference coordinates produce distinct runtime arrays.
- [x] Same-sequence references with different lengths remain distinct.
- [x] Tests remain grouped in existing `vm/vm_test.go`; no new test file.
- [x] `gofmt`, `go test ./...`, Lexer/Parser 100% statement coverage gates, Race, all three Fuzz targets, and Vet pass in hosted CI.
- [x] Final main SHA and CI run recorded in this plan and development records.

## Guardrails

- Work directly on `main`; do not create or switch branches.
- Keep identity keyed by BOS sequence identity and full array reference range.
- Preserve recursive/shared reference behavior verified by increments 1531 and 1532.
- Monitor CI and repair failures before marking complete.

## Implementation checkpoint — 2026-12-21

- Added `TestInterpreterScopesBOSArrayIdentityBySequenceAndRange` to existing `vm/vm_test.go`.
- Cross-sequence case concatenates two valid BOS tokens with identical local array-reference coordinates; PostScript `eq` must return false because each token owns a distinct object sequence.
- Range case creates two references to the same object-table start with different lengths; `eq` must return false because these are distinct array objects.
- Tests use `ParseSource → object.Convert → Interpreter.Execute` and standard `eq`; no production code changed.
- No new test file. Hosted CI pending.
- Test commit: `0ef8f56bc627b9ab708838d9968c31d5881818a4`.

## Final verification — 2026-12-21

- Verified source SHA: `91d4a978aa5bfddecd40e837093da3775cf4a156`.
- GitHub Actions run [#3890](https://github.com/jilieryuyi/go-PostScript/actions/runs/50687258288) completed with **success** on that exact SHA.
- Successful gates: gofmt, `go test ./...`, Lexer/Parser 100% statement coverage, Race, all three Fuzz targets, `go vet`, and diagnostic artifact upload.
- Increment 1533 acceptance criteria: **all completed**.

## Final verification — 2026-12-21

- Verified source SHA: `91d4a978aa5bfddecd40e837093da3775cf4a156`.
- GitHub Actions run [#3890](https://github.com/jilieryuyi/go-PostScript/actions/runs/50687258288) completed with **success** on that exact SHA.
- Successful gates: gofmt, `go test ./...`, Lexer/Parser 100% statement coverage, Race, all three Fuzz targets, `go vet`, and diagnostic artifact upload.
- Increment 1533 acceptance criteria: **all completed**.
