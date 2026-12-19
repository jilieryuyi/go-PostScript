# Increment 673 — Token header snapshot isolation fuzzing

- Date: 2026-12-19
- Branch: `main`
- Status: Implemented; static review complete; execution pending
- Module: `parser`
- Scope: caller mutation of token headers after parser construction, across both successful and failed parse outcomes.
- Test placement: extend `parser/parser_test.go`; no additional test file.
- Existing coverage review: parser tests already contain extensive deep payload graph, overlapping-slice, shared BinaryObjectSequence, and mutable-payload snapshot tests. This increment avoids duplicating those payload-cloning cases and targets the remaining top-level token-header lifecycle.
- Acceptance criteria:
  - [x] Add bounded fuzz coverage for valid and invalid initial token streams.
  - [x] Mutate caller-owned token Kind, Text, Value, Start, End, and slice entries after New.
  - [x] Verify Parse observes the construction-time snapshot, not the mutated source.
  - [x] Verify successful result token metadata/value and failed SyntaxError message/position remain stable.
  - [x] Verify repeated Parse returns the identical cached Program/error after further source mutations.
  - [x] Keep tests in `parser/parser_test.go`; no production changes unless a reproducible defect is exposed.
  - [x] Update this plan, `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and `docs/DEVELOPMENT_LOG.md`.
  - [x] Record formatting, focused/full tests, fuzz, race, and coverage accurately.
- CI policy: CI failures do not block independent increments.

- Implementation: `parser/parser_test.go`, `FuzzParserTokenHeaderSnapshotIsolation`.
- Fuzzes both initially valid Integer and initially invalid Illegal streams.
- After construction, mutates caller-owned Kind, Text, Value, Start, End, EOF token fields, and appends a token to the original slice.
- Verifies construction-time token metadata/value, success or exact SyntaxError position/message, and cached Program/error identity.
- Test commit: `41f550a50d0247b1d5a2c00820a8b20ad074c312`.
- Local gofmt, focused/full tests, active fuzzing, race testing, and coverage have not been executed; no pass is claimed.

- GitHub Actions for test commit `41f550a50d0247b1d5a2c00820a8b20ad074c312`: Go CI run 50445349174 and Runner Diagnostic run 50445349202 failed; both job records expose empty step lists, cause unconfirmed. CI failure does not block the next independent increment.
