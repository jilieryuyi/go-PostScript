# Increment 1296 — Caller token-record mutation isolation

- Date: 2026-12-20
- Branch: main
- Workstream: PS-001 — Parser token snapshot
- Status: regression added; execution and CI verification pending

## Context
Go CI #3452 (run 50576665953) remains queued. Existing snapshot tests extensively cover mutable payload graphs. This increment isolates the complementary contract: the parser must own its token-record slice, so later caller changes to token metadata or replacement of a token slot cannot mutate the parser's captured input.

## Tasks
- [x] Inspect CI #3452 status; do not treat queued work as a test result.
- [x] Review existing token payload snapshot regressions.
- [x] Add a regression covering token kind, text, value, start/end positions, executable flag, and replacement of another token slot.
- [x] Keep the regression in parser/parser_test.go.
- [ ] Run gofmt and focused Parser tests.
- [ ] Run full tests, race, vet, fuzz, and coverage.
- [ ] Confirm final CI and repair demonstrated failures.

## Acceptance criteria
- Parser token records have distinct storage from caller-owned token records.
- Mutating/replacing caller records after New does not change the Parser snapshot.
- Test remains in the consolidated Parser test file.
- No test pass is claimed without execution evidence.
