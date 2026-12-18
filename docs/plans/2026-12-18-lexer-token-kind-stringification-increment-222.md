# Lexer token-kind stringification — Increment 222

## Goal

Close the token-kind diagnostic stringification test gap without expanding the test-file footprint.

## Audit

- `Kind.String` maps every public token kind to its diagnostic spelling and falls back to `Illegal` for unknown numeric values.
- Existing `lexer/lexer_test.go` contains no direct assertions for this mapping.
- This is a focused Lexer contract test; no production change is expected.

## Checklist

- [x] Inspect `Kind` constants and the complete `Kind.String` switch.
- [x] Confirm the existing Lexer test file is the correct module-local location.
- [x] Archive this incremental plan before implementation.
- [x] Add `TestKindStringCoversDeclaredAndUnknownKinds` to the existing `lexer/lexer_test.go`, covering every declared Kind plus an unknown value.
- [ ] Run gofmt and focused Lexer tests when a Go execution environment is available; record unverified status otherwise.
- [x] Update Lexer coverage tracking, development plan, status, and log.
- [x] Inspect CI diagnostics without blocking subsequent increments.

## Acceptance

Every declared Kind returns its documented spelling, an unknown Kind returns `Illegal`, and no new test file or production-code change is introduced.

- CI Go Run 50325570393 / Job 155239434203 and Runner Diagnostic Run 50325570239 / Job 155239426320 both completed with failure; Jobs API returned empty step arrays and no actionable step logs. This does not establish a test failure or pass.
- Local Go execution and coverage remain unavailable/unverified; CI failure does not block the next increment.
