# Increment 2189 — BOS followed by ASCII object

## Diagnosis
The little-endian extended BOS fixture placed the length field in the wrong byte position, yielding an invalid sequence length. The BOS wrapper is normalized to a runtime `*object.Array`, while the test only inspected inline `Children`. The trailing bare token `x` is an executable name, not a literal name.

## Changes
- Correct little-endian extended header layout to `type, 0, 1, 0, 16, 0, 0, 0`.
- Encode the integer record in the selected byte order.
- Validate the wrapper via runtime Array Len/Get or inline Children.
- Expect executable `NameKind` for bare `x` and add trailing whitespace.
- Reuse `vm/vm_test.go`; no production changes or new test files.

## Validation
- [x] Fixes correspond to the reported invalid header and wrapper assertion.
- [ ] Focused and full Go tests pending; CI ignored.

Commit: `343de1d8515a3c4ea992b7df80868d651140b5c2`.
