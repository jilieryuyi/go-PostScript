## 2027-01-01 — Increment 5882: exact EPS JPEG output-budget boundary

- Extend the real `brand-parsinta.eps` JPEG output-budget regression to measure the byte-slice baseline and require both byte-slice and Reader APIs to succeed when `MaxOutputBytes` equals the exact encoded length.
- The byte-slice result must remain byte-identical to the unlimited baseline. The Reader must preserve a caller-owned `prefix` and append byte-identical JPEG output.
- Retain the one-byte rejection checks for both APIs; the Reader rejection must preserve the existing prefix and write no more than the configured budget.
- **Local validation pending:** `go test ./render -run '^TestRenderEPSBrandParsintaInlineASCII85JPEGHonorsOutputBudget$' -count=1 -timeout=120s`.
- This GitHub editing session cannot execute Go tests; no pass is claimed.

