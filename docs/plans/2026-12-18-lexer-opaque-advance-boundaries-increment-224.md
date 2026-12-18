# Lexer opaque byte advancement boundaries — Increment 224

## Goal

Restore and fully specify the opaque binary-payload advancement helper used by binary token decoding, with correct CR/LF accounting across payload boundaries.

## Audit findings

- `advanceN` delegates to `advanceOpaque`, and binary token payload reads also call `advanceOpaque`.
- The current `lexer/lexer.go` contains call sites and a `pendingCR` field/comment, but no `advanceOpaque` method definition.
- The existing Lexer test file directly calls the missing method in `TestAdvanceOpaquePreservesCRLFAcrossSegments`.
- This is a production compile blocker, not merely a coverage gap. The implementation must be restored before adding broader tests.

## Checklist

- [x] Inspect advancement call sites, pending-CR state, and existing regression tests.
- [x] Archive this incremental plan before implementation.
- [x] Implement bounded opaque advancement with byte offsets, CR/LF line accounting, and cross-segment pending-CR handling.
- [x] Add boundary coverage for empty/negative/oversized lengths, CR, LF, CRLF, repeated CR, and segment splits in the existing `lexer/lexer_test.go`.
- [x] Update Lexer coverage tracking, development plan, status, and log.
- [x] Inspect CI diagnostics; CI failure does not block subsequent increments.
- [ ] Run gofmt and Go tests/coverage only when an executable Go environment is available; otherwise keep validation explicitly unverified.

## Acceptance

The missing method is present, all existing and new opaque-advance contract tests agree on offsets and positions, and no extra test file is created.

- Go CI Run 50326254908 / Job 155241813318 and Runner Diagnostic Run 50326254770 / Job 155241811508 completed with failure. The Jobs API returned empty step arrays and no actionable step-level logs.
- The workflow failures remain inconclusive; local Go execution, formatting, focused/full tests, and coverage were not run. The missing helper has been restored, but test correctness remains unverified.
