# Increment 4921 — make the parser boundary test name collision-proof

## Repeated failure and diagnosis
The user reported the same compile error again, naming:
- `render/render_test.go:12573`
- `render/pdf_selection_test_helpers_test.go:34`

A fresh read of remote `main` after Increment 4920 showed the helper file contains zero declarations of `TestParsePDFReferenceIntegerToken`; the main test file contained exactly one. Thus the repeated diagnostic does not match the current remote file contents and is consistent with a stale local checkout or test workspace.

## Defensive change
Renamed the retained, comprehensive table-driven parser test from `TestParsePDFReferenceIntegerToken` to `TestParsePDFReferenceIntegerTokenBoundaries` in `render/render_test.go`. If a consumer's workspace still has the stale helper-file declaration, the two test names can no longer collide.

## Source verification
- `render/pdf_selection_test_helpers_test.go`: old test name count = 0.
- `render/render_test.go`: old test name count = 0; new test name count = 1.
- The PDF page-content selection helper and unrelated object extent/reference tests remain in the helper file.

## Validation
- The repeated user report predates this rename and corresponds to parent HEAD `7cdfbfa5cc104e508bbd9eaba5c2931052fc9374` (2026-12-27).
- Go tests have not been executed in this GitHub editing environment.
- Required commands on this revision:
  - `gofmt -w render/render_test.go render/pdf_selection_test_helpers_test.go`
  - `go test ./render -run 'TestParsePDFReferenceIntegerTokenBoundaries|TestPDFObjectExtents|TestValidatePDFObjectReferences' -count=1`
  - `go test ./... -json -timeout=300s`

## Important checkout note
Because remote `main` no longer has the old helper declaration, if the same old line-34 diagnostic persists after syncing this commit, the test command is almost certainly running against a different branch, commit, or working directory. Confirm `git rev-parse HEAD` and `git status --short` in that exact test workspace before making further code changes.
