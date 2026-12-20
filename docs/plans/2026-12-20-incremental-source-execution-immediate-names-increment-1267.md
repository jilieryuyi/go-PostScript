# Increment 1267 — incremental source execution and immediate-name substitution

Date: 2026-12-20
Branch: `main`
Status: planned; source implementation pending.

## Goal
Introduce an opt-in incremental source execution path that makes ASCII `//name` and BOS Type 6 perform dictionary-stack lookup at scan/materialization time, without weakening the existing batch Parser preflight contract.

## Architecture
- Keep `lexer`, `parser`, and `object` package dependencies acyclic.
- Use a neutral lexer token payload wrapper for an already-resolved arbitrary runtime object; object conversion recognizes the wrapper and returns the contained object directly while preserving source positions.
- Add an incremental parser entry point or a bounded token-slice adapter that parses exactly one complete top-level object at a time. Existing `Parser.Parse()` whole-stream validation and memoization remain unchanged.
- Add `Interpreter.ExecuteSource([]byte)` (or a comparably explicit API) that holds one execution admission guard for the whole source stream, scans one top-level object, applies immediate-name resolution using the current `DictionaryStack`, converts it, executes it, then continues scanning.
- Do not call public `Execute` recursively per object if it would reopen the execution guard or change failure rollback semantics. Factor a guarded internal execution loop that can consume successive top-level objects under one admission/cleanup transaction.
- ASCII `//name`: resolve nearest dictionary binding at the scanner encounter point; substitute the value, never execute it; missing binding returns `ErrUndefinedName`.
- BOS Type 6: first resolve system-name index to canonical name, then perform the same dictionary lookup at stream materialization time. Preserve the separate BOS Type 3 literal/executable attribute rules.
- Existing batch APIs retain explicit unresolved `ImmediateNameKind` behavior for tooling that lacks a live execution context.

## Required regression coverage (append to existing module test files)
- `lexer/lexer_test.go`: neutral resolved-object token wrapper invariants if the wrapper is introduced at the lexer boundary.
- `parser/parser_test.go`: bounded one-root parsing, delimiter handling, malformed trailing token isolation, and preservation of existing whole-stream preflight guarantees.
- `object/object_test.go`: resolved runtime object payload is returned unchanged (identity, composite children, access attributes, and source span).
- `vm/vm_test.go`: source-order `def` then `//name`; procedure-body early binding; later redefinition does not change the substituted value; procedure value is substituted but not executed; missing name errors during scan; BOS Type 6 parity; execution guard/rollback and state reuse.
- Keep each module's tests in its existing test file; no new test files.

## Plan
- [ ] Inspect and factor the existing Execute guard, cleanup, scheduling, and object execution loop without changing Execute behavior.
- [ ] Add a neutral resolved-object token payload and validate malformed wrapper values.
- [ ] Add parser support for one-root incremental parsing without weakening Parse() preflight.
- [ ] Add object conversion pass-through for resolved arbitrary runtime objects.
- [ ] Add source scanner orchestration and ASCII immediate-name lookup.
- [ ] Add BOS Type 6 canonical-name plus dictionary-value substitution.
- [ ] Add grouped cross-layer and end-to-end regressions.
- [ ] Run gofmt, focused tests, full `go test ./...`, race, fuzz, vet, and Lexer/Parser coverage checks.
- [ ] Inspect CI result after source push; if runner remains queued/fails without logs, continue independent development and report validation honestly.

## Risks / acceptance criteria
- No source token after the immediate name may be scanned before lookup has happened.
- Definitions from already executed top-level objects must be visible to later immediate names.
- Definitions inside an unexecuted procedure must not run during scan; any `//name` inside it resolves against the current outer dictionary stack.
- Substituted procedures, arrays, dictionaries, strings, names, and operators are values; do not execute a substituted procedure or operator as part of substitution.
- A failure must not leave a non-empty execution stack, corrupt dictionary stack identities, or make the interpreter unusable for a later execution.
- Existing Parser preflight tests and existing Execute behavior must remain intact.

