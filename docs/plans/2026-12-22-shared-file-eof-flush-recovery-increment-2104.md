# Increment 2104 — repair shared File EOF and Flush recovery regressions

## Scope
Fix the three newly reported object.File behavioral failures while reconciling the repeated VM build diagnostics against current main.

## Changes
- [x] File.BytesAvailable distinguishes deferred data-bearing EOF from EOF already delivered to the caller; known zero availability is reported as 0 while deferred EOF remains pending.
- [x] File.Read preserves UnreadByte eligibility when EOF is delivered on a shared ReadWrite endpoint, allowing a subsequent shared write to retain pushback.
- [x] File.Flush makes one recovery read after a deferred non-EOF read error, reports the original error, and preserves wrapper pushback for a later retry.
- [x] Extend the Flush recovery fixture with a transient no-progress read so the first failed Flush and subsequent successful drain exercise distinct recovery steps.
- [x] Static scan confirms the previously reported VM unsupported API/private-field references are absent from current main.
- [ ] Run focused object tests and go test ./... -count=1 -v -timeout 10s; runtime execution is unavailable in this environment because the local checkout cannot resolve GitHub DNS.
- [ ] Reconcile any additional failures from the remaining 28 reported cases when their names and assertions are available.

## Status
Source and regression fixture updates committed to main. Static checks only; runtime test status is unverified. Hosted CI is intentionally ignored.
