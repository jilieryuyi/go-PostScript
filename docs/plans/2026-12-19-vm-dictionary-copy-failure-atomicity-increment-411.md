# Increment 411 — VM Dictionary copy failure atomicity

## Goal
Strengthen existing malformed/mixed Dictionary copy coverage so failures prove that a valid destination dictionary's existing contents remain unchanged, not merely that operands remain on the stack.

## Audit findings
- Existing Dictionary copy tests already cover malformed source/destination payloads, typed-nil payloads, mixed Array/Dictionary operands, access failures, capacity overflow, self-copy, aliases, and permission matrices.
- Existing String copy tests already cover undersized destinations and assert destination bytes and operand stack remain unchanged. No duplicate String test was added.
- The malformed/mixed Dictionary test previously asserted only operand preservation; valid destination dictionaries were empty, leaving destination atomicity under-asserted.

## Scope
- Extend the existing table-driven `TestDictionaryCopyOperatorMalformedAndMixedOperandsAreAtomic` in `vm/vm_test.go`.
- Seed every valid Dictionary destination with a sentinel entry, snapshot its entries, and assert they remain unchanged after the expected failure.
- Keep all cases in the existing test function; no production code changes and no new test file.

## Checklist
- [x] Audit current Dictionary and String Copy test coverage.
- [x] Seed valid Dictionary destinations with a sentinel value.
- [x] Assert destination entries are unchanged after malformed and mixed-operand failures.
- [x] Preserve existing operand-stack atomicity assertions.
- [x] Reuse `vm/vm_test.go`; no new test file.
- [x] Update cumulative plan, status, log, and standalone increment archive.
- [ ] Run gofmt, focused VM tests, and `go test ./...`; execution not yet verified.
- [ ] Inspect push CI; CI/Runner failures remain non-blocking.

## Validation targets
- Every malformed/mixed case returns an error.
- The complete operand stack remains unchanged.
- Whenever the destination payload is a valid Dictionary, its pre-existing entries remain unchanged.
