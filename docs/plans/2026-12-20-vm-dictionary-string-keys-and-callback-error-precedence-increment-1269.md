# Increment 1269 — VM dictionary string-key normalization and callback error precedence

Date: 2026-12-20
Branch: `main`

## Evidence
- Runtime PostScript strings are represented by `*object.String`, while `object.Dictionary` key validation currently accepts the text form (`string`) for StringKind and canonicalizes string/name keys to literal names.
- VM `operatorLoad`, `operatorStore`, and `operatorWhere` pass runtime string objects directly into DictionaryStack/Dictionary APIs. A runtime `*object.String` key therefore fails validation instead of being converted to its textual name.
- `Interpreter.Execute.executeOperator` currently returns interpreter-configuration/integrity errors before wrapping and returning an extension callback's own error. This masks the callback's actionable failure when both occur.
- Adobe PostScript Language Reference, Third Edition, §8.2, documents `round` ties as returning the greater integer (e.g. -6.5 -> -6). The current strict comparison for negative half ties is correct; the earlier source-audit suspicion that it should use <= was a false positive and must not be implemented.

## Tasks
- [x] Archive the incremental plan before source/test changes.
- [ ] Normalize readable runtime String objects into literal-name dictionary keys in VM lookup/write operators; reject unreadable/malformed string keys without consuming operands.
- [ ] Preserve an extension callback's returned error when the callback also mutates interpreter configuration or another guarded runtime invariant; retain integrity rejection when the callback returns nil.
- [ ] Add grouped regressions to existing `vm/vm_test.go` for `load`, `store`, and `where` with runtime String payloads, unreadable key atomicity, and callback-error precedence.
- [ ] Keep all tests in the existing VM module test file; create no per-case test files.
- [ ] Run gofmt, focused VM tests, full tests, race, fuzz, and vet where execution is available.
- [ ] Inspect and record CI #3410 diagnostics and the next validation run; do not mark validation complete without actual results.
- [ ] Incrementally update `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and this archive with commit/CI outcomes.

## Validation
- Baseline source audit is static only; no local Go test execution is available through the GitHub connection.
- Go CI #3409 (run `50568382389`) failed because of the extra closing brace at `lexer/binary.go:310`; the subsequent correction is included in commit `942024f2abacff19fa38058d1c7ec64c52987f29`.
- Go CI #3410 (run `50568731872`) passes gofmt but its `go test ./...` and race steps failed. Lexer fuzz passed; Parser fuzz was still running at the last inspection. Coverage enforcement also failed. Diagnostic artifact/log retrieval remains pending.
- No test, race, coverage, fuzz-complete, or vet pass is claimed for this increment.
