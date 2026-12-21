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
- [ ] Both write operators accept ReadOnly strings.
- [ ] Both reject ExecuteOnly and NoAccess strings atomically.
- [ ] Rejected writes emit no bytes and preserve operands.
- [ ] Plan/status/log updated; CI state recorded.
- [ ] Runtime tests are executed where available; no unrun tests reported as passing.

## Status
Plan created; regression update pending. Runtime validation unavailable through GitHub editing workflow.
