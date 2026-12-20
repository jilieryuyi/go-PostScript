# Increment 1337 — Parser binary-position oracle and zero-length alias assertions

Date: 2026-12-20
Target branch: `main`
Base: `a693b6d8f637bccde26f84596cfb0138aa66ae53`

## Evidence

- The #3491 BOS source-position fuzz failures used a test oracle that treated isolated CR/LF-valued normal BOS header metadata bytes as physical line endings. The lexer intentionally treats isolated header-field bytes as metadata while counting actual CRLF pairs, including pairs spanning the header boundary.
- The zero-length byte-view test compared a mutation at backing offset 4 against the A view's backing offset 2. A/B overlap at offset 2 and B/bridge overlap at offset 4; the three views have no common byte, so each overlap edge must be asserted separately.

## Plan

- [x] Update both BOS source-position fuzz oracles to treat isolated CR/LF values in normal header metadata as data while preserving CRLF pair accounting.
- [x] Correct the transitive zero-length byte-view test to mutate the two overlap edges independently and assert non-overlapping bytes remain isolated.
- [x] Keep tests grouped in `parser/parser_test.go`; no new test file.
- [ ] Run focused fuzz seeds and Parser tests on this exact commit.
- [ ] Reconcile remaining fuzzed binary-node source-position expectations and VM failures using current-source CI output.

## Files

- `parser/parser_test.go`: two oracle corrections and one overlap assertion correction.
- `docs/plans/2026-12-20-parser-position-oracle-and-byte-alias-increment-1337.md`: this archive.
- Development plan/status/log: incremental status.
