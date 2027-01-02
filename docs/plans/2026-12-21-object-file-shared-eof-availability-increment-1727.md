# Increment 1727 — Shared ReadWrite EOF and availability recovery

## Scope
Audit ReadWrite shared-endpoint read/write transitions, pushback ordering, EOF recovery, and BytesAvailable consistency.

## Findings
- Existing shared-endpoint tests cover appended data after EOF, pushback ordering before appended data, zero-byte writes preserving EOF, and read/write alternation.
- Extend the EOF recovery regression to assert BytesAvailable at each transition: observed EOF, after append, after consuming appended data, and after EOF is observed again.

## Changes
- Enhanced the existing TestReadWriteFileCanReadDataWrittenAfterEOFOnSharedEndpoint in object/object_test.go.
- Assert availability is -1 at observed EOF, becomes 1 after appending one byte, becomes 0 after consuming it but before observing EOF again, then returns to -1 after EOF is re-observed.
- Reuse existing test; no new test file and no production change.

## Acceptance
- [x] Audit shared endpoint append, pushback, and read/write alternation coverage.
- [x] Add BytesAvailable transition assertions to the existing shared EOF recovery test.
- [x] Keep tests grouped in object/object_test.go.
- [ ] gofmt and focused/full tests, race, configured fuzz, Vet, Lexer/Parser acceptance.
- [ ] Hosted CI reconciliation and fixes if needed.

## Status
Test enhancement committed to main; execution and CI pending.
