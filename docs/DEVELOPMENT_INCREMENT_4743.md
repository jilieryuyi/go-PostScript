# Increment 4743 — reuse cross-page image sample digests

- Recorded the user-reported full-suite pass for Increment 4742 on parent HEAD a5f3e46a4bc631dd61a5ce04f217810d76613657.
- Cache RGB/gray and alpha SHA-256 digests during cross-page sample-plane canonicalization.
- Reuse cached digests during vector PDF image and soft-mask deduplication while retaining byte-wise collision checks.
- Keep the uncached digest fallback for callers that skip incremental page sharing.
- Add tests verifying cached RGB/alpha digests and validity.
- Validation pending: gofmt, focused tests, full suite, and go vet.
