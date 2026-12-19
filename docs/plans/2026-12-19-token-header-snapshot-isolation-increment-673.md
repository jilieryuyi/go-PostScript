# Increment 673 — Token header snapshot isolation fuzzing

- Date: 2026-12-19
- Branch: `main`
- Status: Planned
- Module: `parser`
- Scope: caller mutation of token headers after parser construction, across both successful and failed parse outcomes.
- Test placement: extend `parser/parser_test.go`; no additional test file.
- Existing coverage review: parser tests already contain extensive deep payload graph, overlapping-slice, shared BinaryObjectSequence, and mutable-payload snapshot tests. This increment avoids duplicating those payload-cloning cases and targets the remaining top-level token-header lifecycle.
- Acceptance criteria:
  - [ ] Add bounded fuzz coverage for valid and invalid initial token streams.
  - [ ] Mutate caller-owned token Kind, Text, Value, Start, End, and slice entries after New.
  - [ ] Verify Parse observes the construction-time snapshot, not the mutated source.
  - [ ] Verify successful result token metadata/value and failed SyntaxError message/position remain stable.
  - [ ] Verify repeated Parse returns the identical cached Program/error after further source mutations.
  - [ ] Keep tests in `parser/parser_test.go`; no production changes unless a reproducible defect is exposed.
  - [ ] Update this plan, `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and `docs/DEVELOPMENT_LOG.md`.
  - [ ] Record formatting, focused/full tests, fuzz, race, and coverage accurately.
- CI policy: CI failures do not block independent increments.
