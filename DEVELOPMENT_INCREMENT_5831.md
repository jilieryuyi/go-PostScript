# Increment 5831 — finish an ASCII85 source when chained FlateDecode reaches EOF

- Reviewed the latest root `debug.log` at main commit `b51ce769b723f9d2e10bf6dd315e5b35d118caf9`.
- `filters` and `document` pass. The new VM chain test fails because zlib correctly stops at the end of its compressed member without asking the upstream ASCII85 filter for its own EOF; consequently the PostScript `~>` delimiter remains unread.
- Keep standalone FlateDecode behavior unchanged: draining a raw currentfile after a zlib member would consume following PostScript syntax. Track filter-file provenance in the execution context and, only when FlateDecode wraps an ASCII85Decode file, drain that upstream filter when the zlib reader reaches EOF. This consumes exactly the ASCII85 terminator while preserving the raw currentfile tail.
- Added a focused reader wrapper with close ownership retained by the Flate filter; closing it does not close the ASCII85 source or currentfile.
- The existing `TestFilterOperatorFlateDecodeChainsAfterASCII85` is the regression for decoded bytes, delimiter consumption, tail preservation, and close ownership.
- **Validation pending:** `go test ./vm -run '^TestFilterOperator' -count=1 -timeout=60s`. The GitHub editing environment cannot execute Go tests.
