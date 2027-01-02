# Increment 4920 — remove duplicate PDF parser test declaration

## Root cause
The user reported a package-level compile error:
`TestParsePDFReferenceIntegerToken redeclared in this block`.
Inspection of `main` confirmed the function was declared in both `render/render_test.go` and `render/pdf_selection_test_helpers_test.go`. No test cases ran because the package failed to compile.

## Fix
- Retained the more comprehensive, architecture-portable table-driven test in `render/render_test.go`.
- Removed only the duplicate test function from `render/pdf_selection_test_helpers_test.go`.
- Preserved the selection helper and all unrelated PDF extent/reference tests in that file.
- Re-fetched both files and verified exactly one declaration remains.

## Validation
- The user's compiler failure corresponds to parent HEAD `c0460e485e84c8ad784d14216494584691445984` (2026-12-27).
- Source-level verification confirms one declaration across the two files.
- Go commands cannot be run in this GitHub editing environment.
- Required follow-up on this exact revision:
  - `gofmt -w render/render_test.go render/pdf_selection_test_helpers_test.go`
  - `go test ./render -run 'TestParsePDFReferenceIntegerToken|TestPDFObjectExtents|TestValidatePDFObjectReferences' -count=1`
  - `go test ./... -json -timeout=300s`

## Next
After the package compiles, continue PDF parser validation from the new test baseline. Treat any subsequent test failure separately from this compile-time redeclaration.
