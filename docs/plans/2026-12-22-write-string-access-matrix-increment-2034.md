# Increment 2034 — write-string access matrix

## Scope
Complete access-mode coverage for `writestring` and `writehexstring` input strings.

## Regression
- Extend the existing `TestWriteStringAndWriteHexStringOperators` in `vm/vm_test.go`.
- Cover ReadOnly (read permitted), ExecuteOnly, and NoAccess strings for both operators.
- ReadOnly input must write the expected raw/uppercase-hex bytes and consume operands on success.
- ExecuteOnly and NoAccess inputs must be rejected before any output, preserving the complete operand stack and source bytes/access mode.
- Reuse the existing test file and grouped test; no new test file or production change unless a defect appears.

## Acceptance
- [x] Both write operators accept ReadOnly strings and emit the expected raw or uppercase-hex bytes.
- [x] Both reject ExecuteOnly and NoAccess strings atomically.
- [x] Rejected writes emit no bytes, preserve the complete operand stack, retain access mode, and preserve backing bytes (checked through an independent view).
- [x] Extended the existing grouped `TestWriteStringAndWriteHexStringOperators` in `vm/vm_test.go`; no new test file or production change.
- [ ] Runtime tests and hosted CI terminal result recorded.

## Status
Regression implementation committed on `main` (`4c0b66d`). Runtime validation unavailable through GitHub editing workflow; no test pass is claimed.
