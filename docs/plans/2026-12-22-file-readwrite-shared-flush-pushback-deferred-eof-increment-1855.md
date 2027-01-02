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
- Source commit `3d571528296190319ab196fd9a3738ccfa95310f` is covered by Go CI run #5243 (`50860147750`); its `test` job is queued and has no executed steps yet. This is pending, not a pass.
- The latest documentation-only HEAD has no separate workflow/status result exposed; source validation remains tracked against #5243.
- Local clone/test execution was blocked because the environment could not resolve github.com.
- Keep formatting, focused/full tests, Race, configured Fuzz, Vet, coverage, and hosted CI as pending gates.

Status: regression implementation committed; validation pending.
