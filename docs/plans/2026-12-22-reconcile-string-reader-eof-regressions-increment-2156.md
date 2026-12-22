# Increment 2156 — Reconcile string-reader EOF regressions

Date: 2026-12-22  
Branch: main

## Contract decision
PostScript readstring/readhexstring consume bytes from a caller-supplied file and return a partial substring with false at EOF. They do not implicitly close that file. The caller remains responsible for closefile. Other operators such as read/readline retain their established EOF-close behavior.

## Contradictory tests found
- Consecutive transient-error recovery and odd-final-nibble EOF tests expected readstring/readhexstring to leave the file open.
- The later data-plus-error recovery test incorrectly expected the same operators to close at EOF.
- The EOF-close-error lookahead table incorrectly included readhexstring alongside readline.

## Changes
- [x] Removed the readhexstring case from TestReaderLookaheadRecoversAfterEOFCloseError; readline CR lookahead remains covered.
- [x] Updated TestStringReadersRecoverAfterDataAndErrorFromSameRead to expect an open file after EOF and explicitly close it, asserting one host Close call.
- [x] Reused vm/vm_test.go; no new test file.
- [x] No production code change; Increment 2155 implementation remains the intended behavior.

## Validation
- [ ] Run focused string-reader and lookahead tests.
- [ ] Run go test ./... -count=1 -v -timeout 10s.
- Local test execution unavailable in this environment; CI is intentionally ignored.

## Commit
Test changes: 4a887dd2fa413faa2bc94b4b5ffffabd5f9162b5.
