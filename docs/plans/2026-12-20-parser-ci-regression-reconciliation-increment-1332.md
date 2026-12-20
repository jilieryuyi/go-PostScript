# Increment 1332 — Parser CI regression reconciliation

Date: 2026-12-20
Target branch: `main`
Baseline source commit: `f21c375d55b8cfd362b845d85e93844c5b9fd5f1`

## Evidence

- CI run #3487 (source `ffb39d07`) passed gofmt, Lexer/Parser 100.0% statement coverage, all configured fuzz jobs, and `go vet`, but `go test ./...` failed in Parser and VM.
- Parser diagnostics identified stale assumptions in the end-to-end lexical error message and resolver pipeline parity test, alongside parser-state, BOS graph validation, resolver cache, snapshot aliasing, and binary-position failures.
- Current CI #3493 targets source commit `f21c375d` and was pending with no runner output at inspection. Do not attribute older failures to #3493 until it runs.
- Latest #3492 was cancelled and provides no validation result.

## Plan

- [x] Inspect current `main`, latest commits, CI runs, and the #3487 diagnostic artifact.
- [x] Confirm tests remain grouped by module: `lexer/lexer_test.go`, `parser/parser_test.go`, `object/*_test.go`, and `vm/vm_test.go`; no new test files are needed.
- [x] Correct the stale byte-147 lexical diagnostic expectation to the Lexer's explicit unsupported Display PostScript encoded user-name classification.
- [x] Correct resolver parity setup: tokenize without resolving names, then pass the resolver to the Parser, matching the public parser-stage resolver API.
- [ ] Run focused Parser tests and the full suite on current `main`; verify these two corrections and identify remaining genuine regressions.
- [ ] Reconcile Parser cursor/preflight tests with the intended preflight-versus-runtime contract; change implementation only where behavior violates that contract.
- [ ] Audit BOS graph preflight, resolver cache/error behavior, snapshot overlap preservation, and binary token source positions; keep regression tests in `parser/parser_test.go`.
- [ ] Reconcile remaining VM failures using current-source CI diagnostics; keep all VM tests in `vm/vm_test.go`.
- [ ] Verify gofmt, `go test ./...`, `go test -race ./...`, fuzz jobs, `go vet ./...`, and Lexer/Parser 100.0% statement coverage on the exact latest commit.

## Validation policy

No local Go test execution is claimed. CI #3493 was pending with no assigned runner at inspection. Items requiring test execution remain unchecked until a run on the exact source commit supplies evidence.

## Files changed

- `parser/parser_test.go`: two stale test assumptions corrected; no new test file.
- `docs/plans/2026-12-20-parser-ci-regression-reconciliation-increment-1332.md`: this plan archive.
- `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, `DEVELOPMENT_LOG.md`: incremental progress and validation state.
