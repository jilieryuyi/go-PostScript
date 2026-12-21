# Increment 1953 — parsed-source file write failure and interpreter recovery

## Scope
Exercise a file-output failure through the complete source pipeline and verify interpreter state after the failed operator.

## Changes
Added `TestParsedSourceFileWriteErrorAndInterpreterReuseEndToEnd` to the existing `vm/vm_test.go`:
- Inject a writable PostScript file object into the operand stack.
- Parse and convert `/out exch def 81 out write`, then execute it.
- The writer publishes the byte and returns an error in the same Write call.
- Verify the error propagates, the published byte is correct, and both write operands remain intact.
- Verify the interpreter execution stack is empty after failure.
- Parse and execute a subsequent program on the same interpreter and verify successful reuse.

No new test file was created.

## Audit notes
Existing focused tests cover writer error and operand atomicity at the operator layer. This increment covers the missing parsed-source → dictionary binding → file write → failure → interpreter reuse path.

## Validation
- Test commit: `e9f7ad41edca9ec5d2ab3db4fb1d68ece30da54c`.
- Assertion tightening: `dd6c8a2556156fc0a2ab23389f164658f9e2f3e7`.
- Hosted CI lookup pending.
- No local Go tests, gofmt, Race, Fuzz, or Vet execution is claimed.

## Status
End-to-end regression added; hosted CI acceptance pending.
