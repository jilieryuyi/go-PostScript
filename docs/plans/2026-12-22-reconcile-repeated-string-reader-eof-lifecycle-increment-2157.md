# Increment 2157 — Reconcile repeated string-reader EOF lifecycle expectations

Date: 2026-12-22  
Branch: main

## Contract decision
readstring and readhexstring return a partial substring and false when EOF is observed, but do not close the caller-owned File. The caller closes the file explicitly. EOF-triggered close behavior and host Close-error propagation remain covered by read/readline tests.

## Changes
- [x] Corrected TestRepeatedFlushFileAndReadOperatorsAtEOF to expect the file to remain open after readstring and readhexstring at EOF, with zero underlying Close calls until explicit Close.
- [x] Replaced the contradictory TestFileStringReadersRecoverAfterEOFCloseError expectation with a regression proving that partial results are returned, the original destination is unchanged, the file remains open at EOF, and an explicit File.Close propagates the host Close error exactly once.
- [x] Kept tests consolidated in vm/vm_test.go; no new test file.
- [x] No production code change.

## Validation
- [ ] Run focused string-reader lifecycle and explicit-close tests.
- [ ] Run go test ./... -count=1 -v -timeout 10s.
- Local Go test execution was not available in this editing session. CI is intentionally ignored.

## Commit
Test changes: 10706fef3b4d9342e825b8e2b0301b6f12b4091b.
