# Increment 1554 — String copy malformed payload and atomicity boundaries

## Goal
Complete the string branch of the PostScript `copy` operator's malformed-object boundary coverage without changing production behavior unless a reproducible defect is found.

## Scope
- Cover malformed source and destination string payloads (`nil` and wrong concrete type).
- Verify every rejected operation preserves the operand stack and destination bytes.
- Keep related cases in the existing `vm/vm_test.go`; do not add a dedicated test file.

## Acceptance
- [ ] Directed malformed-payload table covers source and destination.
- [ ] Failure atomicity is asserted for operands and destination storage.
- [ ] `gofmt` and relevant VM tests pass.
- [ ] Hosted CI result is checked; failures are investigated and recorded.

## Progress
- 0% — plan recorded; implementation not started.
