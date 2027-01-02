# BOS system-name resolver contract — Increment 230

## Goal

Close the remaining resolver-contract gap for BOS system-name records: distinguish a valid empty resolved name from an unresolved index, while preserving the Type 3 executable attribute and Type 6 attribute semantics.

## Audit findings

- Existing tests cover resolver success, unknown indices, nil resolver adapters, unsigned 32-bit indices, Type 3/6, and several executable-name combinations.
- Existing tests do not explicitly prove that `("", true)` is a successful resolution distinct from `("", false)` for BOS records, nor exhaustively combine that distinction with both name object types, executable bits, and all four BOS encodings.

## Checklist

- [x] Inspect BOS decoder and resolver tests.
- [x] Archive plan before implementation.
- [x] Add valid-empty and unresolved resolver outcomes for Type 3 and Type 6.
- [x] Cross the cases with executable attribute on/off and BOS token types 128–131.
- [x] Assert resolver receives the full unsigned index and exact decoded metadata/value.
- [x] Keep tests in `lexer/lexer_test.go`; no new test file.
- [x] Update coverage and development records.
- [x] Inspect CI diagnostics; CI failures do not block development.
- [x] Report local validation honestly.

## Acceptance

A resolver result of empty string with `ok=true` succeeds and stores an empty string. Any `ok=false` result fails even if the callback also returns a non-empty string. Type 3 preserves its executable bit; Type 6 preserves its defined immediate-name behavior. Errors are positioned at the BOS introducer.

- Go CI Run 50328430501 / Job 155249382813 and Runner Diagnostic Run 50328430477 / Job 155249381639 failed. Jobs API returned empty step arrays; no actionable step-level logs were available.
- Local gofmt, focused/full tests, Race, Vet, and coverage remain unexecuted; runtime validation is unverified.
