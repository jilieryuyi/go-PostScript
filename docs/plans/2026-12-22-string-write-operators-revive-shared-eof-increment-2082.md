# Increment 2082 — string-write operators revive shared EOF

## Finding
The object layer already exercises shared-endpoint EOF recovery after direct and partial writes, including preservation of pushback and deferred EOF. The VM integration coverage did not directly prove that the PostScript `writestring` and `writehexstring` operators revive a shared ReadWrite endpoint after EOF.

## Change
Extended the existing `TestWriteStringAndWriteHexStringOperators` group in `vm/vm_test.go`:
- Read the original shared endpoint contents and observe EOF.
- Execute `writestring` and verify the appended raw byte becomes readable.
- Repeat with `writehexstring` and verify the encoded hexadecimal bytes become readable.
- Verify successful operator execution consumes its operands.

No production change and no new test file.

## Validation
- [x] VM integration regressions added to the existing string-write test group.
- [ ] Focused/full Go tests, Race, configured Fuzz, Vet, coverage, and hosted CI remain pending.
- Source commit: `bba72ed049afaebe46a81bf4784a0af34125c4e1`.
- Go CI #5563 for preceding source SHA `06aec833` was queued with no Runner steps at last inspection.

## Status
Regression authoring complete; runtime and hosted validation pending.
