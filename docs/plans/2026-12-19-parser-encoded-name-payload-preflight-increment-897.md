# Increment 897 — Validate encoded-name payload before Resolver dispatch

Date: 2026-12-19
Branch: `main`
Module: `parser`

## Finding
In the ordinary-token path, `parseObject` currently asserts `tok.Value.(lexer.EncodedSystemName)` and invokes the system-name resolver before calling `validateAtomPayload`. A malformed externally supplied `EncodedName` token can therefore panic instead of returning a positioned `SyntaxError`.

## Scope
- Move encoded-name payload validation before the resolver type assertion/callback.
- Keep successful resolution behavior and literal/executable attributes unchanged.
- Add regression cases to existing `parser/parser_test.go` for malformed encoded-name payload types.
- Verify malformed payloads do not invoke Resolver, return a positioned SyntaxError, roll back state, and cache the same error.
- No new test file.

## Acceptance
- [x] Plan archived before implementation.
- [ ] Malformed payload cases return SyntaxError rather than panic.
- [ ] Resolver callback count remains zero on malformed payload.
- [ ] Valid resolver hit/miss semantics remain unchanged (existing tests).
- [ ] gofmt, focused/full tests and race tests run when Go runtime is available.
- [ ] CI outcome recorded separately; runner failure does not block next increment.

## Completion
- Implementation and source assertions: pending.
- Runtime validation: pending; no test-pass claim until actually executed.
