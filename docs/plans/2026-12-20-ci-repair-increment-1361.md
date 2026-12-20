# Increment 1361 — Repair CI parser build and VM regression failures

Date: 2026-12-20
Branch: `main`
Failing CI: #50588369794
Test job: #156096588673
Head: `94430767a355c8c2f931667dbe056345907e0fc9`

## Evidence from CI diagnostics
- Go formatting step passed.
- Parser test build fails at `parser/parser_test.go:15680`: undefined identifier `pipelineResolver`.
- Parser coverage report contains only `mode: set`; Parser coverage cannot be measured until the test package builds.
- VM test suite reports failures in execution-stack/control-scope behavior, dictionary-stack rollback, and dictionary capacity.
- Lexer Fuzz passed; Parser fuzz and `go vet` cannot build Parser tests.
- Race and other downstream checks fail after test/build failures; they must be rerun after repairs.

## Plan

| Item | Work | Status |
|---|---|---|
| 1361.1 | Archive CI evidence and prioritize compile failure | [x] Complete |
| 1361.2 | Fix undefined `pipelineResolver` in Parser fuzz test using the same resolver semantics as `ParseSource` | [x] Complete — nil/default resolver restored |
| 1361.3 | Investigate and repair VM control-flow/execution-stack failures | [x] Complete — stale control-flow expectations corrected |
| 1361.4 | Repair dictionary-stack rollback and capacity test failures | [x] Complete — identity restoration bug fixed; dictionary test setup/semantics corrected |
| 1361.5 | Run/inspect CI again; confirm Parser coverage and all downstream gates | [ ] Pending |
| 1361.6 | Update plan/status/log with exact passing/failing evidence | [ ] Pending |

## Guardrails
- Stay on `main`.
- Keep Parser tests in `parser/parser_test.go` and VM tests in `vm/vm_test.go`.
- Fix production behavior where the implementation is wrong; correct tests only when their assumptions conflict with the actual documented/runtime contract.
- Do not mark any gate passed until CI provides evidence.


## Repair progress
- [x] Fixed Parser fuzz API parity test to use a nil/default resolver, matching `ParseSource` semantics. Commit: `483511511544aae51903523eb079bb01c5aafe5b`.
- [x] Fixed an actual VM rollback defect: `Execute` now snapshots, validates, and restores `userDictionaryIdentity` when an operator replaces the entire execution context. Commit: `85e11477143338d79f4b0913bab56338313a1ce0`.
- [x] Corrected VM test assumptions and setup: execstack bottom-to-top ordering; nearest-repeat test scope nesting; typed-nil marker comparison; stop preserves prior operands; reentrant Execute uses shared-guard error; cleardictstack retains systemdict only; systemdict capacity includes registered test operator; deferred rollback checks the registered operator name. Commit: `d5f7869e6db0f573f010777ca588c62f21b8fcf6`.
- [x] New CI run #50588836728 detected for latest test commit; job #156098016433 is queued.
- [ ] Inspect next CI result and repair any remaining failures.
