# Increment 907 — BOS envelope metadata consistency

Date: 2026-12-19
Branch: main
Module: parser

## Goal
Validate optional BinaryObjectSequence envelope metadata supplied to Parser, without breaking legacy callers that construct sequence values with zero-valued metadata.

## Scope
- Treat TokenType == 0 and TotalSize == 0 as unspecified legacy metadata.
- When TokenType is present, require a supported BOS token type (128..131).
- When TotalSize is present, require enough bytes for the declared header and all decoded eight-byte object records; extended top-level counts require the extended header minimum.
- Run checks before traversing object records or invoking Resolver callbacks.
- Add grouped table-driven tests in parser/parser_test.go for invalid token type, too-small envelope, and a valid populated metadata boundary.
- Preserve existing parser tests that intentionally omit envelope metadata.

## Acceptance
- [x] Plan archived before implementation.
- [x] Optional metadata validation implemented without breaking zero-valued legacy metadata.
- [x] Regression tests grouped in parser/parser_test.go; no new test file.
- [x] Focused/full Go tests and race tests explicitly recorded unavailable through the current GitHub editing connection; no pass claim.
- [x] CI lookup recorded: Go CI run `50481253167` and Runner Diagnostic run `50481253111` failed with job `steps=null`; latest follow-up test commit has no associated push run. Infrastructure failures do not block development.

## Completion
- Production implementation: committed (`db37d5c`).
- Regression source: committed (`1a39441`, strengthened by `42db734`).
- Runtime validation: pending; the GitHub editing connection does not expose a local Go runtime.
