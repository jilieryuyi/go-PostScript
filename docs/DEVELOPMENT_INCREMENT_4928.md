# Increment 4928 — eliminate fragile whitespace rune literals

## Reported failure
The user again reported compile errors at `render/pdf.go:747-748` for multi-character rune literals.

## Source inspection
At the start of this increment, remote `main` already contained the valid single-character Go escapes at those lines, introduced by commit `d9721bcd7f7266471e4dba344eec80116ca2177a`. The repeated diagnostic therefore appears to originate from a checkout older than that commit or from a different revision; it does not match the fetched current source.

## Change
- Removed all four whitespace rune comparisons from the inline-image hexadecimal-string validator.
- Reused the existing `isPDFContentWhiteSpace(value)` helper, which is already the canonical predicate for PDF whitespace.
- Added a regression test with space, tab, CR, and LF inside a valid inline-image hexadecimal string.

## Validation
- Changes committed to remote `main`.
- Source was fetched again and reviewed.
- No Go tests have been executed in this environment; the reported failure applies to the previously tested checkout.
- Required on the new exact revision: gofmt, focused inline-image tests, `go test ./... -json -timeout=300s`, and `go vet ./...`.
- **Status: IMPLEMENTED / SOURCE REVIEWED / VALIDATION PENDING.**

## Next
Update the local checkout to the commit below before rerunning tests. If the exact same diagnostic persists, capture `git rev-parse HEAD` and the literal source lines from that checkout to identify revision drift.
