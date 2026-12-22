# Increment 2498 — File.BytesAvailable state-consistency audit

## Goal
Audit `File.BytesAvailable` against actual Read ordering and File state, including Len/Buffered precedence, negative/unknown counts, pushback, deferred errors/EOF, shared writes, and Flush ownership.

## Checklist
- [x] Inspect all early-return state gates for closed/unreadable, observed EOF, deferred data EOF, and deferred non-EOF errors.
- [x] Verify Len precedence, Buffered fallback only for negative/unknown Len, and preservation of known zero.
- [x] Verify negative Buffered values remain unknown rather than becoming zero.
- [x] Verify pushback is counted when underlying availability is known or unknown, including saturating addition at MaxInt64.
- [x] Audit deferred non-EOF error ordering: bytes behind the error are hidden until the error is delivered; queued pushback remains visible first.
- [x] Audit data-bearing EOF and operator ownership markers, including token-origin exception and flushfile-owned EOF.
- [x] Audit shared partial writes, writer Flush publication/failure, and successful input Flush transitions against existing availability assertions.
- [x] Confirm existing grouped regressions cover these combinations; no demonstrated implementation defect or missing contract.
- [ ] Local Go test execution pending; the connected GitHub repository interface does not provide a local Go shell. CI is ignored.

## Findings
The implementation keeps known zero distinct from unknown, consults Buffered only when Len is negative, counts the wrapper pushback byte without overflowing int64, and respects deferred-error ordering. EOF and Flush-owned EOF are handled before consulting host availability. Existing Object tests cover shared endpoint writes/flushes, deferred EOF/non-EOF errors, pushback, and concurrent serialization.

No source or test changes were justified; adding duplicate assertions would not improve the regression matrix.

## Status
Static audit complete. Runtime verification pending.
