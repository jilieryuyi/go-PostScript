# Increment 1338 — BOS valid-root assertions and resolver parity follow-up

Date: 2026-12-20
Target branch: `main`
Base: `3c8e0e7b183a8567e7de91bf8bf15c43d0067876`

## Plan

- [x] Correct the remaining fuzz parity pipeline to pass `pipelineResolver` into `NewWithSystemNameResolver`; the earlier one-line correction had matched a different call site, leaving this fuzz test unchanged.
- [x] Update the nested BOS capacity-tail test's AST assertions to expect the now-valid integer roots rather than empty BOS arrays.
- [x] Correct the peer-payload failure diagnostic to report the capacity-tail slot actually inspected.
- [ ] Run focused Parser tests/fuzz seeds and full CI on this exact source.
- [ ] Continue tracking current CI output for any remaining Parser, VM, Race, Vet, and coverage failures.

## Files

- `parser/parser_test.go`: focused assertions only; no new test file.
- `docs/plans/2026-12-20-parser-bos-valid-root-and-resolver-parity-increment-1338.md`: incremental archive.
- Development plan/status/log: updated.
