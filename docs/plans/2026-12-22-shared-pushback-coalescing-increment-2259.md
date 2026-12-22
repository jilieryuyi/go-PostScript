# Increment 2259 — Shared pushback coalescing

## Evidence
Three object regressions expect a restored byte to be combined with bytes made readable by a shared write or writer Flush: `dnew`, `cnew`, and `ab`. Actual reads returned only the restored first byte. The current `File.Read` branch returned immediately for every `sharedIO` endpoint with pending pushback.

## Change
The pushback branch now returns the queued byte alone only when a deferred result is pending, EOF is still active, or the caller's buffer has no remaining capacity. Otherwise it reads the rest of the caller buffer from the shared reader and returns the combined count. This preserves the deferred EOF behavior covered by the VM `read`/`bytesavailable` regression while allowing reopened shared input to coalesce.

## Verification
- [x] Source change committed directly to `main`.
- [ ] Run the three focused object regressions and full suite.
- [ ] Resolve disk-space blockage affecting VM package compilation before treating full-suite output as complete.
- No new test files; CI results ignored.
