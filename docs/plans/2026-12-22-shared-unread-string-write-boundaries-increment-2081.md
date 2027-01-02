# Increment 2081 — shared unread state across string writes

## Finding
Increment 2080 covered empty `writestring` preserving a pending `UnreadByte` on a shared ReadWrite endpoint. The sibling `writehexstring` path and the converse non-empty-write invalidation behavior were not directly asserted at the VM integration layer.

## Change
Extended the existing `TestWriteStringAndWriteHexStringOperators` in `vm/vm_test.go`:
- Empty `writehexstring` preserves a pending unread byte and consumes successful operands.
- Non-empty `writestring` invalidates the prior unread-byte eligibility.
- The next read after the non-empty write observes the next underlying endpoint byte, not the stale unread byte.

No production code or new test file.

## Validation
- [x] Regression assertions added to existing VM string-write test group.
- [ ] Focused/full Go tests, Race, configured Fuzz, Vet, coverage, and hosted CI remain pending.
- Source commit: `06aec833e9126440ee8bc6a0ccb3ff38e678f8b8`.
- Go CI #5562 for prior source SHA `7c06b81` remained queued with no Runner steps at last inspection.

## Status
Regression authoring complete; runtime and hosted validation pending.
