# Increment 1273 — BOS secondary character offsets and CI cleanup

Date: 2026-12-20
Branch: `main`

## Evidence
- CI #3421 (run `50570693999`, commit `5f92e44`) completed with failure.
- Go formatting failed only because of one extra blank line before newly appended tests in `parser/parser_test.go` and `vm/vm_test.go`.
- The BOS regression introduced by the previous correction incorrectly required every string/name offset to be 8-byte aligned. Existing BOS fixtures confirm only the earliest character-data region boundary must align; later string/name references may begin at unaligned byte offsets within that region (e.g. offsets 16 and 18).
- Lexer/Parser coverage profiles were produced. Parser reached 100.0%; Lexer reported 99.6% (755/758 statements) with three uncovered blocks. Do not claim the coverage gate passed.
- Parser tests also show two older public Parse() assertions expecting negative offsets, while the new helper contract expects offset normalization to zero. Align the older assertions with the documented diagnostic contract without changing error messages or line/column coordinates.
- Other independent failures remain in parser BOS graph/cycle traversal, parser cursor rollback, Object indirect-cycle handling, and VM execution/dictionary behavior; they are not part of this increment.

## Tasks
- [x] Archive this plan before source changes.
- [x] Removed per-reference string/name alignment rejection; earliest character-data region boundary remains 8-byte aligned.
- [x] Kept out-of-range offsets and partial object-record boundaries rejected with their established diagnostics.
- [x] Removed redundant final alignment and array-range fallback branches after proving the preceding record scan and bounds classification cover those cases.
- [x] Updated the two Parse() diagnostic-position expectations to offset zero while preserving line/column values.
- [x] Removed the gofmt-only extra blank lines in existing `parser/parser_test.go` and `vm/vm_test.go`.
- [x] Added the staged BOS-header CRLF regression to existing `lexer/lexer_test.go`; no new test files.
- [ ] CI #3422 (run `50571221778`, commit `df2e175`) is queued; await full tests, Race, Lexer/Parser coverage, Fuzz, and Vet.

## CI history
- #3420 (run `50570567969`): failed before tests due malformed `vm/operatorStore` syntax and unused local in `lexer/binary.go`.
- #3421 (run `50570693999`): VM syntax and unused-local blockers were fixed; Lexer/Parser tests then ran. Lexer/Parser Fuzz and Vet passed; full tests and Race failed. Lexer coverage 99.6%, Parser coverage 100.0%. Go formatting failed on two extra blank lines.
- Current corrective target is a new CI run after this increment's changes. No validation pass is claimed.
