# Increment 1069 — BOS executable system-name fixture

## Objective
Correct `TestLexBinaryObjectSequenceValidMixedObjectTypes`, which expects the fourth object to be a non-literal encoded system name but constructs it as a non-executable name object. The decoder derives the `Literal` flag from the record's executable attribute.

## Scope
- Set the executable bit on the system-name object record in the existing mixed-object test.
- Keep the expected `EncodedSystemName{Index: 7, Literal: false}` value.
- No production changes and no new test file.

## Acceptance criteria
- [ ] All four BOS byte-order variants construct an executable system-name object.
- [ ] The decoded encoded-name literal flag matches the expected false value.
- [ ] Focused/full Lexer tests pass in CI.
- [ ] Update plan, status, and log.
