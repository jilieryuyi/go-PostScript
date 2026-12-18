# Increment 234 — nil system-name resolver API equivalence

## Goal
Lock down the public API contract that `ParseSource` and `ParseSourceWithSystemNameResolver(source, nil)` preserve unresolved BOS system-name references identically.

## Scope
- [ ] Confirm documented nil-resolver behavior and existing BOS unresolved-name fixtures.
- [ ] Add one focused equivalence test to `parser/parser_test.go`.
- [ ] Verify both APIs produce deeply equal ASTs, including encoded payload index, literal/executable metadata, node kind, and execution attributes.
- [ ] Verify the nil-resolver result retains unresolved `EncodedSystemName` payloads for ordinary and immediately evaluated name objects.
- [ ] Keep tests in the existing Parser module test file; no new test file and no production change unless a defect appears.
- [ ] Update development plan, status, log, and Parser coverage notes.
- [ ] Record test execution as pending if no executable checkout is available.

## Acceptance
- Both public APIs return equivalent programs for a BOS stream containing Type 3 and Type 6 system-name references.
- The references remain unresolved encoded values and preserve their distinct semantics.
- No test-file proliferation.

## Status
In progress.
