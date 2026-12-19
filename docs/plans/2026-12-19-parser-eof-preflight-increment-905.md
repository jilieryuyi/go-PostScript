# Increment 905 — EOF stream preflight

Date: 2026-12-19
Branch: main
Module: parser

## Goal
Validate EOF framing across the complete externally supplied Token stream before parsing nodes or invoking caller-controlled Resolver callbacks.

## Scope
- Require exactly one EOF token and require it to be the final token.
- Require EOF to have a zero-width source span.
- Validate EOF's structural nil payload during preflight.
- Reject a missing EOF before parsing any preceding token.
- Preserve existing source-span and coordinate checks, including synthetic-token compatibility.
- Add grouped Parser tests for missing EOF, non-final EOF, non-zero EOF span, malformed EOF payload, and resolver side-effect prevention.

## Acceptance
- [x] Plan archived before implementation.
- [x] EOF framing validated by complete-stream preflight.
- [x] Malformed EOF rejected before Resolver callbacks.
- [x] Parser tests remain grouped in parser/parser_test.go.
- [ ] CI outcome recorded and runtime validation status stated accurately.

## Completion
- Production implementation: pending.
- Regression source: pending.
- Runtime validation: pending.
