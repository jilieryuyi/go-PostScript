# Increment 1351 — Parser historical-regression contract audit

Date: 2026-12-20  
Branch: `main`

## Scope

Review current Parser tests and implementation against the specific failure signatures recorded from the older CI #3491 revision. This is a source-level audit only; CI #3513 remains queued, so none of these contracts are claimed to have passed execution.

## Findings

- The current `TestParseSourceEndToEnd` explicitly expects the lexer error for unsupported Display PostScript encoded user-name token 147, matching the current public lexer contract rather than the older expected message from the historical log.
- The overlapping BOS roots test currently asserts parser cursor `4` after three BOS roots plus EOF, not the old expected `3`.
- The preflight/runtime cursor test now distinguishes runtime illegal-token cursor `4` from preflight malformed-payload/unknown-kind cursor `0`.
- The later invalid BOS reference test currently expects `binary array reference is outside sequence`, checks the later BOS source position, confirms zero resolver callbacks, and verifies parser cursor/depth rollback to `0/0`.
- Shared cyclic BOS tests across procedure/dictionary contexts assert no resolver calls and full cursor/depth rollback when depth preflight fails.
- Nested BOS snapshot mutation tests assert caller-owned data can be mutated by the resolver without changing the detached parser snapshot, and verify resolver invocation is cached once.
- Test organization remains consolidated: Parser tests in `parser/parser_test.go`; VM tests in `vm/vm_test.go`.

## Plan and completion

- [x] Recheck canonical CI #3513 and confirm it is still queued with no logs.
- [x] Inspect current parser/parser_test.go for the historical failing scenarios.
- [x] Inspect current parser/parser.go preflight, resolver, cursor and binary-reference paths.
- [x] Verify current test expectations differ from the old failure expectations in the relevant areas.
- [x] Confirm test files remain grouped by module.
- [x] Archive this audit as an incremental plan.
- [ ] Wait for CI #3513 to execute and establish which current contracts pass at runtime.
- [ ] Apply targeted fixes only for failures reproduced on the current source revision.
- [ ] Complete full test, 100% Lexer/Parser coverage, race, fuzz and vet gates.

## Decision

No Parser source patch is justified by the inspected evidence: the historical failure expectations have been updated in the current test source, and the current implementation contains corresponding preflight and rollback paths. Execution evidence is still required. Do not treat source assertions as a substitute for CI.
