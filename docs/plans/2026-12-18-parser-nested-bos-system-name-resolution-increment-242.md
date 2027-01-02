# Increment 242 — nested BOS system-name resolution

## Goal
Verify the public Parser source API resolves system-name references inside nested BOS Type 9 array references without changing traversal order or PostScript name semantics.

## Scope
- Add one end-to-end test to `parser/parser_test.go`; do not create a new test file.
- Build a root Type 9 reference to a nested Type 9 array containing executable Type 3, literal Type 3, and Type 6 system-name references.
- Assert resolver invocation order and exact AST node/token/value/executable attributes.
- Reuse existing Lexer BOS resolver coverage; do not duplicate Lexer tests or change production code absent a demonstrated defect.
- Update the cumulative development plan, status, log, and Parser coverage ledger.

## Completion checklist
- [x] Inspect existing nested BOS AST and system-name resolver tests before adding coverage.
- [x] Add nested resolver integration test in the existing Parser test module.
- [x] Archive this increment plan and update cumulative development records.
- [ ] Run gofmt and focused Parser tests.
- [ ] Run `go test ./...`, Race, Vet, and coverage.

## Validation
Runtime validation is pending. The GitHub integration can commit source changes but does not provide a local Go execution environment in this task. CI results will be recorded separately and will not block subsequent increments.

## Status
Implementation and documentation archived; runtime validation pending.


## CI diagnosis
- Go CI Run 50332074404 / Job 155262076868 and Runner Diagnostic Run 50332074463 / Job 155262077565 both completed with `failure`.
- Both Jobs API responses contain `steps: []`; no step-level logs or runner details are available, so this does not establish a source/test failure.
- CI failure does not block the next increment. Local gofmt, focused/full tests, Race / Vet, and coverage remain unverified.
