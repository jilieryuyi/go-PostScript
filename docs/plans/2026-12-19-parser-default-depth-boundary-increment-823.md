# Increment 823 — default composite nesting limit boundary

- Date: 2026-12-19
- Branch: main
- Status: Implemented; runtime validation pending
- Module: Parser default maximum nesting depth
- Motivation: Increment 822 validates configurable depth boundaries with a small custom limit. The public `New` parser uses a default maximum depth of 256; verify the exact default boundary and ensure the next nested opener is rejected deterministically.
- Scope:
  - Extend existing `parser/parser_test.go`; do not create another test file.
  - Generate nested array source at exactly 256 levels and verify successful parsing and resulting tree depth.
  - Generate nested array source at 257 levels and verify the maximum-depth SyntaxError points to the 257th opener (byte offset 256).
  - Exercise the public `ParseSource` entry point for the default-limit overflow case.
- Acceptance criteria:
  - [x] Add a focused default-depth boundary test to existing Parser tests.
  - [x] Verify exactly 256 nested arrays parse successfully.
  - [x] Verify 257 nested arrays fail with the maximum-depth diagnostic at byte offset 256, line 1, column 257.
  - [ ] Run gofmt, focused Parser tests, `go test ./...`, race, vet, and coverage when a runnable checkout/runner is available; do not claim unexecuted checks.
  - [x] Checked push workflow runs for test commit `d00c9cf`; no runs were returned. CI remains non-blocking.
  - [ ] Incrementally update `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and `docs/PARSER_COVERAGE.md`.
- Test organization: keep Parser tests in `parser/parser_test.go`.
