# Increment 4734 — size PDF page-selection output to captured pages

- PDF page-selection assembly now preallocates its result slice from the number of captured pages rather than the total source-document page count. Selected-page capture intentionally retains only requested pages, so sparse high-page selections no longer reserve a full-document pdfVectorPage backing array.
- Preserve selector order and existing missing-page validation.
- Add a million-page synthetic regression selecting two distant pages; assert both requested output order and exact slice capacity.
- Validation: pending. This GitHub-only editing session cannot run gofmt, focused tests, go test ./... -json -timeout=300s, or go vet ./.... The latest user-reported full-suite pass predates this change.
