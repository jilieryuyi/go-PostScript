# BOS string/name length boundaries — Increment 229

## Goal

Validate maximum representable positive lengths for String and Name records and the exact one-byte-short payload boundary, across all BOS byte-order variants.

## Audit findings

- Existing tests cover the maximum normal-header sequence size and generic out-of-range String/Name offsets.
- Existing tests cover negative and reserved Name lengths, but do not exercise the maximum positive signed Name length (32767) with a precisely sized valid payload.
- The String uint16 length maximum (65535) is not directly tested as an object length; sequence-size maximum tests use a smaller length due to the normal header limit.

## Checklist

- [x] Inspect BOS decoding and existing length/offset tests.
- [x] Archive this plan before implementation.
- [x] Add valid exact-fit String length 65535 and Name length 32767 cases.
- [x] Add one-byte-truncated payload cases for both maximum lengths.
- [x] Exercise all four BOS encodings and verify decoded value lengths/content and BOS boundaries.
- [x] Keep tests in `lexer/lexer_test.go`; no new test file.
- [x] Update coverage and development records.
- [x] Inspect CI diagnostics; CI failures do not block development.
- [x] Report local validation honestly.

## Acceptance

Both maximum positive lengths decode when their ranges end exactly at payload end; reducing available payload by one byte returns a BOS-positioned `*LexError`. All four token types behave consistently.

- Go CI Run 50328100394 / Job 155248239426 and Runner Diagnostic Run 50328100452 / Job 155248239894 failed. Jobs API returned empty step arrays; no actionable step-level logs were available.
- Local gofmt, focused/full tests, Race, Vet, and coverage remain unexecuted; runtime validation is unverified.
