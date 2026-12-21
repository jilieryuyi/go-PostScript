# Increment 1855 — preserve shared Flush ordering with pushed-back deferred EOF

## Goal
Exercise the combined ReadWrite boundary where a shared endpoint returns its final data together with EOF, the caller pushes back the final byte, and a subsequent Flush publishes staged output and drains the newly visible bytes.

## Coverage
- Reuse `sharedFlushAppendStream` and `object/object_test.go`; do not add a test file.
- Make the fixture optionally return data and EOF together without changing existing fixture defaults.
- Read the initial bytes with deferred EOF, call `UnreadByte`, and verify `BytesAvailable` reports the pushed-back byte.
- Flush staged output; verify the pushed-back byte is discarded as part of input flush, newly published bytes are drained exactly once, and EOF is re-latched.
- Verify the file remains open and subsequent reads remain at EOF.

## Progress
- [x] Add an opt-in data-plus-EOF mode to the existing shared Flush fixture.
- [x] Add the combined pushback + deferred EOF + shared Flush regression in `object/object_test.go`.
- [x] Correct the scripted reader call-count assertion for data+EOF being returned in one call.
- [ ] Run gofmt and focused/full Go tests.
- [ ] Run Race, configured Fuzz, Vet, coverage gates, and hosted CI; repair failures without stopping development.

## Validation status
- Hosted CI lookup for the current main HEAD returned no workflow runs or status checks; no CI pass/failure can be claimed yet.
- Local clone/test execution was blocked because the environment could not resolve github.com.
- Keep formatting, focused/full tests, Race, configured Fuzz, Vet, coverage, and hosted CI as pending gates.

Status: regression implementation committed; validation pending.
