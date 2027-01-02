# Increment 398 — VM copy 字符串复制与跨类型原子性

## Goal
Complete PostScript `copy` support for strings and make array/string cross-type failures explicit and atomic.

## Scope
- Extend `operatorCopy` to support string source and string destination.
- Snapshot source bytes before writes so overlapping string views have memmove-like semantics.
- Require readable source and writable destination; reject undersized destination.
- Reject array/string mixed operands without consuming operands or mutating either object.
- Extend existing copy coverage in `vm/vm_test.go`; do not create a test file.
- Preserve array, dictionary, and operand-stack copy behavior.

## Checklist
- [x] Inspect current `operatorCopy` and String access/slice/snapshot APIs.
- [x] Add string-to-string copy implementation with source snapshot.
- [x] Add tests for ordinary string copy, overlapping views in both directions, and ReadOnly source.
- [x] Add tests for ExecuteOnly/NoAccess source, ReadOnly destination, undersized destination, and mixed array/string operands.
- [x] Assert failure preserves operands and destination bytes.
- [x] Update this plan, cumulative status, and development log.
- [ ] Run gofmt, focused VM tests, and `go test ./...`; record actual execution status.
- [x] Inspect push CI: Go CI run 50385545128 and Runner Diagnostic run 50385545097 failed with `steps=null`; no validation steps ran. Classified as CI/Runner infrastructure failure and non-blocking.

## Validation targets
- String copy returns the original destination string object.
- Forward/backward overlapping string views use a source snapshot.
- ReadOnly source is readable; ExecuteOnly/NoAccess source is rejected.
- Destination must be ReadWrite and large enough.
- Array/string mixed types fail without mutation or operand consumption.
- No new test file.
