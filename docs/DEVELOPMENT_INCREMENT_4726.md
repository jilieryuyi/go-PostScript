# Increment 4726 — make PDF page delivery ownership explicit

- Remove the unused `events []paintEvent` field from `pdfVectorPage`.
- Document the ownership boundary: the `showpage` delivery callback converts each selected page's ordered paint-event snapshot into PDF content and page-local resources; the completed page record contains only serialized page data and canonical resource references.
- This prevents future code from accidentally attaching interpreter paint-event snapshots to retained page records and undermining Increment 4725's page-at-a-time lifetime improvement.
- No rendering semantics or public API change.
- **Validation: pending.** This GitHub editing session cannot run `gofmt`, focused Go tests, `go test ./...`, or `go vet ./...`. Run the full suite on this commit before treating the cleanup as verified.
