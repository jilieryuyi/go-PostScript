# Increment 2105 — reconcile repeated File regressions and VM test syntax

## Scope
Address the repeated shared File EOF/Flush failures and the newly reported VM test syntax error against current main.

## Changes
- [x] Confirm Flush recovery path performs one underlying reader call when a non-EOF error is deferred; ensure the regression fixture contains a no-progress recovery result in TestFileFlushRecoversAfterDataAndErrorFromSameRead.
- [x] BytesAvailable reports zero when data-bearing EOF is deferred and the underlying reader does not expose Len/Buffered.
- [x] Stable EOF reads on shared ReadWrite endpoints preserve UnreadByte eligibility; ordinary read-only EOF behavior remains unchanged.
- [x] Remove the extra closing brace in the flushfile VM test closure at the reported line 35429.
- [x] Static scan confirms earlier VM API mismatch/private-field diagnostics are absent.
- [ ] Run focused and full Go tests; runtime test execution remains unavailable from this environment.
- [ ] Triage the remaining failures among the reported 84 once complete diagnostics are available.

## Status
Changes committed directly to main. Static source checks completed; Go test results are unverified. Hosted CI intentionally ignored.
