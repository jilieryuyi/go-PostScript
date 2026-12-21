# Increment 1860 — zero-length Read preserves pending input state

## Goal
Lock down zero-length Read semantics so an empty read is a true no-op: it must not consume deferred EOF/errors, alter UnreadByte eligibility, or move the underlying reader.

## Coverage
- Add focused subtests to object/object_test.go using the existing bytes.Buffer shared ReadWrite endpoint and a data+deferred-EOF reader fixture.
- Cover nil and non-nil zero-length slices after a successful byte read.
- Verify UnreadByte remains available and the original byte is replayed exactly once.
- Cover zero-length Read while data+EOF is deferred; ensure EOF remains deferred until a non-empty read asks for it.
- Keep all tests in object/object_test.go and reuse existing fixtures.

## Progress
- [ ] Add regression coverage for empty Read no-op semantics.
- [ ] Run gofmt and focused/full Go tests.
- [ ] Run Race, configured Fuzz, Vet, coverage gates, and hosted CI; repair failures without stopping development.

Status: planned; implementation pending.
