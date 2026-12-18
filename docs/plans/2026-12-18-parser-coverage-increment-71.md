# Parser Increment 71 — source API with system-name resolution

Date: 2026-12-18

## Goal

Complete the end-to-end parsing API for binary PostScript sources that contain encoded system-name references, without forcing callers to manually construct a Lexer.

## Implementation

- Added `ParseSourceWithSystemNameResolver(source []byte, resolver lexer.SystemNameResolver)`.
- Refactored `ParseSource` to delegate to the new API with a nil resolver; unresolved encoded names retain their existing `EncodedSystemName` representation.
- Updated the existing `TestParseResolvedBOSSystemNamesEndToEnd` in `parser/parser_test.go` to use the public source API and verify resolved executable Type 3 names and immediately evaluated Type 6 names.
- Updated README English and Chinese descriptions.
- Kept tests consolidated; no new test file and no new dependency.

## Increment tasks

- [x] P71-01: Verify main HEAD and existing resolver-capable Lexer API.
- [x] P71-02: Add source-level parsing API with resolver support.
- [x] P71-03: Keep ParseSource behavior as the nil-resolver convenience entry point.
- [x] P71-04: Convert existing BOS resolver end-to-end test to exercise the public API.
- [x] P71-05: Document resolver support and unresolved-name behavior.
- [x] P71-06: Trigger Go CI and runner diagnostic; inspect job summaries.
- [ ] P71-07: Run gofmt, all tests, race, vet, fuzz, and collect actual Lexer / Parser coverprofiles when a runner executes steps.
- [ ] P71-08: Reach and verify 100.0% statement coverage in both packages from real coverprofiles.

## Validation

- The new API, updated test, and README documentation were fetched back from `main` and verified present.
- Go CI run `50266905188` and Runner Diagnostic run `50266904926` both failed; job summaries contain no executed steps. No Go command, checkout, or coverage command ran.
- No local Go execution or coverprofile was available. No test pass or coverage percentage is claimed.

## Completion

The resolver-aware source API and its consolidated end-to-end regression test are committed. Execution-based validation and 100% coverage acceptance remain pending.
