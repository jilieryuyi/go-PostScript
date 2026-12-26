# Increment 4421 — PDF image sample mismatch diagnostics

- **Status:** PARTIAL. This increment improves fault localization; it does not claim the reported PDF validation regression is repaired.
- Updated `render/pdf.go` so a Flate decoding failure is reported separately from a decoded/source sample mismatch.
- Sample mismatch errors now include decoded and expected byte counts, the first differing byte offset, and the decoded/source byte values (or `<end>` when lengths differ).
- Extended `TestValidatePDFResourceObjectTypes` with a deliberately mismatched RGB source sample and an assertion for the first-difference diagnostic.
- Strict decoded-sample equality remains enforced; no validation was weakened.
- **Verification:** Not run in this environment. The GitHub connection permits repository reads/writes, but the local container cannot resolve `github.com` to clone the repository, so `gofmt`, focused tests, and `go test ./... -json -timeout=300s` could not be executed. The user's nine reported failures therefore remain unverified.
- **Next priority:** Run the focused PDF resource tests and use the new mismatch details to repair the underlying stream/source-sample discrepancy, then rerun the full suite. Do not mark this regression COMPLETED until the focused tests and full suite pass.

