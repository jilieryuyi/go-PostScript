# Increment 1944 — File/stream object and operator semantics audit

## Scope
Review File lifecycle and state, PostScript stream operators, partial reads, EOF and cross-operator stream position.

## Findings
- NewFile validates access modes and required endpoints, treats typed-nil optional closers as absent, and detects shared reader/writer identity for coherent EOF invalidation. File methods serialize endpoint access and Close.
- Read validates hostile reader counts, preserves bytes returned with a deferred error, stabilizes EOF, and invalidates UnreadByte eligibility after intervening empty/error operations. UnreadByte permits only one wrapper-level pushback. BytesAvailable includes that byte and reports unknown when the underlying reader cannot safely expose a count.
- Write validates counts, converts silent short writes to io.ErrShortWrite, and invalidates stale EOF after successful writes to a shared endpoint. Zero-length writes do not perturb read-side state.
- Flush commits output first for writable/read-write files, then drains readable input without closing. Buffered reader bytes are discarded consistently; deferred non-EOF errors are retained; repeated empty reads are bounded; shared endpoint output flush invalidates stale read EOF even when flush reports an error.
- Close is idempotent and terminal, attempts both flush and underlying close, joins both errors, and releases all endpoint and wrapper state even on failure.
- read/write/closefile/flushfile/bytesavailable validate operands before stack mutation. Write operators cannot roll back external partial I/O, and retain operands on reported failure.
- readstring and readhexstring commit the target string and replace operands only after a complete or EOF-terminated read. Partial EOF returns the exact substring and boolean status. readhexstring ignores non-hex bytes and pads an odd final nibble with a zero low nibble.
- readline handles LF, CR, and CRLF; preserves the byte following bare CR; detects a full buffer without a terminator; and shares pushback/deferred-error state with read/readstring/token.
- EOF-triggered reads close input files exactly once; close errors are propagated, and existing tests exercise recovery/atomicity across all reader operators.
- Existing extensive coverage is consolidated in vm/vm_test.go. No evidence-backed defect or material regression gap was identified, so no speculative source/test changes or extra files were made.

## CI and validation
- Latest visible Actions runs remain queued on earlier source SHAs.
- Documentation-only changes do not trigger the path-filtered Go CI workflow.
- No local Go tests were executed or claimed.
- [ ] Local gofmt, focused/full tests, Race, configured Fuzz, Vet, hosted CI acceptance.

## Status
Audit complete; validation pending.
