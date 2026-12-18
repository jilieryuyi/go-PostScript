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
- [ ] Add valid exact-fit String length 65535 and Name length 32767 cases.
- [ ] Add one-byte-truncated payload cases for both maximum lengths.
- [ ] Exercise all four BOS encodings and verify decoded value lengths/content and BOS boundaries.
- [ ] Keep tests in `lexer/lexer_test.go`; no new test file.
- [ ] Update coverage and development records.
- [ ] Inspect CI diagnostics; CI failures do not block development.
- [ ] Report local validation honestly.

## Acceptance

Both maximum positive lengths decode when their ranges end exactly at payload end; reducing available payload by one byte returns a BOS-positioned `*LexError`. All four token types behave consistently.
