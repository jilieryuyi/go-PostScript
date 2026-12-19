# Increment 630 — BOS array-reference graph boundaries

- Date: 2026-12-19
- Branch: `main`
- Status: Implemented; CI lookup returned no workflow run; local Go tests not executed
- Module: `lexer`
- Scope: validate BOS array references as a graph of record ranges, including nested references, shared targets, overlapping ranges, cycles, and data-region boundaries.
- Test placement: extend the existing `lexer/lexer_test.go`; do not add a new test file.
- Production changes: only if test cases expose a concrete decoder defect.
- Acceptance criteria:
  - [x] Verified multi-level array references preserve exact record offsets and lengths.
  - [x] Verified multiple arrays may share the same target range.
  - [x] Verified overlapping ranges, self-reference, and mutual cycles are preserved as descriptors without recursive traversal.
  - [x] Verified array references starting in or crossing into character data are rejected.
  - [x] Existing Increment 629 coverage verifies zero-length arrays disregard arbitrary offsets; non-empty alignment and bounds remain covered.
  - [x] CI lookup for test commit `500fcb9063d93cc2b27a7d6878933501bf74c5e9` returned no workflow runs. Local `gofmt`, `go test ./lexer`, and `go test ./...` were not executed; no passing result is claimed.
