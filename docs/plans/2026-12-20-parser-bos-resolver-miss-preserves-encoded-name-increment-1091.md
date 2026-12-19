# Increment 1091 — BOS Resolver miss preserves encoded-name semantics

## Goal
Lock down the end-to-end Parser contract when a configured system-name Resolver returns a candidate string with `found=false`: the candidate must not replace the encoded payload, and the encoded name's literal/executable semantics must remain intact.

## Findings
- `resolveSystemName` already has a direct unit test for preserving a candidate string alongside `found=false`.
- The BOS materializer only replaces `obj.Value` when `found=true`; unresolved Type 3 records remain `lexer.EncodedName`.
- Type 3 executable state is derived from `EncodedSystemName.Literal`; Type 6 remains an immediately-evaluated-name token and does not inherit the Type 3 executable bit.
- There is no focused Parse-level regression proving that the resolver's unaccepted candidate does not leak into the final BOS AST for both ordinary and immediately evaluated names.

## Incremental checklist
- [x] Inspect current Resolver containment tests and BOS materialization semantics.
- [x] Confirm the missing coverage is end-to-end miss behavior, not direct resolver return behavior.
- [x] Archive this incremental plan before modifying tests.
- [x] Add one grouped Parse-level regression in `parser/parser_test.go` covering executable Type 3, literal Type 3, and Type 6 encoded system names.
- [x] Assert exactly one resolver call per encoded occurrence, unchanged `EncodedSystemName` payload, correct token kind, and correct executable flag.
- [ ] Keep the increment test-only and colocated; no new test file.
- [ ] Inspect Go CI and Runner Diagnostic for current `main`; distinguish queued infrastructure from actual test failures.
- [ ] Run focused Parser tests and `go test ./...` only when an execution runner is available; record results without claiming unobserved passes.

## Validation state
- Prior Go CI #3195 (run `50527765490`) was pending with no jobs at the last check.
- Runner Diagnostic #2809 (run `50527765461`) was queued with validation job `155907155862` and no logs.
- Test commit: `f78ef81967c5c30ade8f7bc21eea8f43b397c0ab`.
- Go CI #3196 (run `50527946674`) is pending with no jobs at inspection.
- Runner Diagnostic #2810 (run `50527946625`) is queued; no runner job logs are available.
- No test execution result is available yet; do not mark tests passed.
