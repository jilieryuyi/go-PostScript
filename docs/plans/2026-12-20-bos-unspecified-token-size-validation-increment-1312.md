# Increment 1312 — Optional BOS token type with declared-size validation

- Date: 2026-12-20
- Branch: main
- Workstream: PS-001 — Lexer and structural parser
- Status: test cases committed; execution pending

## Rationale
The Parser accepts TokenType=0 as legacy/unspecified metadata. The existing tests covered omitted metadata and explicit valid token types, but did not directly prove that the independent TotalSize/TopLevelCount envelope checks remain active when TokenType is omitted.

## Changes
- [x] Add valid source-level Parser case with TokenType=0, TotalSize=12, TopLevelCount=1, and one integer object.
- [x] Add malformed source-level Parser case with TokenType=0, TotalSize=11, TopLevelCount=1, and one object; expect the 4-byte-header capacity error.
- [x] Retain the existing assertion that malformed metadata is rejected before any system-name Resolver callback.
- [x] Keep both cases in parser/parser_test.go; no new test file.
- [ ] Run gofmt and focused Parser tests.
- [ ] Run go test ./..., race, vet, fuzz, and Parser/Lexer coverage.
- [ ] Confirm CI execution and fix demonstrated failures.

## Validation
Test commit: `54f43f57715e1a2030adc24bdec4357ca1212c2f`.
No local Go execution is available; no test pass is claimed. No workflow run was returned for this commit at archive time. Go CI #3471 for increment 1311 remains queued.

## Acceptance
With TokenType omitted, valid size metadata is accepted and malformed size metadata is rejected before Resolver side effects. All related tests remain consolidated in parser/parser_test.go.
