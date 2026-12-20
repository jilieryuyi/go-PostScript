# Increment 1339 — Binary cycle fuzz graph and mixed-byte alias assertions

Date: 2026-12-20
Target branch: `main`
Base: `4ee4d66d47e0bf0ca7348e2941c5214d35799fd0`

## Evidence

- #3491's `FuzzBinaryObjectNodeSharedNodeDualCycleRetryParity` failure came from a malformed test graph: X's three contiguous children were intended to be Y, Z, and an integer scalar, but the table placed W between Z and the scalar. The range reference therefore materialized W where the assertion expected an integer.
- The mixed-byte alias test repeated the same invalid triple-overlap assumption corrected in Increment 1337: A/B and B/bridge share different offsets, not one common byte.
- The resolver parity fuzz call site now uses the parser-stage Resolver, matching the public API.

## Plan

- [x] Reorder the fuzz object's table so X's contiguous range contains Y, Z, and scalar; move W to the final record and update Z's reference and alternate entry indexes.
- [x] Assert mixed byte aliases at the two distinct overlap offsets independently.
- [x] Verify the exact resolver parity fuzz call uses `NewWithSystemNameResolver(tokens, pipelineResolver)`.
- [ ] Run focused fuzz seeds and Parser tests on this exact source commit.
- [ ] Validate all remaining packages and CI checks; update status only from actual runner results.

## Files

- `parser/parser_test.go`: graph fixture and alias assertion corrections; no new test file.
- `docs/plans/2026-12-20-parser-binary-cycle-fuzz-and-alias-increment-1339.md`: incremental archive.
- Development plan/status/log: updated.
