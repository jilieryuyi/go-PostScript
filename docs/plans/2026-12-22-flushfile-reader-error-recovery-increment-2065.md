# Increment 2065 — flushfile Reader error recovery

## Scope
Exercise invalid io.Reader counts and transient errors returned together with partial data through the PostScript flushfile operator.

## Work
- [x] Audit File.Flush count validation and operator-level operand handling.
- [x] Add an invalid-count Reader regression: reject count greater than buffer length, retain file operand, and leave file open.
- [x] Add partial-data-plus-transient-error regression: first flush propagates the error and retains operand; retry drains remaining bytes through EOF and consumes operand.
- [x] Reuse vm/vm_test.go adjacent to existing flushfile tests; no new test file.
- [ ] Run gofmt, focused/full Go tests, Race, configured Fuzz, Vet, coverage, and inspect hosted CI.

## Implementation
Test commits: 02792bc41ecfc3cdfedd1fedeb1876c22353ed67 (regressions), d387446bbdd6c2128986a8c8551f85e258a9f4da (helper comments), de6ed801c4a5a08239cc88fe88c27035c7151427 and c2ca760f7ff3afb9802c3280d087589441390740 (formatting cleanup).

## Status
Regression coverage committed. No production change was necessary: File.Flush already rejects invalid counts, propagates non-EOF read errors, and permits a subsequent flush attempt; operatorFlushFile consumes the operand only on success. Runtime validation and hosted CI remain pending; no test pass is claimed.
