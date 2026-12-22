# Increment 2159 — String-reader EOF after readline ownership

## Goal
Reconcile EOF ownership when readline and a caller-owned string reader are used sequentially.

## Findings
- `readStreamByte` already exempts `readstring` and `readhexstring` from EOF-triggered `File.Close`.
- LF termination consumes the line delimiter but leaves a deferred EOF for the following string reader. When that string reader observes EOF, it must leave the caller-owned File open and must not call the underlying Closer.
- Bare-CR termination performs a lookahead in `readline`. If that lookahead observes EOF, `readline` itself closes the File; the following string reader sees an already-closed readable file as EOF. This path must retain exactly one Close call.
- The existing consolidated regression incorrectly required every subcase to end closed / one Close call, conflating these two distinct EOF observation points.

## Changes
- Renamed and corrected the existing regression in `vm/vm_test.go` to assert lifecycle according to which operator actually observes EOF.
- LF cases now require open / zero Close calls after `readstring` or `readhexstring`, then explicitly close and verify exactly one underlying Close.
- Bare-CR lookahead cases continue to require closed / one Close call from `readline`; the subsequent string reader must not close again.
- No production code change and no new test file.

## Acceptance
- [x] Distinguish deferred EOF after LF from EOF observed by bare-CR lookahead.
- [x] Preserve caller ownership for `readstring` and `readhexstring`.
- [x] Preserve `readline` EOF-close behavior and exactly-once underlying Close.
- [x] Reuse `vm/vm_test.go`.
- [ ] Execute focused lifecycle tests and `go test ./... -count=1 -v -timeout 10s` on a synchronized local checkout.
- [x] Ignore hosted CI results as requested.

## Status
Regression expectation corrected and committed directly to `main`. Runtime validation remains pending because remote GitHub file editing does not execute Go tests.
