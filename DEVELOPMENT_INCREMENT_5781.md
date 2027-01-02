# Increment 5781: match EPS/PDF corpus references case-insensitively

## Changes

Hardened the dynamic filled-icon PDF corpus discovery added in Increment 5780. The test now indexes all .pdf entries by lower-cased filename stem, then pairs .eps sources by the same normalized stem. This makes reference discovery independent of .PDF versus .pdf casing on case-sensitive filesystems. Ambiguous duplicate PDF references for one normalized stem fail explicitly rather than selecting an arbitrary file. Missing pairs continue to be logged and skipped.

## Validation

- The latest supplied root debug.log ran only the focused VM rlineto tests and passed (vm 0.096s, exit 0). It did not run the PDF corpus test.
- Pending after this discovery change: go test ./render -run '^TestRenderEPSRepositoryCorpusPDFPageGeometry$' -count=1 -v -timeout=120s.
- No local Go execution was performed in this GitHub editing session; no pass is claimed for this change.
