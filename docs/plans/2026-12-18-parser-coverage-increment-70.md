# Parser Increment 70 — end-to-end source parsing API

Date: 2026-12-18

## Goal

Make the existing Lexer + structural Parser usable through one public source-level entry point, with explicit error propagation and consolidated regression coverage.

## Implementation

- Added `parser.ParseSource(source []byte) (*Program, error)`.
- The function invokes `lexer.New(source).All()`, returns lexical errors unchanged, and delegates a complete token stream to `New(tokens).Parse()`.
- Added `TestParseSourceEndToEnd` to the existing `parser/parser_test.go`; it covers nested valid input, nil/empty source, preserved `*lexer.LexError`, and preserved `*parser.SyntaxError`.
- Documented the API in README (English and Chinese), explicitly stating that parsing does not execute PostScript code.
- No new test files and no third-party dependencies.

## Increment tasks

- [x] P70-01: Verify main HEAD and current front-end package structure.
- [x] P70-02: Add the public source-to-Program API.
- [x] P70-03: Add end-to-end success, empty-input, lexical-error, and syntax-error tests in the consolidated Parser test file.
- [x] P70-04: Document API behavior and current non-execution boundary.
- [x] P70-05: Trigger Go CI and independent runner diagnostic through source changes.
- [x] P70-06: Inspect both workflow job summaries.
- [ ] P70-07: Run `gofmt`, `go test ./...`, `go test -race ./...`, `go vet ./...`, fuzz targets, and package coverage when a runner actually executes steps.
- [ ] P70-08: Use real coverprofiles to close measured Lexer / Parser statement gaps to 100.0%.

## Validation and limitations

- Source and test commits triggered Go CI run `50266600998` and Runner Diagnostic run `50266601011`; both completed with failure and returned no job steps. No checkout, Go setup, tests, or coverage commands ran.
- A local `git clone` attempt could not resolve `github.com` in this environment, so local Go validation was unavailable.
- The API and test were verified present on `main`, but no Go test is claimed as passing. No coverprofile exists; 100% coverage remains unverified.

## Completion

The source API, consolidated tests, README documentation, and CI trigger/inspection tasks are complete. Execution-based validation and coverage acceptance remain pending due to unavailable network/hosted runner execution.
