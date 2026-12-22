# Increment 2155 — String-reader EOF lifecycle correction

Date: 2026-12-22  
Branch: main

## Problem
The 275-failure report includes regressions that require readstring/readhexstring to leave the caller-owned File open after EOF. Increment 2154 incorrectly changed the shared EOF helper to close these files.

## Contract
- readstring/readhexstring: EOF terminates the current operation and returns the partial result/false as applicable, but does not close the caller-owned File.
- read/readline and other stream operators: retain their established EOF-triggered close behavior and host Close-error propagation.
- Transient errors: preserve existing retry semantics and destination/operand-stack atomicity.
- readhexstring: retain odd-final-nibble zero padding at EOF without closing the file.

## Change
- [x] Restore the operator-specific exemption in vm/operator.go.
- [x] Keep other reader operators' close-at-EOF path unchanged.
- [x] Reuse tests in vm/vm_test.go; no new test file.

## Validation
- [ ] Run focused tests: TestReadStringRecoversAfterConsecutiveReaderErrors, TestReadHexStringRecoversAfterConsecutiveErrorsAndOddEOF, TestReaderLookaheadRecoversAfterEOFCloseError, TestStringReadersRecoverAfterDataAndErrorFromSameRead.
- [ ] Run go test ./... -count=1 -v -timeout 10s.
- Local Go execution unavailable in this environment; CI is intentionally ignored per user instruction.

## Supersession
This increment supersedes the incorrect string-reader auto-close portion of Increment 2154. Increment 2152's caller-owned file lifecycle contract remains authoritative.
