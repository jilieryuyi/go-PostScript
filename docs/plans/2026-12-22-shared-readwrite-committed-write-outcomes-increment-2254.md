# Increment 2254 — Shared ReadWrite committed-byte write outcomes

## Goal
Verify that a shared ReadWrite file reopens its input epoch whenever a writer commits bytes, even if the writer also returns an error or reports a short write.

## Coverage gap
Existing tests covered zero-byte write failures, invalid writer counts, and partial writes paired with a non-nil error. They did not directly assert both complementary io.Writer outcomes:
- the full requested byte count is committed and a non-nil error is returned;
- a positive short count is committed while the writer returns nil, requiring io.ErrShortWrite.

## Changes
- Added both cases to the existing grouped test section in object/object_test.go.
- Reused sharedWriteCountStream; no new helper or test file.
- Asserted error identity, EOF reopening, availability/readback of committed bytes, and EOF after the committed bytes are consumed.
- No production source changes.

## Status
- [x] Regression cases authored.
- [x] Tests colocated in object/object_test.go.
- [ ] Focused object tests.
- [ ] Serial full Go test suite.
- Runtime verification pending adequate local disk space. Hosted CI results are ignored per user instruction.

## Commit
Test: b7ad7219ea77a8ece154e3f6befdf9db257899aa.