## CI baseline
- CI #3396 (run `50565121521`) targets prior source commit `d2407bf18403d9420dc99f8a9bbe39e2a75dc5f2`; status was `pending`, test job `156024275217` queued without steps/logs at the start of this increment.
- Documentation-only commits do not alter Go source. Recheck the run before implementation pushes.
- No tests, formatting, coverage, race, fuzz, or vet passes are claimed.


## CI checkpoint update — run #3396
- Run `50565121521`, source head `d2407bf18403d9420dc99f8a9bbe39e2a75dc5f2`, has started.
- `Check Go formatting`: failed; the test step was skipped. The job-log download endpoint currently returns 404, so the offending path is not yet known.
- Lexer and Parser coverage collection completed; the 100% Lexer/Parser statement coverage enforcement step completed successfully.
- Lexer grammar fuzz completed successfully.
- Race detector completed with failure; its diagnostic log is not currently retrievable.
- Parser source fuzz is still running at the last check; arbitrary-token fuzz and vet have not yet run.
- These results are not a green CI run. Do not infer the race failure cause or claim the full tests passed.


## Follow-up — Increment 1266 CI repair
- [x] Retrieved the completed CI #3396 job logs and identified the formatting-only failures: one redundant blank line in `parser/parser_test.go`, four in `vm/vm_test.go`, and one trailing blank line in `lexer/lexer_test.go`.
- [x] Removed only those gofmt-reported blank lines; no test logic or production code was changed.
- [x] Formatting repair commits: `27728173176daa19b190c5811e22a5dff7d87b51`, `642aff0cdb11f635a8f6570e242935df46ec0693`, `f28b6721d5f4cdd0986a559992c57ae2050fe940`.
- [x] New Go CI #3399 (run `50565821426`) is running against the formatting repair commit; runner setup/checkout succeeded and Go setup was in progress at last check.
- [x] CI #3396 final details: coverage enforcement succeeded; Lexer, Parser-source, and arbitrary-token fuzzing succeeded; go vet succeeded; the full test step was skipped after gofmt failure; race step failed with many test assertion failures and zero `WARNING: DATA RACE` reports in its log. The race failures are not yet diagnosed.


## CI #3399 interim checkpoint
- Run `50565821426` on source commit `f28b6721d5f4cdd0986a559992c57ae2050fe940`.
- Go formatting now passes.
- Main `go test ./...` completed with failure; the job diagnostic artifact is not yet available at this checkpoint, so failing package/test details remain unknown.
- Lexer and Parser coverage collection and 100% coverage enforcement completed successfully.
- Race detector is still running; fuzz and vet steps are pending.


## CI #3399 final diagnosis
- Run `50565821426` completed with conclusion `failure` on source commit `f28b6721d5f4cdd0986a559992c57ae2050fe940`.
- `Check Go formatting`: passed after the whitespace-only repair.
- `go test ./...`: failed. Top-level failing tests: Lexer 15, Object 24, Parser 31, VM 40 (110 total).
- Race test: failed on the same package/test assertion failures; the race log contains zero `WARNING: DATA RACE` reports. It is not evidence of a detected data race.
- Lexer/Parser coverage collection and 100% statement coverage enforcement passed.
- Lexer grammar fuzz, Parser source fuzz, arbitrary-token parser fuzz, and `go vet` passed.
- Downloaded and inspected `go-ci-diagnostics` artifact `17341700130`; downloaded and inspected `parser-coverage-reports` artifact `17340888036`.
- CI run is not green. No local Go test execution is claimed.
- Increment 1267 streaming implementation is explicitly gated on restoring a trustworthy green baseline; do not layer new runtime changes on top of 110 unresolved failures.


## Dependency gate
- [ ] Do not start the source implementation for Increment 1267 until the existing Lexer/Object/Parser/VM baseline is green, or until any deliberately superseded tests are corrected with documented PLRM/API rationale.
- [ ] Prioritize CI stabilization under Increment 1268 and rebase this feature plan only after a clean baseline.
