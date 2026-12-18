# BOS mixed empty and non-empty character objects — Increment 180

Date: 2026-12-18
Branch: main

## Goal
Verify zero-length String records with arbitrary ignored offsets can coexist with non-empty String/Name records in one BOS sequence, without shifting or corrupting adjacent character-data references. Also preserve name execution semantics in the materialized AST.

| ID | Work item | Status | Acceptance |
|---|---|---|---|
| P180-01 | Audit existing empty-object and name-attribute coverage | Completed | Lexer unit coverage exists; mixed Parser end-to-end combination was missing |
| P180-02 | Add mixed empty/non-empty BOS fixture | Completed (written) | Empty Strings at both ends; non-empty references target independent adjacent character ranges |
| P180-03 | Verify decoded AST values and kinds | Completed (written) | Empty String, String `cd`, executable Name `ab`, ImmediatelyEvaluatedName `ef`, empty String |
| P180-04 | Verify execution attributes | Completed (written) | Ordinary Name remains executable; ImmediatelyEvaluatedName does not inherit record executable bit |
| P180-05 | Exercise four BOS encodings | Completed (written) | Token types 128–131 |
| P180-06 | Archive plan and update roadmap/status/log | Completed | Plan, roadmap, status, and log committed |
| P180-07 | Run gofmt and Go tests | Pending | Actual Go execution required; no unverified pass claims |

## Implementation
- Added `TestParseBOSMixedEmptyAndNonEmptyCharacterObjectsEndToEnd` to `parser/parser_test.go`.
- Five records: zero-length String with `UINT32_MAX` offset; String `[46,48)`; executable Name `[44,46)`; ImmediatelyEvaluatedName `[48,50)`; zero-length String with offset 0.
- Character data is `abcdef`, exactly filling the final six bytes of the declared 50-byte sequence. Non-empty ranges are adjacent and do not overlap.
- Tests all BOS token variants 128–131 and asserts AST node/token kinds, text/value, and execution flags.
- Reuses `bosParserObject`; no new test file and no production code changes.
- Test commit: `673bc931fd50abe57553ded009e35ab3accd07a6`.

## Verification
The GitHub editing connector does not execute Go commands. gofmt, focused Parser tests, `go test ./...`, race, vet and coverage remain unexecuted; do not claim success.
