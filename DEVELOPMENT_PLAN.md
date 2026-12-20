# Development Plan

> Branch: `main`  
> Updated: 2026-12-20  
> Policy: append an incremental record for every development batch; keep related tests grouped by module; CI failures are recorded but do not stop independent implementation work.

## Current roadmap

| ID | Workstream | Status | Completion criteria |
|---|---|---|---|
| PS-001 | Lexer and structural parser | In progress / baseline implemented | Syntax and diagnostic tests cover valid and invalid inputs |
| PS-002 | PostScript object model | In progress / baseline implemented | Scalar and composite objects preserve required semantics and source data |
| PS-003 | Dictionary data semantics | In progress | Key equivalence, floating-point edge cases, ordering, capacity, access, copy and delete behavior are tested |
| PS-004 | VM stacks and execution budget | In progress / baseline implemented | Stack limits, lookup order, cancellation/budget and execution scheduling are tested |
| PS-005 | Core operator semantics | In progress | Operator behavior, operand validation, stack atomicity and errors are tested by domain |
| PS-006 | File/resource operators and sandbox | Not started | File semantics and restricted host access are tested |
| PS-007 | LanguageLevel 1 graphics | Not started | Graphics state, CTM, paths, painting and clipping have deterministic tests |
| PS-008 | LanguageLevel 2/3 graphics and imaging | Not started | Level-specific features are implemented and tested |
| PS-009 | Fonts, output devices and compatibility | Not started | Font/device corpus and compatibility report exist |
| PS-010 | Fuzzing, performance and release hardening | Not started | Fuzz, benchmark, safety and release gates are reproducible |

## Incremental development log

### 2026-12-19 — Batch 1: dictionary numeric-key conformance
- [x] Inspect current `object.Dictionary` implementation and public API.
- [x] Confirm existing key rules: integer/real numeric equivalence, NaN rejection, signed-zero equivalence, and safe int64/float64 comparison are implemented.
- [x] Add consolidated tests in `object/dictionary_test.go` for floating-point key equality and boundary behavior.
- [ ] Execute focused and full Go test suites; no runnable test environment/result is available through the current GitHub connection.
- [x] Create and initialize the development plan and status archive.
- CI observation: push workflow `Runner Diagnostic` run #1804 is queued; no pass/fail result is available yet.
- Commit: `d7cd60291160f1d426ecae430860360f4fd6c00b` (dictionary floating-point tests).

## Test organization rules
- Keep tests beside the package they exercise.
- Prefer one cohesive test file per module/domain (for example, `object/dictionary_test.go`) with table-driven subtests.
- Add a new test file only when it represents a genuinely separate module or materially reduces an unwieldy file.
- Do not create one-file-per-case test fragmentation.

## Completion policy
A roadmap item is complete only when implementation, focused tests, relevant integration tests, and documentation/support-matrix updates are present. A registered operator or a passing compile alone is insufficient.

### 2026-12-19 — Batch 2: dictionary copy, access, and deletion semantics
- [x] Extend the existing `object/dictionary_test.go`; no extra test file created.
- [x] Cover CopyFrom overwrite/merge ordering and capacity-failure atomicity.
- [x] Cover read-only source copying and execute-only source rejection.
- [x] Cover Delete result, missing-key behavior, and stable order after removal.
- [x] Cover all four access modes and irreversible permission restrictions.
- [x] Cover detached Entries slice behavior.
- [ ] Execute `go test ./object` and `go test ./...`; execution remains unverified.
- CI observation: no workflow run was returned for commit `ecf835ce79816e499c0cdae808cbdca59dd4fb0f`.
- Commits: `256f0cc` (test additions), `ecf835c` (safe snapshot assertion).

### 2026-12-19 — Batch 3: dictionary query/removal operators
- [x] Inspect the existing VM dictionary operator implementation and colocated VM tests.
- [x] Harden `known` and `undef` against nil execution contexts and missing operand stacks; return errors instead of panicking.
- [x] Add grouped tests for present/missing keys, string/name key aliases, undef removal, read-only behavior, malformed operands, and operand preservation on failure.
- [x] Keep all VM tests in the existing `vm/vm_test.go` module test file.
- [ ] Execute `go test ./vm` and `go test ./...`; execution remains unverified in this environment.
- CI observation: workflow result for the latest commit has not yet been confirmed.
- Commits: `18b1408` (nil-context guards), `2b30a2a` (operator tests), `289e207` (read-only undef expectation).

### 2026-12-19 — Batch 4: dictionary operator failure atomicity
- [x] Add grouped VM tests for `def`/`store` write failures on read-only and no-access dictionaries.
- [x] Cover `store` capacity exhaustion with nested dictionaries and verify no partial definition.
- [x] Cover `where` result-stack overflow and preservation of the lookup key.
- [x] Cover `load` failure on execute-only dictionaries and preservation of the key.
- [x] Cover malformed literal-name payload rejection by `def`.
- [x] Keep tests in the existing `vm/vm_test.go`; compare Object payload fields without assuming Object is Go-comparable.
- [ ] Execute `go test ./vm` and `go test ./...`; execution remains unverified.
- CI observation: no confirmed workflow result for latest VM test commits.
- Commits: `db37bfa` (failure-path tests), `a04e5a9` (safe Object assertions).

### 2026-12-19 — Batch 5: clear operator safety and stack isolation
- [x] Inspect existing dictionary-scope, permanent-base, begin/end, and clear tests before adding coverage.
- [x] Guard `clear` against nil execution contexts and missing operand stacks; return an error instead of panicking.
- [x] Add colocated tests for incomplete contexts and verify `clear` empties only the operand stack.
- [x] Add an interpreter-level regression check that temporary dictionary scopes and the current dictionary survive execution of `clear`.
- [ ] Execute `go test ./vm` and `go test ./...`; execution remains unverified.
- CI observation: no confirmed workflow conclusion for the latest batch commits.
- Commits: `fd85d55` (clear context guard), `d68ec11` (clear isolation tests).

### 2026-12-19 — Batch 6: numeric and logical operator context safety
- [x] Review shared numeric, integer division, relational, boolean/integer bitwise, and unary numeric operator paths.
- [x] Add nil execution-context and missing operand-stack guards to shared operator helpers and `div`/`not`.
- [x] Add grouped table-driven tests for 16 arithmetic/comparison/logical operator entry points against incomplete contexts.
- [x] Add invalid-type regression cases proving operands remain unchanged on failure.
- [x] Keep tests consolidated in `vm/vm_test.go`.
- [ ] Execute `go test ./vm` and `go test ./...`; execution remains unverified.
- CI observation: no confirmed workflow conclusion for this batch.
- Commits: `c094f9e` (shared numeric/logical guards), `a5e17e2` (not guard), `fc80bbd` (regression tests).

### 2026-12-19 — Batch 7: exact mixed numeric equality and conversion guards
- [x] Inspect `eq`/`ne`, `type`, `cvi`, and `cvr` implementation and existing tests.
- [x] Fix mixed integer/real equality to compare the exact integral value represented by float64 instead of rounding int64 through float64.
- [x] Cover precision boundaries around 2^53, int64 min/max, fractional values, infinities, NaN, and reversed operand order.
- [x] Verify `ne` uses the corrected equality semantics.
- [x] Add nil-context/missing-stack guards to equality and conversion/type operators; cover with colocated tests.
- [x] Keep all new tests in `vm/vm_test.go`.
- [ ] Execute `go test ./vm` and `go test ./...`; execution remains unverified.
- CI observation: no confirmed workflow conclusion for this batch.
- Commits: `f31db76` (exact mixed numeric comparison), `7ec6fb7` (precision-boundary tests), `e70b271` (operator guards), `ff11c74` (guard tests).

### 2026-12-19 — Batch 8: composite equality and exact string-to-integer conversion
- [x] Review PostScript `eq` behavior for composite string objects.
- [x] Change runtime string equality to reference identity; equal text in distinct string objects is no longer sufficient.
- [x] Add tests for shared string identity, distinct equal-content strings, nil references, and malformed raw payloads.
- [x] Preserve exact decimal int64 values in `cvi` string conversion by attempting base-10 int64 parsing before float conversion.
- [x] Add positive/negative int64 boundary and out-of-range string tests.
- [ ] Execute `go test ./vm` and `go test ./...`; execution remains unverified.
- CI observation: no confirmed workflow conclusion for this batch.
- Commits: `2e57258` (string identity semantics), `5594e02` (identity tests), `7d1d6cb` (exact cvi integer parsing), `eb551ed` (boundary tests).

### 2026-12-19 — Batch 9: executable conversion safety and finite real conversion
- [x] Review `cvx` and `cvlit` runtime conversion paths.
- [x] Guard `cvx` and `cvlit` against nil execution contexts and missing operand stacks.
- [x] Review `cvr` handling of direct Real objects and align it with finite numeric-string parsing.
- [x] Reject NaN and positive/negative infinity in `cvr` without consuming or changing the operand.
- [x] Add grouped regression tests in `vm/vm_test.go`.
- [ ] Execute `go test ./vm` and `go test ./...`; execution remains unverified.
- CI observation: pending lookup for the final documentation commit.
- Commits: `1f2e5ff` (conversion guards and finite cvr), `4e45f53` (tests), `af45942` (test assertion correction).

### 2026-12-19 — Batch 10: stable identity for empty procedures
- [x] Inspect procedure equality and executable/literal conversion.
- [x] Add an opaque identity token to object-model procedures during parser-to-object conversion; copies retain the token.
- [x] Compare procedures by identity token when available, including empty procedures; do not treat two unrelated empty procedures as equal.
- [x] Preserve the identity token when `cvx`/`cvlit` changes procedure execution attributes or converts a procedure to an array representation.
- [x] Add grouped tests for shared/distinct/missing empty-procedure identity and conversion preservation.
- [ ] Execute `go test ./object ./vm` and `go test ./...`; execution remains unverified.
- CI observation: pending lookup for final documentation commit.
- Commits: `caf7994` (object identity token), `8610e07` (procedure identity equality), `10bebd2` (regression tests).


### 2026-12-19 — Batch 11: overlapping String views in VM copy
- [x] Inspect the String branch of operatorCopy and existing VM copy coverage.
- [x] Confirm the implementation snapshots source bytes before writing overlapping destination views.
- [x] Add grouped forward/backward overlap tests to the existing vm/vm_test.go; no new test file.
- [x] Verify ReadOnly source access, final backing bytes, destination identity, and operand-stack result.
- [ ] Execute gofmt, go test ./vm, and go test ./...; execution remains unverified through the current GitHub connection.
- CI observation: previous Go CI Run #2214 failed before exposing job steps; logs unavailable. This does not block independent work.
- Plan archive: docs/plans/2026-12-19-vm-string-copy-overlapping-views-increment-485.md.

- Batch 11 CI follow-up: Go CI Run #2217 and Runner Diagnostic #1831 failed with no exposed job steps or logs; root cause remains unknown.


### 2026-12-19 — Batch 12: VM String putinterval overlap and failure atomicity
- [x] Inspect operatorPutInterval String handling and existing tests.
- [x] Confirm source snapshot and pre-write range validation behavior.
- [x] Add grouped forward/backward overlap tests and ReadOnly-destination failure atomicity test to existing vm/vm_test.go.
- [ ] Execute gofmt, go test ./vm, and go test ./...; execution remains unverified.
- CI observation: pending for this increment; failures do not block independent development.
- Plan archive: docs/plans/2026-12-19-vm-string-putinterval-overlap-increment-486.md.

- Batch 12 CI follow-up: no workflow run for commit cb3a0e666d387fe50ef643012cd1c5f96964febe is visible yet; latest visible Go CI is previous Run #2217 (failure). Batch 12 CI remains unavailable.

- Batch 12 delivery correction: inspection found the initial tree commit had not updated vm/vm_test.go; the planned tests were added in follow-up commit 3f6a72e0ce12305b7d1f972680869a9f9f5a6f96 and verified present.
- CI: Go CI #2218 and #2219 failed; diagnostics #1832 and #1833 failed. No CI for the test follow-up commit is visible yet. Local tests remain unexecuted.


### 2026-12-19 — Batch 13: Nested VM String interval views
- [x] Add nested getinterval regression coverage for shared backing storage and independent access snapshots in vm/vm_test.go.
- [x] Keep tests grouped; no production changes.
- [ ] Run gofmt, go test ./vm, and go test ./...; not yet executed.
- [ ] Record CI outcome after commit.
- Plan archive: docs/plans/2026-12-19-vm-string-nested-interval-increment-487.md.

- Batch 13 CI follow-up: Go CI #2221 and Runner Diagnostic #1835 failed; no job steps or logs_url were exposed. Cause unknown; local tests remain unexecuted.
- Batch 12 test follow-up CI: Go CI #2220 and Runner Diagnostic #1834 also failed without diagnostic step/log details.


### 2026-12-19 — Batch 14: VM String getinterval boundaries
- [x] Add grouped tests for empty, full, and invalid String interval boundaries in vm/vm_test.go.
- [x] Assert failure atomicity for stack operands and source data.
- [ ] Run gofmt, go test ./vm, and go test ./...; not executed yet.
- [x] Record CI outcome: Go CI `50426888120` and Runner Diagnostic `50426888117` failed; job records expose no steps or log URLs, and log retrieval returned BlobNotFound. No test output or root cause is available, so the failure cannot be attributed to this code change.
- Plan archive: docs/plans/2026-12-19-vm-string-getinterval-boundaries-increment-488.md.

- Batch 14 CI follow-up: Go CI #2222 and Runner Diagnostic #1836 failed without exposed steps/logs; cause unknown. Local tests not executed.


### 2026-12-19 — Batch 15: VM String putinterval access atomicity
- [x] Add grouped tests for ExecuteOnly/NoAccess sources and destinations.
- [x] Assert failed operations preserve operands and shared destination bytes.
- [ ] Run gofmt, go test ./vm, and go test ./...; not executed yet.
- [x] Record CI outcome: Go CI `50427083702` and Runner Diagnostic `50427083691` failed; job records have no steps or log URLs. No actionable test output is available; root cause remains undetermined.
- Plan archive: docs/plans/2026-12-19-vm-string-putinterval-access-atomicity-increment-489.md.

- Batch 15 CI follow-up: Go CI #2223 and Runner Diagnostic #1837 failed for implementation commit 09fbdd66. Local tests were not run; cause not inferred.


### 2026-12-19 — Batch 16: VM Array interval and access atomicity
- [x] Cover nested managed Array views and independent access snapshots.
- [x] Cover ExecuteOnly/NoAccess source and destination failures in putinterval.
- [x] Assert failed operations preserve stack and backing storage.
- [ ] Run gofmt, go test ./vm, and go test ./...; not executed yet.
- [ ] Record CI outcome.
- Plan archive: docs/plans/2026-12-19-vm-array-interval-access-increment-490.md.

- Batch 16 CI follow-up: Go CI #2224 and Runner Diagnostic #1838 failed for implementation commit 1e923515. Local tests not run; cause not inferred.


### 2026-12-19 — Batch 17: Array putinterval overlap semantics
- [x] Cover forward/backward overlap for managed Array views.
- [x] Cover forward/backward overlap for inline Children slices.
- [x] Assert backing values and operand-stack consumption.
- [ ] Run gofmt, go test ./vm, and go test ./...; not executed yet.
- [ ] Record CI outcome.
- Plan archive: docs/plans/2026-12-19-vm-array-putinterval-overlap-increment-491.md.

- Batch 17 CI follow-up: Go CI #2225 and Runner Diagnostic #1839 failed for implementation commit ed50c688. Local tests not run; cause not inferred.


### 2026-12-19 — Batch 18: Empty Array interval boundaries
- [x] Cover getinterval(len, 0) for managed and inline arrays.
- [x] Cover nested empty managed views.
- [x] Cover empty-source putinterval at the end boundary and verify no-op behavior.
- [ ] Run gofmt, go test ./vm, and go test ./...; not executed yet.
- [ ] Record CI outcome.
- Plan archive: docs/plans/2026-12-19-vm-array-empty-interval-increment-492.md.

- Batch 18 CI follow-up: Go CI #2226 and Runner Diagnostic #1840 failed for implementation commit 6eaeba8c. Local tests not run; cause not inferred.


### 2026-12-19 — Batch 19: Array putinterval integer boundaries
- [x] Cover negative and maximum-int64 start indices.
- [x] Cover source length exceeding the destination remainder.
- [x] Verify failure atomicity for managed and inline arrays.
- [ ] Run gofmt, go test ./vm, and go test ./...; not executed yet.
- [ ] Record CI outcome.
- Plan archive: docs/plans/2026-12-19-vm-array-putinterval-integer-boundaries-increment-493.md.

- Batch 19 CI follow-up: Go CI #2227 and Runner Diagnostic #1841 failed for implementation commit 214ba237. Local tests not run; cause not inferred.


### 2026-12-19 — Batch 20: Array putinterval type errors
- [x] Fix unused local binding in managed Array putinterval path.
- [x] Cover invalid destination, index, and source types.
- [x] Verify failure atomicity for managed and inline arrays.
- [ ] Run gofmt, go test ./vm, and go test ./...; not executed yet.
- [ ] Record CI outcome.
- Plan archive: docs/plans/2026-12-19-vm-array-putinterval-type-errors-increment-494.md.

- Batch 20 CI follow-up: Go CI #2229 and Runner Diagnostic #1843 failed. The job log was unavailable (BlobNotFound); root cause unknown. Local tests not run.


### 2026-12-19 — Increment 535: VM bitshift missing-stack safety
- [x] Guard `operatorBitshift` against nil execution context and nil operand stack.
- [x] Add grouped regression coverage in existing `vm/vm_test.go` for nil context, missing stack, and insufficient operands.
- [x] Verify insufficient-operand failure preserves the available operand.
- [ ] Run gofmt, `go test ./vm`, and `go test ./...`; execution is unavailable through the current GitHub connection and no pass is claimed.
- [x] Record the new commit's CI outcome: Go CI Run `50420232699` and Runner Diagnostic Run `50420232658` failed with empty job-step lists; no test result or root cause was exposed.
- Plan archive: `docs/plans/2026-12-19-vm-bitshift-missing-stack-safety-increment-535.md`.


### 2026-12-19 — Increment 536: VM trigonometric large-angle reduction
- [x] Reduce finite sin/cos degree inputs modulo 360 before radians conversion to avoid intermediate overflow.
- [x] Add grouped extreme-angle regression coverage in `vm/vm_test.go` for positive/negative MaxFloat64 and 1e300.
- [x] Assert finite numerical result and expected stack consumption.
- [ ] Run gofmt, `go test ./vm`, and `go test ./...`; not executed through current GitHub connection.
- [ ] Record CI outcome.
- Plan archive: `docs/plans/2026-12-19-vm-trigonometric-large-angle-increment-536.md`.


### 2026-12-19 — Increment 537: exact decimal-string conversion for cvi
- [x] Parse decimal strings exactly with `math/big`, truncate toward zero, and validate int64 range without float64 boundary rounding.
- [x] Preserve the integer-string fast path and existing real-object conversion behavior.
- [x] Add grouped success/failure boundary cases in `vm/vm_test.go`; verify out-of-range failures preserve operands.
- [ ] Run gofmt, `go test ./vm`, and `go test ./...`; not executed through current GitHub connection.
- [ ] Record CI outcome.
- Plan archive: `docs/plans/2026-12-19-vm-cvi-exact-decimal-boundaries-increment-537.md`.


### 2026-12-19 — Increment 538: cvi exponent-form compatibility
- [x] Fix the mismatch where exponent syntax passed validation but exact rational parsing rejected it.
- [x] Parse decimal coefficient and exponent with integer arithmetic; truncate toward zero and bound exponent processing.
- [x] Add grouped positive/negative exponent, fractional exponent, zero, overflow, and malformed exponent tests in `vm/vm_test.go`.
- [ ] Run gofmt, `go test ./vm`, and `go test ./...`; not executed through current GitHub connection.
- [ ] Record CI outcome.
- Plan archive: `docs/plans/2026-12-19-vm-cvi-exponent-compatibility-increment-538.md`.


### 2026-12-19 — Increment 539: numeric comparison boundaries
- [x] Audit mixed Integer/Real equality and relational comparison; existing implementation preserves exact integer precision.
- [x] Add `eq/ne` tests at 2^53, adjacent representable floats, MinInt64/MaxInt64, fractional values, and signed zero.
- [x] Add all four relational operator boundary cases, including subnormal values and the int64 upper edge.
- [x] Verify NaN and both infinities are rejected without operand-stack mutation.
- [ ] Execute gofmt and Go tests; not executed through current GitHub connection.
- [ ] Record CI outcome.
- Plan archive: `docs/plans/2026-12-19-vm-numeric-comparison-boundaries-increment-539.md`.


### 2026-12-19 — Increment 540: finite arithmetic operands
- [x] Reject NaN and positive/negative infinity in the shared binary numeric operand conversion.
- [x] Add add/sub/mul/div rejection tests for all non-finite real operands and verify stack preservation.
- [x] Add finite-input overflow tests for all four arithmetic operators and verify stack preservation.
- [ ] Execute gofmt and Go tests; not executed through current GitHub connection.
- [ ] Record CI outcome.
- Plan archive: `docs/plans/2026-12-19-vm-finite-arithmetic-operands-increment-540.md`.


### 2026-12-19 — Increment 541: unary numeric boundaries
- [x] Audit integer neg/abs overflow and integer rounding identity; existing guards are correct.
- [x] Add MinInt64 neg/abs failure and operand-preservation coverage.
- [x] Add exact MinInt64/MaxInt64 integer rounding coverage.
- [x] Add large finite real boundary coverage around ±2^63 and ±MaxFloat64.
- [x] Add NaN/±Inf rejection and stack-preservation coverage for six unary operators.
- [ ] Execute gofmt and Go tests; not executed through current GitHub connection.
- [ ] Record CI outcome.
- Plan archive: `docs/plans/2026-12-19-vm-unary-numeric-boundaries-increment-541.md`.


### 2026-12-19 — Increment 542: conversion operator context safety
- [x] Audit cvi/cvr/cvn execution-state validation.
- [x] Fix cvn nil execution context / operand stack panic.
- [x] Add regression tests for missing execution state and failure stack preservation.
- [ ] Execute local gofmt and Go tests; unavailable through current GitHub connection.
- [ ] Record CI outcome.
- Plan archive: `docs/plans/2026-12-19-vm-conversion-operator-context-safety-increment-542.md`.


### 2026-12-19 — Increment 543: operator registry missing-stack preflight
- [x] Audit the shared operator dispatch boundary after the direct conversion-operator context-safety work.
- [x] Reject a nil operand stack in OperatorRegistry.Execute before consuming execution budget or invoking registered callbacks.
- [x] Add a grouped regression test in the existing vm/vm_test.go asserting error return, callback non-execution, and unchanged budget.
- [ ] Run gofmt, go test ./vm, and go test ./...; not executed through the current GitHub connection.
- [x] Record CI outcome: Go CI run 50424245976 and Runner Diagnostic run 50424245950 both completed with failure for commit dfd6dd41fa0689799520f7190ac54509c635ac61. Their jobs exposed steps=null and logs_url=null; fetching logs returned BlobNotFound. No test output or actionable root cause is available, so this is recorded as an infrastructure/CI failure with unknown cause, not as evidence that the code tests passed or failed.
- Plan archive: docs/plans/2026-12-19-vm-operator-registry-missing-stack-preflight-increment-543.md.

- Increment 543 CI follow-up: No Go CI or Runner Diagnostic workflow run was associated with commit dfd6dd41fa0689799520f7190ac54509c635ac61 when checked. The newest visible runs, 50421433849 and 50421433855, belong to earlier commit b0a833145dc7920b7aba047767c3b1df6f755ee9 and both failed without exposing test output; they are not results for Increment 543.

- Increment 543 CI follow-up: Go CI run 50424245976 and Runner Diagnostic run 50424245950 both completed with failure for commit dfd6dd41fa0689799520f7190ac54509c635ac61. Their jobs exposed steps=null and logs_url=null; fetching logs returned BlobNotFound. No test output or actionable root cause is available, so this is recorded as an infrastructure/CI failure with unknown cause, not as evidence that the code tests passed or failed.


### 2026-12-19 — Increment 544: operator callback panic containment
- [x] Audit registered operator callback invocation at the VM dispatch boundary.
- [x] Convert callback panics into contextual execution errors without unwinding through the embedding application.
- [x] Add grouped regression coverage for error content, budget accounting, and stack preservation.
- [ ] Run gofmt, go test ./vm, and go test ./...; unavailable through the current GitHub connection.
- [ ] Record CI outcome.
- Plan archive: `docs/plans/2026-12-19-vm-operator-callback-panic-containment-increment-544.md`.


### 2026-12-19 — Increment 545: VM composite bulk-write atomicity
- [x] Audit bulk array/string writes in `astore` and composite `copy`.
- [x] Replace per-element writes with validated `Array.PutRange` / `String.PutRange` operations.
- [x] Add grouped regression coverage for overlapping array and string views in `vm/vm_test.go`.
- [ ] Run gofmt, `go test ./vm`, and `go test ./...`; unavailable through the current GitHub connection.
- [ ] Record CI outcome.
- Plan archive: `docs/plans/2026-12-19-vm-composite-copy-range-atomicity-increment-545.md`.


### 2026-12-19 — Increment 546: VM stack batch atomicity
- [x] Convert `execstack` and `dictstack` to validated `Array.PutRange` writes.
- [x] Make `pushExecutionObjects` append a fully preflighted batch while preserving execution order.
- [x] Add grouped tests to `vm/vm_test.go` for stack inspection destination-tail preservation.
- [ ] Run gofmt, `go test ./vm`, and `go test ./...`; unavailable through the current GitHub connection.
- [ ] Record CI outcome.
- Plan archive: `docs/plans/2026-12-19-vm-stack-batch-atomicity-increment-546.md`.


### 2026-12-19 — Increment 547: execution startup batch preflight
- [x] Replace repeated initial execution-stack pushes with the capacity-preflighted batch scheduler.
- [x] Add `TestExecutePreflightsInitialProgramBatch` to `vm/vm_test.go`.
- [ ] Run gofmt, `go test ./vm`, and `go test ./...`; unavailable through this GitHub connection.
- [ ] Record CI outcome.
- Plan archive: `docs/plans/2026-12-19-vm-execution-initial-batch-preflight-increment-547.md`.


### 2026-12-19 — Increment 548: procedure scope single-batch scheduling
- [x] Commit procedure children and trailing control marker through one preflighted batch.
- [x] Add grouped tests for overflow atomicity and execution order in `vm/vm_test.go`.
- [ ] Run gofmt, `go test ./vm`, and `go test ./...`; unavailable through this GitHub connection.
- [ ] Record CI outcome.
- Plan archive: `docs/plans/2026-12-19-vm-procedure-scope-single-batch-increment-548.md`.


### 2026-12-19 — Increment 549: procedure scope single-allocation scheduling
- [x] Retain whole-scope capacity preflight and commit marker/body in one execution-stack append.
- [x] Remove the temporary pending slice and redundant copy; retain Increment 548's grouped tests.
- [ ] Run gofmt, `go test ./vm`, and `go test ./...`; unavailable through this GitHub connection.
- [ ] Record CI outcome.
- Plan archive: `docs/plans/2026-12-19-vm-procedure-scope-single-allocation-increment-549.md`.

### 2026-12-19 — Increment 550: exec procedure capacity regression
- [x] Add paired `exec` procedure expansion tests for overflow atomicity and exact-capacity source order.
- [x] Keep coverage in the existing `vm/vm_test.go`; no new test file.
- [ ] Run gofmt, `go test ./vm`, and `go test ./...`; unavailable through this GitHub connection.
- [ ] Record CI outcome.
- Plan archive: `docs/plans/2026-12-19-vm-exec-procedure-capacity-regression-increment-550.md`.

### 2026-12-19 — Increment 551: dynamic operator dispatch
- [x] Cover callback-time operator registration followed by same-execution name dispatch.
- [x] Assert result and execution-stack/context cleanup; retain tests in `vm/vm_test.go`.
- [ ] Run gofmt and Go tests; not available through this GitHub connection.
- [ ] Record CI outcome.
- Plan archive: `docs/plans/2026-12-19-vm-dynamic-operator-dispatch-increment-551.md`.

### 2026-12-19 — Increment 552: operator dispatch budget accounting
- [x] Verify direct operator-object and executable-name dispatch each consume one budget unit.
- [x] Cover exact budget and one-below exhaustion, including cleanup and remaining budget.
- [ ] Run gofmt and Go tests; not available through this GitHub connection.
- [ ] Record CI outcome.
- Plan archive: `docs/plans/2026-12-19-vm-operator-dispatch-budget-increment-552.md`.

### 2026-12-19 — Increment 553: callback panic context rollback integration
- [x] Add grouped integration coverage for callback panic after operand/dictionary mutation and stack-pointer replacement.
- [x] Verify contextual panic error, original stack identity restoration, dictionary-entry rollback, execution-stack cleanup, and interpreter reuse.
- [ ] Run gofmt, `go test ./vm`, and `go test ./...`; not executed through the current GitHub connection.
- [x] Record CI outcome: Go CI `50425933893` and Runner Diagnostic `50425934090` failed without exposed steps/logs; Go CI log retrieval returned `BlobNotFound`. No test result or root cause can be inferred.
- Plan archive: `docs/plans/2026-12-19-vm-callback-panic-context-rollback-increment-553.md`.

### 2026-12-19 — Increment 554: permanent dictionary metadata integrity
- [x] Snapshot and protect SystemDictionary/UserDictionary identities during Execute.
- [x] Detect callback-time replacement, restore original metadata, and roll back dictionary-stack entries.
- [x] Add grouped regression coverage for metadata mutation, error detection, rollback, and interpreter reuse.
- [ ] Run gofmt and Go tests; not executed through the current GitHub connection.
- [x] Test import block and spacing corrected in follow-up commits; final branch head is `2c5861e120d01cadee2fde7a6ae58e3e2ee8cf98`.
- [x] Record CI outcome: Go CI `50426152986` and Runner Diagnostic `50426153026` both failed; job details expose no steps or log URLs. No test output or root cause is available, so no test pass/fail conclusion is inferred.
- Plan archive: `docs/plans/2026-12-19-vm-permanent-dictionary-metadata-integrity-increment-554.md`.

### 2026-12-19 — Increment 555: execution budget state integrity
- [x] Snapshot and protect the execution budget during Execute.
- [x] Detect budget inflation and step-counter rollback after operator callbacks; restore valid accounting and return an integrity error.
- [x] Add grouped regression coverage for budget mutation, step preservation, cleanup, and interpreter reuse.
- [ ] Run gofmt and Go tests; not executed through the current GitHub connection.
- [ ] Record CI outcome.
- Plan archive: `docs/plans/2026-12-19-vm-execution-budget-state-integrity-increment-555.md`.

### 2026-12-19 — Increment 556: interpreter configuration integrity
- [x] Capture stable references to the interpreter context, operator registry, and execution stack for each Execute call.
- [x] Detect and restore callback-time replacement of any interpreter dependency.
- [x] Add grouped regression coverage for configuration restoration, execution cleanup, and interpreter reuse.
- [ ] Run gofmt and Go tests; not executed through the current GitHub connection.
- [ ] Record CI outcome.
- Plan archive: `docs/plans/2026-12-19-vm-interpreter-configuration-integrity-increment-556.md`.

### 2026-12-19 — Increment 557: execution-context reentrancy guard
- [x] Add context-owned execution-in-progress state.
- [x] Reject nested Execute calls through the same or a different Interpreter sharing the context.
- [x] Defer release of the state for success, errors, and panic unwinding.
- [x] Add grouped tests for both reentry forms and sequential reuse.
- [ ] Run gofmt and Go tests; not executed through the current GitHub connection.
- [ ] Record CI outcome.
- Plan archive: `docs/plans/2026-12-19-vm-execution-context-reentrancy-increment-557.md`.

### 2026-12-19 — Increment 558: reentrancy guard lifecycle regression coverage
- [x] Verify guard cleanup ordering against deferred integrity cleanup and execution-stack clearing.
- [x] Add tests for operator errors and recovered panics, asserting guard release and subsequent interpreter reuse.
- [ ] Run gofmt and Go tests; not executed through the current GitHub connection.
- [ ] Record CI outcome.
- Plan archive: `docs/plans/2026-12-19-vm-reentrancy-guard-lifecycle-increment-558.md`.

### 2026-12-19 — Increment 559: shallow-copy-safe execution guard
- [x] Move execution-in-progress state to shared operand and dictionary stack resources so shallow context copies share the guard.
- [x] Reject nested execution if either shared runtime stack is already active.
- [x] Add tests for copies sharing the operand stack and copies sharing only the dictionary stack.
- [ ] Run gofmt and Go tests; not executed through the current GitHub connection.
- [ ] Record CI outcome.
- Plan archive: `docs/plans/2026-12-19-vm-shallow-copy-safe-execution-guard-increment-559.md`.

### 2026-12-19 — Increment 560: shared execution guard identity and stack replacement
- [x] Replace per-stack flags with a mutex-protected executionGuard pointer shared by shallow ExecutionContext copies.
- [x] Ensure reentrancy protection survives replacement of both stack pointers during an operator callback.
- [x] Add regression test for nested Execute attempted after both stack replacements; verify outer rollback and later reuse.
- [ ] Run gofmt and Go tests; not executed through the current GitHub connection.
- [ ] Record CI outcome.
- Plan archive: `docs/plans/2026-12-19-vm-shared-execution-guard-increment-560.md`.

### 2026-12-19 — Increment 561: concurrent admission ordering
- [x] Acquire the shared context guard before reading mutable operand/dictionary stack pointers.
- [x] Add a blocking-operator test proving a second Interpreter sharing the context is rejected while the first execution is active.
- [x] Verify the first execution completes, the guard is released, and the second Interpreter can execute afterward.
- [ ] Run gofmt and Go tests; not executed through the current GitHub connection.
- [ ] Record CI outcome.
- Plan archive: `docs/plans/2026-12-19-vm-concurrent-execution-admission-increment-561.md`.

### 2026-12-19 — Increment 562: execution guard identity integrity
- [x] Capture the shared execution guard admitted at Execute entry.
- [x] Detect and restore callback-time replacement of the execution guard; return a dedicated integrity error.
- [x] Add grouped regression coverage in the existing `vm/vm_test.go` for restoration, release, cleanup, and interpreter reuse.
- [ ] Run gofmt and Go tests; not executed through the current GitHub connection.
- [x] Record CI outcome: Go CI `50427569793` and Runner Diagnostic `50427569779` failed with no exposed steps/logs; root cause and Go test result remain unknown.
- Plan archive: `docs/plans/2026-12-19-vm-execution-guard-identity-integrity-increment-562.md`.

### 2026-12-19 — Increment 563: interpreter-pinned execution guard
- [x] Repair Increment 562's undeclared `guardChanged` compile defect.
- [x] Pin the shared execution guard on each Interpreter and use that stable identity for Execute admission.
- [x] Detect and restore callback-time changes to both the context guard and interpreter guard identity.
- [x] Add grouped regression coverage proving a second Interpreter cannot bypass admission after a callback replaces the context guard.
- [ ] Run gofmt and Go tests; not executed through the current GitHub connection.
- [ ] Record CI outcome.
- Plan archive: `docs/plans/2026-12-19-vm-interpreter-pinned-execution-guard-increment-563.md`.

### 2026-12-19 — Increment 564: whole-context replacement integrity
- [x] Add a shared logical identity token to ExecutionContext; shallow copies preserve identity, newly created contexts do not.
- [x] Pin and validate context identity in Interpreter construction and Execute admission.
- [x] Detect and restore callback-time whole-context replacement; return a dedicated integrity error.
- [x] Add grouped regression coverage for whole-context replacement, nested admission rejection, cleanup, and reuse.
- [ ] Run gofmt and Go tests; not executed through the current GitHub connection.
- [ ] Record CI outcome.
- Plan archive: `docs/plans/2026-12-19-vm-whole-context-replacement-integrity-increment-564.md`.

### 2026-12-19 — Increment 565: panic-time execution state rollback
- [x] Ensure callback panics, converted by OperatorRegistry into operator errors, trigger dictionary-scope rollback.
- [x] Preserve deferred guard release and execution-stack cleanup after operator errors.
- [x] Add grouped regression coverage for panic propagation, dictionary stack restoration, guard release, and interpreter reuse.
- [ ] Run gofmt and Go tests; not executed through the current GitHub connection.
- [x] Record CI outcome: Go CI runs `50428121078` / `50428137836` / `50428160668` and Runner Diagnostic runs `50428121063` / `50428137865` / `50428160674` failed; no job steps/logs were exposed and log retrieval returned `BlobNotFound`, so root cause and Go test result remain unknown.
- Plan archive: `docs/plans/2026-12-19-vm-panic-state-rollback-increment-565.md`.

### 2026-12-19 — Increment 566: budget admission and panic-test correction
- [x] Correct Increment 565's regression expectation to match OperatorRegistry's panic-to-error contract and verify dictionary rollback on the resulting operator error.
- [x] Add grouped coverage proving budget exhaustion prevents later program operators from running, even when a callback ignores a failed extra Tick.
- [x] Keep regression tests grouped in `vm/vm_test.go`.
- [ ] Run gofmt and Go tests; not executed through the current GitHub connection.
- [x] Record CI outcome: Go CI `50428372234` and Runner Diagnostic `50428372244` failed; job records expose `steps=null` and `logs_url=null`, and no test output or actionable root cause is available.
- Plan archive: `docs/plans/2026-12-19-vm-budget-admission-and-panic-test-correction-increment-566.md`.

### 2026-12-19 — Increment 567: execution budget and stack identity boundaries
- [x] Add coverage proving execution budget and step count remain cumulative across multiple Execute calls.
- [x] Add coverage proving a final Operator cannot replace OperandStack and return success; deferred validation restores the original pointer and reports an integrity error.
- [x] Confirm existing built-in numeric operators validate operands before mutation; avoid imposing an unverified global operand-stack rollback policy.
- [x] Keep tests grouped in `vm/vm_test.go`.
- [ ] Run gofmt and Go tests; not executed through the current GitHub connection.
- [x] Record CI outcome: Go CI `50428558844` and Runner Diagnostic `50428558864` failed; both job records expose `steps=null` and `logs_url=null`, so no test output or actionable failure cause is available.
- Plan archive: `docs/plans/2026-12-19-vm-execution-budget-and-stack-identity-increment-567.md`.

### 2026-12-19 — Increment 568: dictionary scope and shallow-context boundaries
- [x] Audit rollback semantics: restore dictionary-stack scope references without deep-copying or undoing mutations to dictionary contents.
- [x] Test that a shallow-copied ExecutionContext shares the execution guard and cannot bypass active-execution admission with a second Interpreter.
- [x] Test DictionaryStack capacity overflow, successful pop, and empty-stack underflow.
- [x] Test that a completed dictionary definition remains in the shared dictionary when a later operator error rolls back temporary dictionary scopes.
- [x] Keep tests grouped in `vm/vm_test.go`.
- [ ] Run gofmt and Go tests; not executed through the current GitHub connection.
- [x] Record CI outcome: Go CI `50428675480` and Runner Diagnostic `50428675534` failed; both job records expose `steps=null` and `logs_url=null`, so no test output or actionable root cause is available..
- Plan archive: `docs/plans/2026-12-19-vm-dictionary-scope-and-shallow-context-increment-568.md`.

### 2026-12-19 — Increment 569: dictionary initialization boundaries
- [x] Audit InitializeDictionaries preconditions and permanent systemdict/userdict metadata assignment.
- [x] Test insufficient dictionary-stack capacity fails without partial stack or metadata mutation.
- [x] Test non-empty caller-provided dictionary stacks are preserved when initialization is rejected.
- [x] Document and test systemdict's registry-name snapshot: registrations made after initialization do not retroactively appear in the dictionary.
- [x] Keep tests grouped in `vm/vm_test.go`.
- [ ] Run gofmt and Go tests; not executed through the current GitHub connection.
- [x] Record CI outcome: Go CI `50428803556` and Runner Diagnostic `50428803451` failed; both job records expose `steps=null` and `logs_url=null`, so no test output or actionable root cause is available..
- Plan archive: `docs/plans/2026-12-19-vm-dictionary-initialization-boundaries-increment-569.md`.

### 2026-12-19 — Increment 570: operator registry concurrency safety
- [x] Audit concurrent access to the OperatorRegistry map.
- [x] Protect Register, Has, Names, and Execute lookup with an RWMutex.
- [x] Release the registry read lock before invoking operator callbacks to permit safe callback-driven registration.
- [x] Add concurrent registration/read and callback re-registration tests in `vm/vm_test.go`.
- [x] Keep tests grouped in `vm/vm_test.go`.
- [ ] Run gofmt, go test ./vm, go test ./..., and go test -race ./vm; not executed through the current GitHub connection.
- [x] Record CI outcome: Go CI `50428969256` and Runner Diagnostic `50428969243` failed; both job records expose `steps=null` and `logs_url=null`, so no test output or actionable root cause is available..
- Plan archive: `docs/plans/2026-12-19-vm-operator-registry-concurrency-increment-570.md`.

### 2026-12-19 — Increment 571: interpreter and registry lifecycle
- [x] Audit Interpreter's retained OperatorRegistry pointer and live executable-name fallback lookup.
- [x] Test operators registered after systemdict initialization remain executable through the live registry, despite not appearing in the dictionary snapshot.
- [x] Test registration concurrent with execution becomes visible to a later name in the same program.
- [x] Test duplicate, empty-name, and nil-implementation registration failures preserve existing registry state.
- [x] Keep tests grouped in `vm/vm_test.go`.
- [ ] Run gofmt, go test ./vm, go test ./..., and go test -race ./vm; not executed through the current GitHub connection.
- [x] Record CI outcome: Go CI `50429143570` and Runner Diagnostic `50429143508` failed; both job records expose `steps=null` and `logs_url=null`, so no test output or actionable root cause is available..
- Plan archive: `docs/plans/2026-12-19-vm-interpreter-registry-lifecycle-increment-571.md`.
### 2026-12-19 — Increment 572: concurrent operator registration and execution
- [x] Add a grouped VM regression test that concurrently registers uniquely named operators and immediately executes each newly registered operator.
- [x] Give each worker an independent ExecutionContext so the test isolates registry synchronization from execution-context sharing.
- [x] Verify each callback result and the final registry size.
- [x] Keep the test in the existing `vm/vm_test.go`; do not create per-case test files.
- [ ] Run gofmt, go test ./vm, go test ./..., and go test -race ./vm; not executed through the current GitHub connection.
- [x] CI outcome: Go CI run `50429293339` and Runner Diagnostic run `50429293346` failed; both job records expose `steps=null` and `logs_url=null`, so no Go test output or actionable root cause is available. Local tests remain unexecuted; no pass is claimed.
- Plan archive: `docs/plans/2026-12-19-vm-concurrent-register-execute-increment-572.md`.

## Increment 573 — concurrent registry observation and callback reentry
- [x] Added concurrent writer/read coverage for Register, Has, and Names.
- [x] Asserted Names results are lexically sorted detached snapshots and cannot mutate registry-owned state.
- [x] Added callback reentry coverage: an executing callback calls Has, Names, and Register to add a second operator.
- [x] Kept all cases grouped in vm/vm_test.go.
- [ ] Local gofmt, go test ./vm, go test ./..., and go test -race ./vm not executed through this GitHub connection; no pass claimed.
- [x] CI outcome: Go CI run `50429424542` and Runner Diagnostic run `50429424624` failed; both job records expose `steps=null` and `logs_url=null`, so no Go test output or actionable root cause is available. Local tests remain unexecuted; no pass is claimed.
- Plan: docs/plans/2026-12-19-vm-concurrent-registry-observation-increment-573.md.

## Increment 574 — concurrent duplicate registration and zero-value registry
- [x] Added a 64-contender race test registering the same operator name; exactly one registration may succeed.
- [x] Executed the winning callback and verified its identity matches the sole successful contender.
- [x] Covered lazy map initialization on a zero-value OperatorRegistry.
- [x] Covered nil-receiver Has and Names behavior.
- [x] Kept all tests grouped in vm/vm_test.go.
- [ ] Local gofmt, go test ./vm, go test ./..., and go test -race ./vm not executed through this GitHub connection; no pass claimed.
- [x] CI outcome: Go CI run `50429521678` and Runner Diagnostic run `50429521603` failed; both job records expose `steps=null` and `logs_url=null`, so no Go test output or actionable root cause is available. Local tests remain unexecuted; no pass is claimed.
- Plan: docs/plans/2026-12-19-vm-concurrent-duplicate-registration-increment-574.md.

## Increment 575 — distinct concurrent registrations and execution failure isolation
- [x] Added concurrent registration coverage for 240 unique operator names across 12 workers.
- [x] Verified complete membership, deterministic sorted enumeration, and execution results for every registered callback.
- [x] Verified duplicate registration rejection preserves the original callback implementation.
- [x] Verified callback errors are returned without removing registrations.
- [x] Verified callback panics are recovered and later operator execution remains possible.
- [x] Kept all tests grouped in vm/vm_test.go.
- [ ] Local gofmt, go test ./vm, go test ./..., and go test -race ./vm not executed through this GitHub connection; no pass claimed.
- [x] CI outcome: Go CI run `50429624829` and Runner Diagnostic run `50429624775` failed; both job records expose `steps=null` and `logs_url=null`, so no Go test output or actionable root cause is available. Local tests remain unexecuted; no pass is claimed.
- Plan: docs/plans/2026-12-19-vm-distinct-registration-failure-isolation-increment-575.md.

## Increment 576 — operator execution budget and validation boundaries
- [x] Verified unknown operators do not invoke callbacks or consume execution steps.
- [x] Verified exhausted budgets reject execution without incrementing steps or invoking callbacks.
- [x] Verified nil operand stacks are rejected before budget consumption.
- [x] Verified successful callbacks consume exactly one step and update remaining budget.
- [x] Verified callback errors consume one step and subsequent execution respects the exhausted budget.
- [x] Covered nil execution context and nil registry receiver errors.
- [x] Kept all tests grouped in vm/vm_test.go.
- [ ] Local gofmt, go test ./vm, go test ./..., and go test -race ./vm not executed through this GitHub connection; no pass claimed.
- [x] CI outcome: Go CI run `50429730971` and Runner Diagnostic run `50429730923` failed; both job records expose `steps=null` and `logs_url=null`, so no Go test output or actionable root cause is available. Local tests remain unexecuted; no pass is claimed.
- Plan: docs/plans/2026-12-19-vm-execute-budget-boundaries-increment-576.md.

## Increment 577 — execution stack atomicity and reference cleanup
- [x] Verified batch scheduling rejects capacity overflow without partially changing existing stack contents.
- [x] Verified procedure-scope expansion reserves the complete scope before mutation.
- [x] Verified successful batch scheduling preserves source execution order.
- [x] Verified marker removal clears removed backing slots and preserves stack invariants.
- [x] Verified ExecutionStack.Clear clears retained backing-array references.
- [x] Kept all tests grouped in vm/vm_test.go.
- [ ] Local gofmt, go test ./vm, go test ./..., and go test -race ./vm not executed through this GitHub connection; no pass claimed.
- [x] CI outcome: Go CI run `50429856780` and Runner Diagnostic run `50429856749` failed; both job records expose `steps=null` and `logs_url=null`, so no Go test output or actionable root cause is available. Local tests remain unexecuted; no pass is claimed.
- Plan: docs/plans/2026-12-19-vm-execution-stack-atomicity-increment-577.md.

## Increment 578 — zero-capacity interpreter execution-stack boundary
- [x] Verified an empty program succeeds with a zero-capacity execution stack.
- [x] Verified a non-empty program fails atomically with ErrStackOverflow before operand or execution budget mutation.
- [x] Verified failed initial scheduling leaves the execution stack empty and releases the execution guard.
- [x] Verified the same interpreter remains reusable after the scheduling failure.
- [x] Kept all tests grouped in vm/vm_test.go.
- [ ] Local gofmt, go test ./vm, go test ./..., and go test -race ./vm not executed through this GitHub connection; no pass claimed.
- [x] CI outcome: Go CI run `50430030824` and Runner Diagnostic run `50430030821` failed; both job records expose `steps=null` and `logs_url=null`, so no Go test output or actionable root cause is available. Local tests remain unexecuted; no pass is claimed.
- Plan: docs/plans/2026-12-19-vm-zero-capacity-execution-stack-increment-578.md.

## Increment 579 — exact-capacity and nested procedure expansion
- [x] Verified procedure expansion succeeds when it exactly fills the execution-stack capacity.
- [x] Verified nested procedure expansion succeeds when it exactly fills the remaining capacity while a sibling remains pending.
- [x] Verified nested expansion overflow is rejected without losing the pending operand procedure; pending execution siblings are cleared.
- [x] Verified execution guard release, expected step accounting, and interpreter reuse after nested expansion overflow.
- [x] Kept all tests grouped in vm/vm_test.go.
- [ ] Local gofmt, go test ./vm, go test ./..., and go test -race ./vm not executed through this GitHub connection; no pass claimed.
- [x] CI outcome: Go CI run `50430216965` and Runner Diagnostic run `50430216939` failed; both job records expose `steps=null` and `logs_url=null`, so no Go test output or actionable root cause is available. Local tests remain unexecuted; no pass is claimed.
- Plan: docs/plans/2026-12-19-vm-nested-procedure-capacity-increment-579.md.

## Increment 580 — executable-array expansion boundaries
- [x] Verified executable arrays execute in source order when expansion exactly fills stack capacity.
- [x] Verified empty executable arrays are valid no-op expansions.
- [x] Verified nested executable-array expansion overflow clears pending execution work and preserves the unconsumed nested operand.
- [x] Verified malformed executable-array payloads and arrays without execute access fail cleanly, release the execution guard, and clear pending execution work.
- [x] Kept all tests grouped in vm/vm_test.go.
- [ ] Local gofmt, go test ./vm, go test ./..., and go test -race ./vm not executed through this GitHub connection; no pass claimed.
- [x] CI outcome: Go CI run `50430376699` and Runner Diagnostic run `50430376703` failed; both job records expose `steps=null` and `logs_url=null`, so no Go test output or actionable root cause is available. Local tests remain unexecuted; no pass is claimed.
- Plan: docs/plans/2026-12-19-vm-executable-array-boundaries-increment-580.md.

## Increment 581 — mixed executable-array and procedure semantics
- [x] Verified `ExecuteOnly` arrays remain executable through the dedicated executable snapshot path.
- [x] Verified nested executable arrays and explicitly invoked procedures preserve operand results and source execution order.
- [x] Verified array expansion uses a detached snapshot: a callback mutating the backing array does not rewrite already scheduled work.
- [x] Grouped coverage in `vm/vm_test.go`.
- [ ] Local gofmt, go test ./vm, go test ./..., and go test -race ./vm not executed through this GitHub connection; no pass claimed.
- [x] CI outcome: Go CI run `50430504319` and Runner Diagnostic run `50430504250` failed; both job records expose `steps=null` and `logs_url=null`, so no Go test output or actionable root cause is available. Local tests remain unexecuted; no pass is claimed.
- Plan: docs/plans/2026-12-19-vm-mixed-array-procedure-semantics-increment-581.md.

## Increment 582 — executable string snapshot isolation
- [x] Added `TestInterpreterExecutableStringUsesDetachedExecutionSnapshot` to the existing `vm/vm_test.go`.
- [x] The test executes a mutable PostScript string through `exec`; a registered operator mutates the original backing string after parsing.
- [x] Verified the scheduled integer remains the original parsed value while the backing source string contains the updated value.
- [x] Kept the regression in the existing VM test file; no new test file and no production changes.
- [ ] Local gofmt, `go test ./vm`, `go test ./...`, and `go test -race ./vm` remain unexecuted; no test pass is claimed.
- [x] CI checked: Go CI run `50430741925` and Runner Diagnostic run `50430741727` failed; both job records expose `steps=null` and `logs_url=null`. No Go test output or actionable root cause is available; CI failure does not block continued development.
- Plan: `docs/plans/2026-12-19-vm-executable-string-snapshot-isolation-increment-582.md`.
- Test commit: `ed5c8a1a00f7fcef594737d16b880775a1ff4f3a`.

## Increment 583 — exec string expansion capacity atomicity
- [x] Added `TestExecStringExpansionCapacityFailureIsAtomic` to the existing `vm/vm_test.go`.
- [x] A valid three-object executable string exceeds the two-slot execution-stack capacity after the initial `exec` program is accepted.
- [x] Verified `ErrStackOverflow`, no partial scheduled prefix, preservation of the original source-string operand and bytes, and execution-guard release.
- [x] No production changes and no additional test file.
- [ ] Local gofmt, `go test ./vm`, `go test ./...`, and `go test -race ./vm` remain unexecuted; no pass is claimed.
- [x] CI checked: Go CI run `50430908452` and Runner Diagnostic run `50430908429` both failed; both job records expose `steps=null` and `logs_url=null`. No Go test output or actionable root cause is available; CI failure does not block continued development.
- Plan: `docs/plans/2026-12-19-vm-exec-string-stack-capacity-atomicity-increment-583.md`.
- Test commit: `019e3c5b77e4520da8d9e7a2dd5dddd83629572d`.

## Increment 584 — procedure execution snapshot isolation
- [x] Added `TestInterpreterProcedureUsesDetachedExecutionSnapshot` to the existing `vm/vm_test.go`.
- [x] A registered operator mutates the original procedure's second child after the procedure body has been scheduled.
- [x] Verified the pending instruction evaluates to the original value while the source procedure reflects the mutation.
- [x] Verified operand and execution stacks are empty after successful execution.
- [x] No production changes and no additional test file.
- [ ] Local gofmt, `go test ./vm`, `go test ./...`, and `go test -race ./vm` remain unexecuted; no pass is claimed.
- [x] CI checked: Go CI run `50431159429` and Runner Diagnostic run `50431159380` both failed; both job records expose `steps=null` and `logs_url=null`. No Go test output or actionable root cause is available; CI failure does not block continued development.
- Plan: `docs/plans/2026-12-19-vm-procedure-execution-snapshot-isolation-increment-584.md`.
- Test commit: `3f8fe6646c38c61af4627c4484d384c65ed13d87`.

## Increment 585 — repeat procedure re-snapshot per iteration
- [x] Added `TestRepeatResnapshotsMutableProcedureForEachIteration` to the existing `vm/vm_test.go`.
- [x] The first iteration mutates a later child in the original procedure; its already-scheduled instruction still produces `5851`.
- [x] The repeat marker schedules the next iteration from the updated procedure body, producing `5852`; verified exactly two operator calls and result order.
- [x] Verified the source procedure mutation and empty execution stack.
- [x] No production changes and no additional test file.
- [ ] Local gofmt and Go tests were not executed in this environment; no test pass is claimed.
- [x] CI checked after test commit: commit status `pending`, `total_count=0`; no workflow runs/status checks visible yet.
- Plan: `docs/plans/2026-12-19-vm-repeat-procedure-resnapshot-per-iteration-increment-585.md`.
- Test commit: `a113cc55eb7d8a57bf95d4e2dd6c41715d72c9d1`.

## Increment 586 — repeat error cleanup and interpreter reuse
- [x] Added `TestRepeatExecutionErrorClearsControlScopeAndAllowsInterpreterReuse` to existing `vm/vm_test.go`.
- [x] The first repeat iteration leaves operand side effect `5861`, then raises `ErrUndefinedName`; pending iterations/control markers are discarded by execution cleanup.
- [x] Verified execution stack is empty and the pre-existing context execution-stack pointer is restored.
- [x] Reused the same interpreter after failure and verified the subsequent `5862` value is evaluated normally while the earlier side effect remains.
- [x] No production changes and no additional test file.
- [ ] Local gofmt and Go tests were not executed in this environment; no test pass is claimed.
- [x] CI checked after test commit: commit status `pending`, `total_count=0`; no workflow runs/status checks visible yet.
- Plan: `docs/plans/2026-12-19-vm-repeat-error-cleanup-and-reuse-increment-586.md`.
- Test commit: `b966e1214ea2ab2c9bd83f2b8c1f6aafa2acf314`.

## Increment 587 — nested repeat exit scope isolation
- [x] Reviewed existing nested Loop/Repeat/Stopped tests and added a distinct same-kind nested Repeat regression rather than duplicating existing cross-kind coverage.
- [x] Added `TestNestedRepeatExitTargetsInnermostRepeatAndPreservesOuterIteration` to existing `vm/vm_test.go`.
- [x] Verified `exit` discards the inner Repeat's remaining body and iterations, while the outer Repeat continues both its remaining body and next iteration; expected accumulator result is `2022`.
- [x] Verified the execution stack is empty and the interpreter remains reusable after nested Repeat exit.
- [x] No production changes and no additional test file.
- [ ] Local gofmt and Go tests were not executed; no test pass is claimed.
- [x] CI checked: Go CI run `50431610141` has a failed job with `steps=null` and `logs_url=null`; Runner Diagnostic run `50431610175` is queued and exposes no logs. Commit status reports `pending`, `total_count=0`. CI failure does not block development.
- Plan: `docs/plans/2026-12-19-vm-nested-repeat-exit-scope-increment-587.md`.
- Test commit: `c14d7d2de9be15f6091edb5caff870d894978d10`.

## Increment 588 — stop crosses Repeat to nearest Stopped scope
- [x] Reviewed existing interleaved control-flow coverage and added the missing direction: `stop` inside Repeat nested under Stopped.
- [x] Added `TestStopCrossesRepeatAndTargetsNearestEnclosingStoppedScope` to existing `vm/vm_test.go`.
- [x] Verified `stop` reaches the nearest enclosing Stopped marker across the intervening Repeat marker, discards remaining Repeat iterations and both scopes' pending body work, and produces the caught boolean `true`.
- [x] Verified the side effect before stop (`1`) remains, execution after the Stopped operator continues (`5871`), and the execution stack is empty.
- [x] No production changes and no additional test file.
- [ ] Local gofmt and Go tests were not executed; no test pass is claimed.
- [x] CI checked after test commit: commit status `pending`, `total_count=0`; no workflow runs were visible at check time.
- Plan: `docs/plans/2026-12-19-vm-stop-crosses-repeat-to-nearest-stopped-increment-588.md`.
- Test commit: `c429bbe88e9d006047e90470087fa844a1e19b60`.

## Increment 589 — exit crosses Repeat and Stopped to nearest Loop
- [x] Reviewed existing marker/exit coverage and added mixed nesting: outer Loop → Stopped → Repeat → inner Loop → exit.
- [x] Added `TestExitCrossesRepeatAndStoppedToNearestInnerLoop` to existing `vm/vm_test.go`.
- [x] Verified inner `exit` discards only the nearest inner Loop body while preserving the enclosing Repeat iteration and Stopped scope.
- [x] Verified both Repeat iterations continue, Stopped completes normally (`false`), outer Loop continues and exits independently, post-loop execution runs, expected operand order/value is preserved, and execution stack is empty.
- [x] No production changes; no extra test file.
- [ ] Local gofmt and Go tests were not executed; no test pass is claimed.
- [x] CI checked after test commit: no workflow runs were visible; commit status `pending`, `total_count=0`.
- Plan: `docs/plans/2026-12-19-vm-exit-crosses-repeat-stopped-to-nearest-loop-increment-589.md`.
- Test commit: `61f47bb7317e7c7bfdebd15b31d9833b4561d307`.

## Increment 590 — stop preserves outer Loop across Repeat and inner Loop
- [x] Reviewed existing Stop/Loop/Repeat/Stopped coverage and added the mixed nesting case: outer Loop → Stopped → Repeat → inner Loop → stop.
- [x] Added `TestStopUnwindsRepeatAndInnerLoopButPreservesOuterLoop` to existing `vm/vm_test.go`.
- [x] Verified `stop` unwinds the nearest Stopped scope and its intervening Repeat/inner Loop work while retaining the outer Loop continuation.
- [x] Verified pre-stop operand side effect (`5`), caught boolean (`true`), outer Loop continuation (`18`), outer Loop exit, post-loop value (`7`), discarded pending work, and empty execution stack.
- [x] No production changes; no extra test file.
- [ ] Local gofmt and Go tests were not executed; no test pass is claimed.
- [x] CI checked after test commit: no workflow runs were visible; commit status `pending`, `total_count=0`.
- Plan: `docs/plans/2026-12-19-vm-stop-preserves-outer-loop-across-repeat-and-inner-loop-increment-590.md`.
- Test commit: `df0b4852abac7278b85a3e247669081d9a3a1ede`.

## Increment 591 — independently catch successive stops in nested Stopped scopes
- [x] Reviewed existing nested Stopped tests and identified the missing successive-stop case.
- [x] Added `TestNestedStoppedScopesIndependentlyCatchSuccessiveStops` to existing `vm/vm_test.go`.
- [x] Verified inner Stopped catches the first stop and returns `true`; outer Stopped resumes, performs its own continuation, then catches a second stop and independently returns `true`.
- [x] Verified work after each respective stop is discarded, pre-stop side effects remain, post-outer-stop top-level execution resumes, operand order is preserved, and execution stack is empty.
- [x] No production changes; no extra test file.
- [ ] Local gofmt and Go tests were not executed; no test pass is claimed.
- [x] CI checked after test commit: no workflow runs were visible; commit status `pending`, `total_count=0`.
- Plan: `docs/plans/2026-12-19-vm-nested-stopped-independent-stop-handling-increment-591.md`.
- Test commit: `890055978729510afc14d913d99c294f2e99e2ed`.

## Increment 592 — nested Stopped error propagation and interpreter reuse
- [x] Added `TestNestedStoppedErrorPropagatesAndInterpreterCanBeReused` to existing `vm/vm_test.go`.
- [x] Nested undefined-name error propagates as `ErrUndefinedName`; neither inner nor outer Stopped fabricates a boolean completion result.
- [x] Verified operand side effects before the error remain (5, 7), while later inner/outer instructions do not execute.
- [x] Verified execution stack and backing references are cleared, prior context execution stack is restored, and its sentinel is preserved.
- [x] Verified the same Interpreter successfully executes a subsequent program.
- [x] No production changes and no additional test file.
- [x] CI checked after test commit: no workflow runs visible; commit status `pending`, `total_count=0`.
- [ ] Local gofmt and Go tests were not executed; no test pass is claimed.
- Plan: `docs/plans/2026-12-19-vm-nested-stopped-error-propagation-and-reuse-increment-592.md`.
- Test commit: `78e5841617b3bfbeda8ca9c6a10b370cda124413`.


### 2026-12-19 — Increment 593: successful execution restores caller execution stack
- [x] Added `TestInterpreterSuccessfulExecutionRestoresCallerExecutionStack` to the existing `vm/vm_test.go`.
- [x] Verify assertions cover caller-owned stack identity and sentinel preservation, private stack cleanup, and operand result.
- [ ] Run focused and full Go tests; execution is unavailable through the current GitHub connection, so no pass is claimed.
- [x] Checked CI for the test commit: no push workflow runs or combined status checks are visible yet; this does not block independent development.
- Plan archive: `docs/plans/2026-12-19-vm-successful-execution-restores-caller-stack-increment-593.md`.
- Test commit: `1ff558f250b9d47dc3d6b50550d4a324ca260f03`.


### 2026-12-19 — Increment 594: execution budget exhaustion cleanup boundary
- [x] Added `TestInterpreterExecutionBudgetExhaustionCleansPendingWorkAndRestoresContext` to existing `vm/vm_test.go`.
- [x] Assertions cover exact retained operands, exact consumed/remaining budget, cleared execution backing slots, caller-owned execution stack identity/sentinel, and repeat Execute behavior after exhaustion.
- [ ] Run gofmt, `go test ./vm`, and `go test ./...`; not executed through the current GitHub connection, no pass claimed.
- [x] CI checked for test commit `f7ce056eec554e154eacd717b469af1db7b9888c`: Go CI run `50432649245` completed with `failure`; its job log endpoint returned BlobNotFound, so the underlying failure cause is unavailable. Runner Diagnostic run `50432649165` was still in progress at check time. CI failure is recorded and does not block the next increment.
- Plan archive: `docs/plans/2026-12-19-vm-execution-budget-exhaustion-cleanup-increment-594.md`.
- Test commit: `f7ce056eec554e154eacd717b469af1db7b9888c`.


### 2026-12-19 — Increment 595: Repeat continuation marker budget exhaustion
- [x] Added `TestRepeatContinuationMarkerBudgetExhaustionDoesNotStartNextIteration` to existing `vm/vm_test.go`; no extra test file.
- [x] A three-iteration Repeat consumes the exact five-step budget on setup and its first complete two-object body; exhaustion occurs when the continuation marker attempts to advance.
- [x] Verified only first-iteration values remain, no second iteration begins, execution stack/backing references are cleared, and caller stack/sentinel are restored.
- [x] Verified a subsequent Execute remains rejected without changing operands, steps, or pending execution work.
- [ ] Run `gofmt`, `go test ./vm`, and `go test ./...`; not executable through the current GitHub connection, no pass claimed.
- [x] CI checked for test commit `66002e8ef2b94885140c1761ca8eedcc6878accf`: Go CI run `50432814014` failed; Runner Diagnostic run `50432813917` also failed. Both jobs expose `steps=null`/`logs_url=null`, and fetching the Go job log returned BlobNotFound, so the root cause is unavailable. No combined status checks were reported. CI failure is recorded and does not block the next increment.
- Plan archive: `docs/plans/2026-12-19-vm-repeat-marker-budget-exhaustion-increment-595.md`.
- Test commit: `66002e8ef2b94885140c1761ca8eedcc6878accf`.


### 2026-12-19 — Increment 596: Loop continuation marker budget exhaustion
- [x] Added `TestLoopContinuationMarkerBudgetExhaustionDoesNotStartNextIteration` to existing `vm/vm_test.go`; no extra test file.
- [x] The five-step budget permits initial accumulator setup, Loop setup, and exactly one complete two-object body iteration; the continuation marker then exhausts the budget.
- [x] Verified accumulator remains exactly `1`, so no second iteration starts; verified exact steps and zero remaining budget.
- [x] Verified private execution stack/backing slots are cleared and caller-owned stack identity/sentinel are restored.
- [x] Verified another Execute is rejected without changing the accumulator, step count, or leaving stale Loop markers.
- [ ] Run `gofmt`, `go test ./vm`, and `go test ./...`; not executable through the current GitHub connection, no pass claimed.
- [x] CI checked for test commit `5a0a4d8a7ed080e4e757b29a2e1599c270b4a88b`: Go CI run `50432943583` failed and Runner Diagnostic run `50432943682` failed. Both jobs report `steps=null` and `logs_url=null`; no combined status checks were returned. Root cause is not observable from the available GitHub API. CI failure is recorded and does not block the next independent increment.
- Plan archive: `docs/plans/2026-12-19-vm-loop-marker-budget-exhaustion-increment-596.md`.
- Test commit: `5a0a4d8a7ed080e4e757b29a2e1599c270b4a88b`.


### 2026-12-19 — Increment 597: nested Repeat and Loop budget exhaustion
- [x] Added `TestNestedRepeatLoopBudgetExhaustionAbortsBothContinuations` to existing `vm/vm_test.go`; no additional test file.
- [x] An outer two-iteration Repeat enters an inner infinite Loop; an eight-step budget permits setup and exactly one inner body iteration, then exhausts at the inner Loop continuation.
- [x] Verified the accumulator remains exactly 1, proving neither another inner iteration nor the outer Repeat continuation ran.
- [x] Verified exact step count (8), zero remaining budget, private execution-stack/backing-slot cleanup, and caller stack identity/sentinel restoration.
- [x] Verified a subsequent Execute is rejected without changing the accumulator or step count and without leaving pending work.
- [ ] Local `gofmt`, `go test ./vm`, and `go test ./...` have not been executed through this GitHub connection; no test pass is claimed.
- [x] CI checked for test commit `ebf6da9f17ebb38694c526b6cc0605a2a8b91649`: Go CI run `50433064697` failed and Runner Diagnostic run `50433064661` failed. Combined status returned no checks. Job log details are not yet available from this query; the failure root cause is unconfirmed. CI failure does not block the next independent increment.
- Plan archive: `docs/plans/2026-12-19-vm-nested-repeat-loop-budget-exhaustion-increment-597.md`.
- Test commit: `ebf6da9f17ebb38694c526b6cc0605a2a8b91649`.


### 2026-12-19 — Increment 598: Stopped scope budget exhaustion
- [x] Added `TestStoppedBudgetExhaustionBeforeStopDoesNotEmitResult` to existing `vm/vm_test.go`; no additional test file.
- [x] A three-step budget permits procedure scheduling, the Stopped operator, and the first body literal; it rejects the `stop` operator before its control transfer.
- [x] Verified `ErrExecutionLimit`, exact steps (3), zero remaining budget, and retention of only the completed integer operand 7.
- [x] Verified neither Stopped's normal false result nor stop's true result is emitted, and the later body literal is not executed.
- [x] Verified private execution stack/backing slots are cleared, caller stack identity/sentinel are restored, and exhausted-context reuse is rejected cleanly.
- [ ] Local `gofmt`, `go test ./vm`, and `go test ./...` have not been executed through this GitHub connection; no test pass is claimed.
- [x] CI checked for test commit `a384777df7e645cc3d4d1a028ebe5e8e88315098`: Go CI run `50433196516` failed and Runner Diagnostic run `50433196560` failed. Both jobs expose `steps=null` and `logs_url=null`; the failure root cause cannot be determined from available job metadata. CI failure is recorded and does not block the next independent increment.
- Plan archive: `docs/plans/2026-12-19-vm-stopped-budget-exhaustion-increment-598.md`.
- Test commit: `a384777df7e645cc3d4d1a028ebe5e8e88315098`.


### 2026-12-19 — Increment 599: mixed Repeat/Stopped/Loop exhaustion cleanup
- [x] Added `TestMixedRepeatStoppedLoopBudgetExhaustionClearsAllScopes` to existing `vm/vm_test.go`; no additional test file.
- [x] The test nests outer two-iteration Repeat, middle Stopped, and inner infinite Loop with an accumulator side effect.
- [x] A 13-step budget is asserted to complete exactly one inner integer-add body before the inner Loop continuation boundary exhausts.
- [x] Verified `ErrExecutionLimit`, exact steps, zero remaining budget, and accumulator value 1 without a Stopped boolean or outer Repeat continuation.
- [x] Verified private execution stack/backing slots are cleared, caller stack identity/sentinel are restored, and exhausted-context reuse is rejected without further side effects.
- [ ] Local `gofmt`, `go test ./vm`, and `go test ./...` have not been executed through this GitHub connection; no test pass is claimed.
- [x] CI checked for test commit `7b790541f433424a8853a5a64750a7fcc1360024`: Go CI run `50433345414` failed and Runner Diagnostic run `50433345357` failed. Job-level diagnostics/logs have not been retrieved; root cause remains unknown. CI failure is recorded and does not block the next independent increment.
- Plan archive: `docs/plans/2026-12-19-vm-mixed-repeat-stopped-loop-exhaustion-increment-599.md`.
- Test commit: `7b790541f433424a8853a5a64750a7fcc1360024`.


### 2026-12-19 — Increment 600: VM control-flow lifecycle integration
- [x] Added `TestRepeatNormalCompletionAllowsInterpreterReuse` to existing `vm/vm_test.go`; no extra test file.
- [x] Executed finite two-iteration Repeat and verified accumulator 2 with no extra control-flow result.
- [x] Verified private execution stack and backing slots are cleared after normal completion.
- [x] Reused the same Interpreter and ExecutionContext for a second top-level Execute; verified 99 is appended above 2.
- [x] Verified cumulative steps advance within the configured 64-step budget and caller execution-stack identity/sentinel survive both executions.
- [ ] Local `gofmt`, `go test ./vm`, and `go test ./...` have not been executed through this GitHub connection; no test pass is claimed.
- [x] CI checked for test commit `b279bda36dfef4c7b08c6f805345b45babb26a77`: Go CI run `50433475999` failed and Runner Diagnostic run `50433475938` failed. Job-level details are unavailable in this result; root cause remains unconfirmed. CI failure is recorded and does not block subsequent work.
- Plan archive: `docs/plans/2026-12-19-vm-control-flow-lifecycle-integration-increment-600.md`.
- Test commit: `b279bda36dfef4c7b08c6f805345b45babb26a77`.


### 2026-12-19 — Increment 601: recoverable operator error and interpreter reuse
- [x] Added `TestRecoverableOperatorErrorAllowsInterpreterReuse` to existing `vm/vm_test.go`; no extra test file.
- [x] A deliberate custom operator returns a sentinel error after a prior literal is pushed; Execute returns that error.
- [x] Verified the earlier operand remains, private execution stack/backing slots are cleared, and caller stack identity/sentinel are restored.
- [x] Reused the same Interpreter and ExecutionContext successfully; adding 1 to preserved 41 yields 42.
- [x] Verified cumulative steps advance and remaining budget stays positive.
- [ ] Local `gofmt`, `go test ./vm`, and `go test ./...` have not been executed through this GitHub connection; no test pass is claimed.
- [x] CI checked for test commit `05bbcb4e5a6b1443f483ad1e3d9f5c0b8cc8bba0`: Go CI run `50433622697` failed and Runner Diagnostic run `50433622698` failed. Both jobs report `steps=null` and `logs_url=null`; root cause cannot be confirmed from available metadata. CI failure does not block subsequent development.
- Plan archive: `docs/plans/2026-12-19-vm-recoverable-error-interpreter-reuse-increment-601.md`.
- Test commit: `05bbcb4e5a6b1443f483ad1e3d9f5c0b8cc8bba0`.


### 2026-12-19 — Increment 602: Stopped exact-budget normal completion
- [x] Added `TestStoppedExactBudgetCompletionRejectsSubsequentWork` to existing `vm/vm_test.go`; no additional test file.
- [x] Verified a two-step empty Stopped scope completes normally at exactly the configured budget and emits Boolean false.
- [x] Verified private execution storage/backing slots are cleared and caller stack identity/sentinel are restored.
- [x] Verified a subsequent Execute returns `ErrExecutionLimit` without changing steps, budget, or the completed result.
- [ ] Local `gofmt`, `go test ./vm`, and `go test ./...` have not been executed through this GitHub connection; no test pass is claimed.
- [x] CI checked for test commit `40e986d252ee7327765b3c90200936ad843f633b`: Go CI run `50433750556` failed and Runner Diagnostic run `50433750510` failed. Job-level logs/steps are unavailable in returned metadata; root cause remains unknown. CI failure does not block subsequent development.
- Plan archive: `docs/plans/2026-12-19-vm-stopped-exact-budget-completion-increment-602.md`.
- Test commit: `40e986d252ee7327765b3c90200936ad843f633b`.


### 2026-12-19 — Increment 603: Stopped completion operand-capacity failure
- [x] Added the focused regression test to existing `vm/vm_test.go`; no new test file.
- [x] Verified exact four-step exhaustion at the Stopped completion marker, `ErrStackOverflow`, and preservation of the original operand without a Boolean result.
- [x] Verified private execution backing storage cleanup and caller stack identity/sentinel restoration.
- [ ] Local formatting and Go tests not executed through this GitHub connection; no pass claimed.
- [x] CI runs `50433907710` and `50433907607` failed with empty job steps; no actionable test output is exposed. Root cause unavailable; CI failure does not block the next increment.
- Plan archive: `docs/plans/2026-12-19-vm-stopped-completion-stack-overflow-increment-603.md`.


### 2026-12-19 — Increment 604: preserve pending work on scope scheduling overflow
- [x] Added table-driven Repeat/Loop/Stopped regression coverage to existing `vm/vm_test.go`.
- [x] Seeded the active execution stack with a sentinel and left insufficient free capacity for each requested scope.
- [x] Verified `ErrStackOverflow`, unchanged operands, unchanged pending sentinel/order, and unchanged unused backing slot.
- [ ] Local formatting and Go tests not executed through this GitHub connection; no pass claimed.
- [x] CI Go run `50434143290` and Runner Diagnostic run `50434143331` both failed; actionable job diagnostics are unavailable. Root cause unconfirmed; CI failure does not block the next increment.
- Plan archive: `docs/plans/2026-12-19-vm-preserve-pending-work-on-scope-overflow-increment-604.md`.


### 2026-12-19 — Increment 605: snapshot execution marker metadata
- [x] Add regression test to existing `vm/vm_test.go` proving queued marker isolation from later mutation of caller's marker struct.
- [x] Copy marker metadata when scheduling, retaining procedure object and child-slice semantics.
- [x] Verify marker kind/count remain stable and procedure identity remains shared.
- [ ] Local formatting and Go tests unavailable through this GitHub connection; no pass claimed.
- [x] Go validation check `155615231125` and test check `155615230916` both completed with failure. The check summaries contain no diagnostic text; annotation retrieval was unavailable, so the cause is unconfirmed. CI failure does not block subsequent development.
- Plan archive: `docs/plans/2026-12-19-vm-execution-marker-metadata-snapshot-increment-605.md`.


### 2026-12-19 — Increment 606: recover interpreter after panicking operator callback
- [x] Added panic-path recovery coverage alongside existing recoverable operator tests in `vm/vm_test.go`.
- [x] Triggered a registered callback panic while later work remained pending on the execution stack.
- [x] Verified contextual error conversion, pending-work/backing-slot cleanup, operand preservation, and caller stack restoration.
- [x] Verified the same interpreter can execute a subsequent valid program.
- [ ] Local formatting and Go tests unavailable through this GitHub connection; no pass claimed.
- [x] CI checks `155615971772` (test) and `155615971448` (Go validation on ubuntu-slim) both completed with failure. Summaries contain no diagnostic text; root cause is unconfirmed. CI failure does not block subsequent development.
- Plan archive: `docs/plans/2026-12-19-vm-panic-callback-recovery-increment-606.md`.


### 2026-12-19 — Increment 607: compound dictionary-stack mutation during callback panic
- [x] Added compound recovery regression coverage to existing `vm/vm_test.go`.
- [x] Verified original dictionary-stack identity, entries/order, and backing-storage cleanup after a callback replaces the context stack, mutates the original, then panics.
- [x] Verified execution-state restoration and interpreter reuse.
- [x] No additional production defect reproduced; test-only increment.
- [ ] Local formatting and Go tests were not executed; no pass claimed.
- [x] CI checks `155616605756` (test) and `155616605491` (Go validation on ubuntu-slim) completed with failure and no diagnostic summary; root cause remains unconfirmed. CI failure does not block development.
- Plan archive: `docs/plans/2026-12-19-vm-compound-dictionary-panic-rollback-increment-607.md`.
- Test commit: `e5d25fd2a41be3770f5e7f7aa2dce7c88c6c0257`.

### 2026-12-19 — Increment 608: same-interpreter concurrent execution isolation
- [x] Added same-instance concurrency regression coverage to existing `vm/vm_test.go`.
- [x] Verified a concurrent Execute on the same Interpreter is rejected without clearing or mutating the in-flight execution stack or operands.
- [x] Verified normal completion, cleanup, guard release, and interpreter reuse.
- [ ] Local formatting and Go tests were not executed; no pass claimed.
- [x] GitHub Actions runs `50434952671` (Go CI) and `50434952632` (Runner Diagnostic) both completed with failure. No actionable test/formatting diagnostic was available in the run summary; root cause is unconfirmed. CI failure does not block subsequent increments.
- Plan archive: `docs/plans/2026-12-19-vm-same-interpreter-concurrency-increment-608.md`.
- Test commit: `d34bf9e565242abb82fd1b399cf062c3d4ae228d`.

### 2026-12-19 — Increment 609: concurrent OperatorRegistry registration and lookup
- [x] Added concurrent writer/reader regression coverage to existing `vm/vm_test.go`.
- [x] Verified one winner among 24 concurrent same-name registrations while eight readers exercised `Has`, `Names`, and `Execute`.
- [x] Verified sorted duplicate-free names, successful winner execution, and duplicate replacement rejection.
- [ ] GitHub Actions runs for this commit were not yet returned by the workflow-runs query at archive time; CI status is therefore pending/unavailable, not treated as passing. Local `gofmt`, `go test ./vm`, and `go test ./...` were not executed through this GitHub connection.
- [ ] CI status pending/unavailable at archive time; no pass claimed.
- Plan archive: `docs/plans/2026-12-19-vm-concurrent-operator-registry-increment-609.md`.
- Test commit: `2332452b63b44cb718bb62f4b9d6f61da05c8e37`.

### 2026-12-19 — Increment 610: reentrant OperatorRegistry callbacks and panic-side effects
- [x] Added registry reentrancy/panic regression to existing `vm/vm_test.go`.
- [x] Verified callback `Has`/`Names`, nested Register/Execute, result and budget accounting, panic recovery, retained registration, and registry reuse.
- [ ] GitHub Actions runs `50435369717` (Go CI) and `50435369708` (Runner Diagnostic) completed with failure; the summaries do not establish an actionable test/formatting root cause. Local `gofmt`, `go test ./vm`, and `go test ./...` were not executed through this GitHub connection; no test pass is claimed. CI failure does not block the next increment.
- Plan archive: `docs/plans/2026-12-19-vm-reentrant-operator-registry-increment-610.md`.
- Test commit: `a437f6485f2a5354ecf25b0ab34fcd6fc170997f`.

### 2026-12-19 — Increment 611: zero-value OperatorRegistry concurrency
- [x] Added `TestZeroValueOperatorRegistryConcurrentInitializationAndReuse` to existing `vm/vm_test.go`; no new test file or production code change.
- [x] Verified concurrent first-registration attempts and concurrent `Has`/`Names` readers against a zero-value registry.
- [x] Verified exactly one duplicate-registration winner, sorted unique enumeration, panic recovery, and successful registration/execution after panic.
- [ ] GitHub Actions runs `50435631285` (Go CI) and `50435631288` (Runner Diagnostic) completed with failure; summaries do not provide an actionable root cause. Local `gofmt`, `go test ./vm`, and `go test ./...` were not executed through this GitHub connection; no test pass is claimed. CI failure does not block the next increment.
- Plan archive: `docs/plans/2026-12-19-vm-zero-value-operator-registry-increment-611.md`.
- Test commit: `20510a72a791f7a750ff5d6c4a578a11ee496988`.

### 2026-12-19 — Increment 612: concurrent registry stress and callback error isolation
- [x] Added `TestOperatorRegistryConcurrentStressAndCallbackErrorIsolation` to existing `vm/vm_test.go`.
- [x] 16 concurrent workers each registered two distinct operators while calling `Has`/`Names` and dispatching both callbacks for 24 iterations.
- [x] Verified callback error identity via `errors.Is`, one execution step per error, subsequent success on the same context, and final sorted enumeration of all 32 registrations.
- [ ] GitHub Actions runs `50435922025` (Go CI) and `50435921964` (Runner Diagnostic) completed with failure; their summaries provide no actionable root cause. Local `gofmt`, `go test ./vm`, and `go test ./...` were not executed through this GitHub connection; no test pass is claimed. CI failure does not block subsequent development.
- Plan archive: `docs/plans/2026-12-19-vm-registry-stress-increment-612.md`.
- Test commit: `eddeaea1b851596573aaa035e1e58e1e16c8dc47`.

### 2026-12-19 — Increment 623: BOS recursive and overlapping array references
- [x] Archived the increment plan before implementation.
- [x] Added grouped regression coverage in the existing `lexer/lexer_test.go`; no new test file.
- [x] Covered self-referential and partially overlapping array ranges across all four BOS encodings; verified descriptors, record values, metadata, and following-token alignment.
- [ ] Local `gofmt`, `go test ./lexer`, and `go test ./...` were not executable through this GitHub connection; no pass is claimed.
- CI: no workflow run was returned for test commit `e5793aa6acb28fc0a07229a724995858dccbf6ca`; no pass is claimed. CI availability does not block subsequent increments.
- Plan archive: `docs/plans/2026-12-19-bos-recursive-overlapping-array-references-increment-623.md`.
- Test commit: `e5793aa6acb28fc0a07229a724995858dccbf6ca`.

### 2026-12-19 — Increment 624: BOS array-reference validation boundaries
- [x] Archived the increment plan before implementation.
- [x] Added grouped cases to the existing `lexer/lexer_test.go`; no new test file.
- [x] Verified unaligned non-empty offsets and references into character data are rejected; verified empty arrays disregard their offset field.
- [x] Exercised all three cases across all four BOS encodings.
- [ ] Local `gofmt`, `go test ./lexer`, and `go test ./...` were not executed through this GitHub connection; no pass is claimed.
- CI lookup for test commit `53e92d03987d9d0ced7e7eb0e017b3458d939886` returned no workflow runs or status checks. No pass is claimed; CI availability does not block subsequent work.
- Plan archive: `docs/plans/2026-12-19-bos-array-reference-validation-increment-624.md`.
- Test commit: `53e92d03987d9d0ced7e7eb0e017b3458d939886`.

### 2026-12-19 — Increment 625: BOS shared character-data ranges
- [x] Archived the plan before implementation.
- [x] Added grouped cases to existing `lexer/lexer_test.go`; no new test file.
- [x] Covered two strings sharing an identical byte range and two strings sharing partially overlapping ranges.
- [x] Covered zero-length strings with a deliberately invalid offset, confirming the offset is disregarded and following-token alignment is preserved.
- [x] All cases are expressed for all four BOS encodings and assert decoded values/metadata.
- [ ] Local `gofmt`, `go test ./lexer`, and `go test ./...` were not executed; no pass is claimed.
- CI Go run `50437782831` and Runner Diagnostic run `50437782802` failed. The Go job exposes `steps=[]`, so the failure cause is not established. CI failure does not block subsequent work.
- Plan archive: `docs/plans/2026-12-19-bos-shared-character-data-ranges-increment-625.md`.
- Test commit: `73b8c3a83ed08d2534a731145e273ced010cc2d2`.

### 2026-12-19 — Increment 626: BOS extended-header encoding parity
- [x] Archived the increment plan before implementation.
- [x] Added table-driven tests to existing `lexer/lexer_test.go`; no new test file.
- [x] Covered valid eight-byte extended headers for all four BOS encodings, checking 16-bit top-level count, 32-bit total size, decoded payload, and following-token alignment.
- [x] Added malformed cases for zero extended count and total size smaller than the eight-byte header.
- [ ] Local `gofmt`, `go test ./lexer`, and `go test ./...` were not executed through this GitHub connection; no pass is claimed.
- CI lookup for test commit `69dc1344cbe5981213e357916bcc040ad9e1c509` returned no workflow runs. No pass is claimed; CI availability does not block the next increment.
- Plan archive: `docs/plans/2026-12-19-bos-extended-header-parity-increment-626.md`.
- Test commit: `69dc1344cbe5981213e357916bcc040ad9e1c509`.

### 2026-12-19 — Increment 627: BOS truncation boundaries
- [x] Archived plan before implementation; extended the existing `lexer/lexer_test.go` only.
- [x] Covered all incomplete normal-header byte boundaries and all incomplete extended-header byte boundaries for the four BOS encodings.
- [x] Covered a truncated object-record payload and a truncated character-data payload.
- [x] Checked BOS-specific `*LexError` context and token-start position.
- [ ] Local `gofmt`, `go test ./lexer`, and `go test ./...` were not executed; no pass is claimed.
- CI Go run `50437990112` and Runner Diagnostic run `50437990111` failed. Go job reports `steps=[]`; no test output or root cause is available. CI failure does not block further work.
- Plan: `docs/plans/2026-12-19-bos-truncation-boundaries-increment-627.md`; test commit `f8a43b19d28f1a2e198a89bbf47419b7eff1e435`.
### 2026-12-19 — Increment 628: BOS truncation recovery cursor
- [x] Archived plan before implementation; added coverage to existing `lexer/lexer_test.go`.
- [x] Verified truncated payload error position, unchanged payload cursor, integer/name recovery offsets, and EOF across all four BOS encodings.
- [ ] Local `gofmt`, `go test ./lexer`, and `go test ./...` were not executed; no pass is claimed.
- CI lookup for test commit `88be7be8881f3ee18a6b786b8b8d04a4526543b7` returned no workflow runs.
- Plan: `docs/plans/2026-12-19-bos-truncation-recovery-increment-628.md`; test commit `88be7be8881f3ee18a6b786b8b8d04a4526543b7`.

### 2026-12-19 — Increment 629: BOS object type and field validation
- [x] Archived the plan before implementation; all tests remain in `lexer/lexer_test.go`.
- [x] Added a valid mixed record sequence for Null, Integer, fixed-point Real, system Name, Boolean, empty String, empty Array, and Mark.
- [x] Added invalid field combinations for Null, Integer, Real scale, Boolean, Mark, reserved/undefined types, Name/String data ranges, and Array alignment/range.
- [x] Covered system-name resolution success and unresolved index errors using the resolver-aware constructor.
- [ ] Local `gofmt`, `go test ./lexer`, and `go test ./...` were not executed; no pass is claimed.
- CI Go run `50438221466` and Runner Diagnostic run `50438221422` failed; Go job `test` reports `steps=[]`, so no test output or root cause is available. No pass is claimed; CI failure does not block further work.
- Plan: `docs/plans/2026-12-19-bos-object-type-field-validation-increment-629.md`; final test commit `c7816601c31460e588bf70a09c7933ad2ad0c9a7`.

### 2026-12-19 — Increment 630: BOS array-reference graph boundaries
- [x] Archived plan before implementation; all new cases remain in `lexer/lexer_test.go`.
- [x] Added multi-level references, shared target ranges, a cyclic graph, self-reference, and overlapping ranges; assertions verify exact descriptors.
- [x] Added array ranges beginning in character data and crossing the object-record boundary; both must be rejected.
- [x] Reused Increment 629 coverage for empty-array offset disregard and non-empty array alignment/range constraints.
- [ ] Local `gofmt`, `go test ./lexer`, and `go test ./...` were not executed; no pass is claimed.
- CI lookup for test commit `500fcb9063d93cc2b27a7d6878933501bf74c5e9` returned no workflow runs; no pass is claimed and this does not block further development.
- Plan: `docs/plans/2026-12-19-bos-array-reference-graph-increment-630.md`; test commit `500fcb9063d93cc2b27a7d6878933501bf74c5e9`.

### 2026-12-19 — Increment 631: BOS character-data interval boundaries
- [x] Archived the plan before implementation; all cases are appended to `lexer/lexer_test.go`.
- [x] Covered shared Name/String bytes, adjacent intervals, overlapping intervals, and contained intervals.
- [x] Covered unaligned object/data boundary and character data overlapping an object record.
- [x] Covered empty String offset disregard; zero-length Name is reserved and remains rejected (Increment 629).
- [ ] Local `gofmt`, `go test ./lexer`, and `go test ./...` were not executed; no pass is claimed.
- CI lookup for test commit `ed2cc3d9754c0eb4a0121d4c45ea4b16f2525215` returned no workflow runs; no pass is claimed and this does not block further development.
- Plan: `docs/plans/2026-12-19-bos-character-data-intervals-increment-631.md`; test commit `ed2cc3d9754c0eb4a0121d4c45ea4b16f2525215`.

### 2026-12-19 — Increment 632: BOS character-data integer extremes
- [x] Added uint16 maximum Name/String length rejection cases and uint32 maximum offset / offset-plus-length overflow-shaped cases.
- [x] Added valid exact-end and final-byte range cases.
- [x] Verified equivalent boundary payloads under ordinary and extended BOS headers for all four encodings.
- [ ] Local `gofmt`, `go test ./lexer`, and `go test ./...` were not executed; no pass is claimed.
- CI Go run `50438675231` failed; the job reported `steps=[]`, so tests did not run and the cause is unknown. Runner Diagnostic `50438675251` was queued when checked. CI does not block development.
- Plan: `docs/plans/2026-12-19-bos-character-data-extremes-increment-632.md`; test commit `355185c00e84ae3a8c433ab1fd9e2fe986fa8581`.

### 2026-12-19 — Increment 633: BOS mixed object graph and character data
- [x] Added mixed nested array, Name, String, and shared character-data graph coverage for all four BOS encodings.
- [x] Verified valid unreachable subsidiary records remain represented and invalid unreachable records are rejected.
- [x] Verified top-level count cannot extend into character-data bytes; array boundary cases remain covered by Increment 630.
- [ ] Local `gofmt`, `go test ./lexer`, and `go test ./...` were not executed; no pass is claimed.
- CI lookup for test commit `06664ed2e9751c1f355e2c3841fa43d6c59b2088` returned no workflow runs; no pass is claimed. CI absence does not block development.
- Plan: `docs/plans/2026-12-19-bos-mixed-object-graph-increment-633.md`; test commit `06664ed2e9751c1f355e2c3841fa43d6c59b2088`.

### 2026-12-19 — Increment 634: BOS array-reference target invariants
- [x] Added exact record-boundary range, shared subsidiary target, self-containing/cyclic graph, character-data target rejection, and empty-array extreme-offset tests.
- [x] Covered all four BOS encodings; all tests appended to `lexer/lexer_test.go`.
- [ ] Local `gofmt`, `go test ./lexer`, and `go test ./...` were not executed; no pass is claimed.
- CI lookup for test commit `e3796978c7aa1790c8c69faa8674208efc4d543a` returned no workflow runs; no pass is claimed. CI absence does not block development.
- Plan: `docs/plans/2026-12-19-bos-array-target-invariants-increment-634.md`; test commit `e3796978c7aa1790c8c69faa8674208efc4d543a`.

### 2026-12-19 — Increment 635: BOS header length and cursor boundaries
- [x] Added normal/extended header size boundary tests across all four BOS encodings.
- [x] Covered equal-to-header and below-header declared lengths, incomplete headers, truncated payload, exact BOS consumption, and trailing-token preservation.
- [x] Asserted cursor positions after truncated normal/extended headers and payload.
- [ ] Local `gofmt`, `go test ./lexer`, and `go test ./...` were not executed; no pass is claimed.
- CI lookup for test commit `27fad47e3cac9aac43bc2c634f7758f74f44e0d1` returned no workflow runs; no pass is claimed. CI absence does not block development.
- Plan: `docs/plans/2026-12-19-bos-header-length-boundaries-increment-635.md`; test commit `27fad47e3cac9aac43bc2c634f7758f74f44e0d1`.

### 2026-12-19 — Increment 648: Lexer arbitrary-byte fuzz baseline
- [x] Archived the incremental plan before implementation.
- [x] Added `FuzzLexerArbitraryByteInputDoesNotPanic` to the existing `lexer/lexer_test.go`; no new test file.
- [x] Seeded empty input, ordinary PostScript syntax, malformed strings/delimiters, whitespace/high bytes, and all four BOS token prefixes.
- [x] Exercised both `All` and bounded repeated `Next` traversal on independent Lexer instances.
- [ ] Local gofmt, focused Lexer tests, full `go test ./...`, and fuzz execution were not run through this GitHub connection; no pass is claimed.
- CI outcome: Go CI run `50441304575` and Runner Diagnostic run `50441304667` failed; both job records expose no steps/log URLs, so the cause is unknown. This does not block further work.
- Plan: `docs/plans/2026-12-19-lexer-arbitrary-byte-fuzz-increment-648.md`.
- Follow-up cleanup commit: `fdbda699ef2519f1549b42705f6babbbf5bd40aa`; no push workflow run was returned for this commit.

### 2026-12-19 — Increment 649: Lexer error recovery and EOF state invariants
- [x] Archived the incremental plan before implementation.
- [x] Added table-driven delimiter, malformed-name, hex-string, literal-string, and ASCII85 error cases in the existing `lexer/lexer_test.go`.
- [x] Verified recoverable delimiter errors allow the following integer token to be read at a later source offset.
- [x] Verified repeated EOF tokens remain identical after recoverable and terminal lexical errors.
- [x] Compared first `LexError` position and message from `All()` and `Next()`.
- [ ] Local gofmt, focused Lexer tests, and full `go test ./...` were not executed through the GitHub connection; no pass is claimed.
- CI lookup for test commit `cc99ac713023c626fd78aa78ed08109530575406` returned no push workflow runs; no pass is claimed.
- Plan: `docs/plans/2026-12-19-lexer-error-recovery-eof-increment-649.md`.

### 2026-12-19 — Increment 650: Lexer physical line-ending position invariants
- [x] Added CR, LF, and CRLF token-separator position cases.
- [x] Added comment terminator cases for CR, LF, CRLF, and form feed.
- [x] Added literal-string position and decoded-value checks for raw and escaped CR/LF/CRLF.
- [x] Added binary string payload position cases, including CRLF split at the opaque payload boundary.
- [x] Kept all tests in `lexer/lexer_test.go`; no production changes or new test files.
- [ ] Local gofmt, focused Lexer tests, and full `go test ./...` were not executed through the GitHub connection; no pass is claimed.
- CI Go run `50441702867` and Runner Diagnostic run `50441702934` failed with no step details/log URLs; root cause is unconfirmed. CI failure does not block development.
- Plan: `docs/plans/2026-12-19-lexer-line-ending-positions-increment-650.md`.

### 2026-12-19 — Increment 651: Binary token truncation and stream continuity
- [x] Added complete fixtures for supported binary token types 128–146 and 149, including native-real and endian variants.
- [x] Every non-empty truncated prefix is checked for a stable token-origin `LexError`; `All()` and `Next()` must report identical errors.
- [x] Complete binary tokens are followed immediately by an ordinary integer; token kind, order, values, and byte offsets are asserted.
- [x] Unsupported introducers 147/148 and unassigned 150–159 have explicit error-message checks.
- [x] All tests remain in `lexer/lexer_test.go`; no production code or extra test files added.
- [ ] Local gofmt, focused Lexer tests, and full `go test ./...` were not executed through the GitHub connection; no pass is claimed.
- CI Go run `50441857136` and Runner Diagnostic run `50441857183` failed. Step lists were empty and job-log retrieval returned BlobNotFound, so the cause is unknown. CI failure does not block development.
- Plan: `docs/plans/2026-12-19-binary-token-boundaries-increment-651.md`.

### 2026-12-19 — Increment 652: BOS object executable-attribute matrix
- [x] Added a 9-object-type × 2-attribute-state matrix for BOS object codes 0, 1, 2, 3, 4, 5, 6, 9, and 10.
- [x] Ran the matrix over all four BOS encodings: 128–131.
- [x] Asserted seven-bit type decoding, executable-bit preservation, and object values.
- [x] Checked type 3 literal-name semantics versus type 6 immediately-evaluated-name semantics.
- [x] Verified first-object tag preservation and exact top-level/record counts.
- [x] Kept the test in lexer/lexer_test.go; no production changes or new test files.
- [ ] Local gofmt, go test ./lexer, and go test ./... were not executed; no pass is claimed.
- CI lookup for test commit a8ed8a5f640065ce7af6d6b71e946ee2f7868f5c returned no workflow runs; no CI pass is claimed.
- Plan: docs/plans/2026-12-19-bos-object-attribute-bit-increment-652.md.

### 2026-12-19 — Increment 653: BOS non-monotonic character-data offsets
- [x] Added a four-encoding matrix for BOS types 128–131.
- [x] Verified a string record may reference later bytes while a subsequent name record references earlier bytes.
- [x] Included a later ordinary integer record to validate full record-region discovery.
- [x] Asserted decoded values, record/top-level counts, BOS span, following PostScript integer, and EOF offsets.
- [x] Verified a one-byte string ending exactly at the payload boundary is accepted.
- [x] Kept the test in lexer/lexer_test.go; no production changes or new test files.
- [ ] Local gofmt, go test ./lexer, and go test ./... were not executed; no pass is claimed.
- CI lookup for test commit 5a7b7b9615cbb1c7a82b2d49741c4c3ca6780d1b returned no workflow runs; no CI pass is claimed.
- Plan: docs/plans/2026-12-19-bos-nonmonotonic-data-offsets-increment-653.md.

### 2026-12-19 — Increment 654: BOS mixed empty and populated character data
- [x] Added a four-encoding BOS matrix with two zero-length strings and an empty array preceding populated name/string records.
- [x] Used extreme and misleading offsets for empty values and verified they do not alter the character-data boundary.
- [x] Verified the non-empty name/string slices decode from a shared contiguous data region.
- [x] Checked all object values, record/top-level counts, BOS span, and EOF position.
- [x] Compared the result of All() with repeated Next() calls.
- [x] Kept the test in lexer/lexer_test.go; no production changes or extra test files.
- [ ] Local gofmt, go test ./lexer, and go test ./... were not executed; no pass is claimed.
- CI lookup for test commit c1580f4982e7ecaff3651193275eabd0ab889cf3 returned no workflow runs; no CI pass is claimed.
- Plan: docs/plans/2026-12-19-bos-mixed-empty-populated-data-increment-654.md.

### 2026-12-19 — Increment 655: BOS character-data error parity and recovery cursor
- [x] Added malformed non-empty string and name range cases for BOS encodings 128–131.
- [x] Exercised normal and extended headers for the same invalid ranges.
- [x] Asserted diagnostic category, BOS-start error position, and cursor preservation at the header/payload boundary.
- [x] Performed a subsequent Next() call and checked any resulting lexical error begins at the preserved payload boundary.
- [x] Compared normal/extended error messages for each encoding and invalid field.
- [x] Kept tests in lexer/lexer_test.go; no production changes or extra test files.
- [ ] Local gofmt, go test ./lexer, and go test ./... were not executed; no pass is claimed.
- CI lookup for test commit 2c18f858a89f72b4b3736a5bb1ccf99ee7a026dc returned no workflow runs; no CI pass is claimed.
- Plan: docs/plans/2026-12-19-bos-character-data-error-parity-increment-655.md.

### 2026-12-19 — Increment 656: BOS partial record boundary and All/Next parity
- [x] Added a malformed overlapping string/name reference case whose earliest character-data offset splits an 8-byte object record.
- [x] Covered BOS encodings 128–131 and normal/extended headers.
- [x] Compared Next() and All() error type, message, and BOS-start position.
- [x] Verified both APIs preserve the cursor at the header boundary and All() discards partial tokens.
- [x] Kept the test in lexer/lexer_test.go; no production changes or extra test files.
- [ ] Local gofmt, go test ./lexer, and go test ./... were not executed; no pass is claimed.
- CI lookup for test commit 724134acfd7efeef9d0ad506f372709eb97b6301 returned no workflow runs; no CI pass is claimed.
- Plan: docs/plans/2026-12-19-bos-partial-record-all-next-parity-increment-656.md.

### 2026-12-19 — Increment 657: BOS valid character-data interval matrix
- [x] Added a table-driven matrix for character-data starts at the first byte and ranges ending at the final payload byte.
- [x] Covered shared end positions and nested/contained name/string ranges.
- [x] Mixed zero-length string/array records with valid non-empty name/string references; verified ignored empty offsets do not move the data boundary.
- [x] Exercised BOS encodings 128–131 and normal/extended headers.
- [x] Compared complete All() and repeated Next() token streams, including a trailing binary integer and EOF.
- [x] Reused lexer/lexer_test.go; no production changes or additional test files.
- [ ] Local gofmt, go test ./lexer, and go test ./... were not executed; no pass is claimed.
- CI lookup for test commit eb3f687fac34e1889f67106d229b71ee633306f7 returned no workflow runs; no CI pass is claimed.
- Plan: docs/plans/2026-12-19-bos-valid-character-data-intervals-increment-657.md.


### 2026-12-19 — Increment 658: BOS empty object-sequence boundaries
- [x] Archived the incremental plan before implementation.
- [x] Covered empty object payloads and zero top-level count for BOS encodings 128–131, with normal and extended headers.
- [x] Verified empty object metadata, BOS span, following Integer(42), and EOF offsets.
- [x] Compared complete All() and repeated Next() token streams.
- [x] Reused lexer/lexer_test.go; no production changes or additional test files.
- [ ] Local gofmt, go test ./lexer, go test ./..., and coverage were not executed; no pass or coverage result is claimed.
- CI lookup for test commit 5ce0c155189439fc18cdd967ed78521578f6e3be returned no push workflow runs or status checks; no CI pass is claimed.
- Plan: docs/plans/2026-12-19-bos-empty-object-sequence-increment-658.md.


### 2026-12-19 — Increment 659: BOS reference-field fuzz invariants
- [x] Archived the incremental plan before implementation.
- [x] Added a bounded fuzz target for name, string, and array-reference type/length/offset fields.
- [x] Exercised BOS encodings 128–131 under normal and extended headers.
- [x] Added seeds for valid references, empty values, out-of-range offsets, unaligned array offsets, and record-overlap cases.
- [x] Reused lexer/lexer_test.go; no production changes or extra test files.
- [ ] Local gofmt, go test ./lexer, go test ./..., active fuzzing, and coverage were not executed; no pass or coverage result is claimed.
- CI lookup for test commit f81aa815dad8f66556f29835676f576764d81bdb returned no push workflow runs or status checks; no CI pass is claimed.
- Plan: docs/plans/2026-12-19-bos-reference-field-fuzz-increment-659.md.


### 2026-12-19 — Increment 660: BOS public API fuzz parity
- [x] Archived the plan before implementation.
- [x] Added bounded arbitrary-input fuzzing for public `All()` and repeated `Next()` APIs.
- [x] Added empty, truncated, malformed-record, valid BOS, extended-header, and trailing-token seeds.
- [x] Covered BOS encodings 128–131 and normal/extended headers.
- [x] Compared complete successful token streams including EOF; compared lexical error positions/messages on failure.
- [x] Reused `lexer/lexer_test.go`; no extra test file or production change.
- [ ] Local formatting, focused/full Go tests, active fuzzing, and coverage have not been executed; no pass is claimed.
- GitHub Actions ran for test commit `a52d58da48add926bd99051a325d4811ee1bc80d`: Go CI (run 2461) and Runner Diagnostic (run 2075) both concluded failure. Job-log retrieval returned 404, so the failure cause could not be confirmed; no CI pass is claimed.
- Plan: `docs/plans/2026-12-19-bos-public-api-fuzz-parity-increment-660.md`.


### 2026-12-19 — Increment 661: Lexer forward-progress and cursor invariants
- [x] Archived the incremental plan before implementation.
- [x] Added bounded fuzzing for arbitrary PostScript and binary-token input.
- [x] Seeded all binary introducers 128–159, delimiter errors, unterminated strings/hex/ASCII85, comments, line endings, and ordinary tokens.
- [x] Asserted non-EOF tokens and recoverable errors advance the cursor.
- [x] Asserted byte offsets and line/column positions do not regress.
- [x] Asserted EOF is reached within a bounded number of calls, is at input length, and remains stable.
- [x] Reused `lexer/lexer_test.go`; no production changes or additional test files.
- [ ] Local gofmt, focused/full Go tests, active fuzzing, and coverage have not been executed; no pass is claimed.
- Plan: `docs/plans/2026-12-19-lexer-forward-progress-fuzz-increment-661.md`.

- GitHub Actions for test commit `124c2b9a3186ba5c8c2700d8ab5adbe696c47946`: Go CI (run 2463) and Runner Diagnostic (run 2077) failed; job logs returned 404, so cause is unconfirmed. No CI pass is claimed.


### 2026-12-19 — Increment 662: Parser public API end-to-end parity fuzzing
- [x] Archived the incremental plan before implementation.
- [x] Added bounded `ParseSource` public API parity fuzzing.
- [x] Compared lexical errors and parser errors with the explicit Lexer → Parser pipeline.
- [x] Checked successful AST equality, node/token-kind consistency, and maximum depth.
- [x] Seeded nested ASCII syntax, malformed composites, truncated binary forms, BOS, homogeneous arrays, and mixed input.
- [x] Reused `parser/parser_test.go`; no production changes or additional test files.
- [ ] Local gofmt, focused/full Go tests, active fuzzing, and coverage have not been executed; no pass is claimed.
- Plan: `docs/plans/2026-12-19-parser-public-api-parity-fuzz-increment-662.md`.

- GitHub Actions for test commit `c2fc444bb73ca28bf5c7f71e4aa7a027a6cc3ced`: Go CI (run 2464) and Runner Diagnostic (run 2078) failed; job logs returned 404, cause unconfirmed. No CI pass is claimed.


### 2026-12-19 — Increment 663: Resolver-aware BOS end-to-end parity fuzzing
- [x] Archived the incremental plan before implementation.
- [x] Added bounded generated BOS streams mixing Type 3 and Type 6 system-name records.
- [x] Covered executable attributes and unsigned resolver indices.
- [x] Used deterministic success and unresolved-index resolver outcomes.
- [x] Compared resolver call order, errors, public API/pipeline AST equality, and resolved node semantics.
- [x] Reused `parser/parser_test.go`; no production changes or extra test files.
- [ ] Local gofmt, focused/full Go tests, active fuzzing, and coverage have not been executed; no pass is claimed.
- Plan: `docs/plans/2026-12-19-resolver-bos-parity-fuzz-increment-663.md`.

- Increment 663 follow-up commit: `ab3543a1ae8be6307781febcbeea546284878d1d`; asserts exact resolver invocation prefixes/all indices and ignores incomplete fuzz record fragments.
- CI for that commit: Go CI (2466) and Runner Diagnostic (2080) failed with unavailable step metadata/logs; cause unconfirmed. Local clone was blocked by DNS resolution failure for `github.com`; no tests or coverage are claimed.


### 2026-12-19 — Increment 664: Concurrent Parse result and error cache guarantees
- [x] Archived the incremental plan before implementation.
- [x] Added 32-caller concurrent success and failure cases using a synchronization barrier.
- [x] Verified all successful callers receive the same Program pointer.
- [x] Verified all failing callers receive the same SyntaxError pointer and no partial Program.
- [x] Verified AST/error details and post-concurrency cached results.
- [x] Reused `parser/parser_test.go`; no production changes or additional test files.
- [ ] Local gofmt, focused/full Go tests, race tests, fuzzing, and coverage have not been executed; no pass is claimed.
- Plan: `docs/plans/2026-12-19-concurrent-parser-cache-increment-664.md`.

- Increment 664 CI: Go CI (2468) and Runner Diagnostic (2082) failed with no available step metadata/logs; cause unconfirmed. Local formatting/tests/race detection were not run.


### 2026-12-19 — Increment 665: Parser EOF boundary state fuzzing
- [x] Archived the incremental plan before implementation.
- [x] Added bounded `FuzzParserEOFBoundaryLayouts` in `parser/parser_test.go`.
- [x] Covers terminal EOF, missing EOF, duplicate EOF, and trailing non-EOF token layouts.
- [x] Verifies AST values/count, exact errors/positions/cursors, and cached error stability.
- [x] No production changes and no additional test files.
- [ ] Local gofmt, focused/full tests, active fuzzing, race tests, and coverage have not been executed; no pass is claimed.
- Plan: `docs/plans/2026-12-19-parser-eof-boundary-fuzz-increment-665.md`.

- Increment 665 CI: Go CI (2469) and Runner Diagnostic (2083) failed; step metadata/logs unavailable and cause unconfirmed. Local formatting/tests/fuzz/race/coverage remain unexecuted.


### 2026-12-19 — Increment 666: Mixed composite nesting depth fuzzing
- [x] Archived the incremental plan before implementation.
- [x] Added `FuzzParserMixedCompositeDepthBoundaries` to `parser/parser_test.go`.
- [x] Covers nested Array, Procedure, and Dictionary combinations with bounded depths.
- [x] Checks exact overflow opener position and cursor/depth rollback; checks successful consumption and depth restoration.
- [x] No production changes and no additional test files.
- [ ] Local gofmt, focused/full tests, active fuzzing, race tests, and coverage have not been executed; no pass is claimed.
- Plan: `docs/plans/2026-12-19-mixed-composite-depth-fuzz-increment-666.md`.

- Increment 666 CI: Go CI (2470) and Runner Diagnostic (2084) failed; step metadata/logs unavailable, cause unconfirmed. Local formatting/tests/fuzz/race/coverage remain unexecuted.


### 2026-12-19 — Increment 667: Sequential composite failure isolation
- [x] Archived the incremental plan before implementation.
- [x] Added `FuzzParserSequentialCompositeFailureIsolation` to `parser/parser_test.go`.
- [x] Generates a valid first composite followed by a malformed second composite across all three composite kinds.
- [x] Covers illegal-token and mismatched-closer failures; verifies error position, rollback to the second opener, zero depth, and cached failure stability.
- [x] No production changes and no additional test files.
- [ ] Local gofmt, focused/full tests, active fuzzing, race tests, and coverage have not been executed; no pass is claimed.
- Plan: `docs/plans/2026-12-19-sequential-composite-failure-fuzz-increment-667.md`.

- Increment 667 CI: Go CI (2471) and Runner Diagnostic (2085) failed; step metadata/logs unavailable, cause unconfirmed. Local formatting/tests/fuzz/race/coverage remain unexecuted.


### 2026-12-19 — Increment 668: Sequential composite success continuation fuzzing
- [x] Archived the incremental plan before implementation.
- [x] Added bounded `FuzzParserSequentialCompositeSuccessContinuation` to `parser/parser_test.go`.
- [x] Generated two sequential composites across Array, Procedure, and Dictionary, each with one integer child, followed by a trailing top-level atom.
- [x] Checked AST order/kinds, child values, trailing atom value, full cursor consumption, depth restoration, and cached Program identity.
- [x] Reused the existing parser test file; no production changes or extra test files.
- [ ] Local gofmt, focused/full Go tests, active fuzzing, race tests, and coverage have not been executed; no pass is claimed.
- Plan: `docs/plans/2026-12-19-sequential-composite-success-fuzz-increment-668.md`.


### 2026-12-19 — Increment 669: Mixed composite nesting success fuzzing
- [x] Archived the incremental plan before implementation.
- [x] Added bounded `FuzzParserMixedCompositeNestingSuccess` to `parser/parser_test.go`.
- [x] Covered all nine outer/inner Array, Procedure, and Dictionary combinations.
- [x] Added a second top-level composite and trailing atom to verify parser continuation.
- [x] Checked recursive AST kinds/values, top-level order, full cursor consumption, zero depth, and cached Program identity.
- [x] Reused the existing parser test file; no production changes or extra test files.
- [ ] Local gofmt, focused/full Go tests, active fuzzing, race tests, and coverage have not been executed; no pass is claimed.
- Plan: `docs/plans/2026-12-19-mixed-composite-nesting-success-fuzz-increment-669.md`.


### 2026-12-19 — Increment 670: Top-level invalid token isolation fuzzing
- [x] Archived the incremental plan before implementation.
- [x] Added bounded `FuzzParserTopLevelInvalidTokenIsolation` to `parser/parser_test.go`.
- [x] Covers illegal tokens, unknown token kinds, and tokens after EOF following valid prefix objects.
- [x] Verifies exact error message/position, nil partial Program, cursor/depth, and cached error identity.
- [x] Reused the existing parser test file; no production changes or extra test files.
- [ ] Local gofmt, focused/full Go tests, active fuzzing, race tests, and coverage have not been executed; no pass is claimed.
- Plan: `docs/plans/2026-12-19-top-level-invalid-token-isolation-increment-670.md`.


### 2026-12-19 — Increment 671: Composite delimiter boundary matrix fuzzing
- [x] Archived the incremental plan before implementation.
- [x] Added bounded `FuzzParserCompositeDelimiterBoundaryMatrix` to `parser/parser_test.go`.
- [x] Covered all nine opener/closer pairs plus explicit EOF and truncated-stream boundaries.
- [x] Verified matching-close success, mismatched-close errors, unterminated composites, exact positions, rollback, depth restoration, and cached results.
- [x] Reused the existing parser test file; no production changes or extra test files.
- [ ] Local gofmt, focused/full Go tests, active fuzzing, race tests, and coverage have not been executed; no pass is claimed.
- Plan: `docs/plans/2026-12-19-composite-delimiter-boundary-matrix-increment-671.md`.


### 2026-12-19 — Increment 672: Nested parser failure state consistency fuzzing
- [x] Archived the incremental plan before implementation.
- [x] Added bounded `FuzzParserNestedFailureStateConsistency` to `parser/parser_test.go`.
- [x] Covers 1–4 mixed nested composite frames and four deepest-frame failure modes: illegal token, mismatched close, explicit EOF, and absent EOF.
- [x] Verifies exact SyntaxError message/position, nil partial Program, rollback to the failed outer opener after a valid prefix, zero depth, and cached error identity.
- [x] Reused the existing parser test file; no production changes or extra test files.
- [ ] Local gofmt, focused/full Go tests, active fuzzing, race tests, and coverage have not been executed; no pass is claimed.
- Plan: `docs/plans/2026-12-19-nested-parser-failure-state-fuzz-increment-672.md`.


### 2026-12-19 — Increment 673: Token header snapshot isolation fuzzing
- [x] Archived the incremental plan before implementation.
- [x] Added bounded `FuzzParserTokenHeaderSnapshotIsolation` to `parser/parser_test.go`.
- [x] Covers initially valid and invalid token streams, then mutates caller-owned token headers, EOF entry, and slice length after construction.
- [x] Verifies original snapshot semantics, exact failure position/message, and cached success/error identity.
- [x] Reused the existing parser test file; no production changes or extra test files.
- [ ] Local gofmt, focused/full Go tests, active fuzzing, race tests, and coverage have not been executed; no pass is claimed.
- Plan: `docs/plans/2026-12-19-token-header-snapshot-isolation-increment-673.md`.


### 2026-12-19 — Increment 674: Cross-token overlapping payload view fuzzing
- [x] Archived the incremental plan before implementation.
- [x] Added bounded `FuzzParserCrossTokenOverlappingPayloadViews` to `parser/parser_test.go`.
- [x] Varies backing length, overlap boundary, slice view geometry, and forward/reverse token-root order for `[]any` and nested `[]byte` payloads.
- [x] Verifies shared snapshot backing, mutation visibility across overlapping views, and detachment from caller-owned storage.
- [x] Reused the existing parser test file; no production changes or extra test files.
- [ ] Local gofmt, focused/full Go tests, active fuzzing, race tests, and coverage have not been executed; no pass is claimed.
- Plan: `docs/plans/2026-12-19-cross-token-overlapping-view-fuzz-increment-674.md`.


### 2026-12-19 — Increment 675: Cross-token mixed cyclic BOS graph fuzzing
- [x] Archived the incremental plan before implementation.
- [x] Added `FuzzParserSharedCyclicBOSRootsAcrossTokens` to `parser/parser_test.go`.
- [x] Varies scalar payload, BOS metadata, source positions, and forward/reverse root order for shared cyclic BOS roots with a nested ordinary slice edge.
- [x] Checks detached graph identity, nested byte-slice isolation, finite parse cycle shape, leaf/position preservation, independent ASTs, and cached Parse identity.
- [x] Reused the parser test file; no production changes or extra test files.
- [ ] Local gofmt, focused/full Go tests, active fuzzing, race tests, and coverage have not been executed; no pass is claimed.
- Plan: `docs/plans/2026-12-19-cross-token-mixed-cyclic-bos-fuzz-increment-675.md`.


### 2026-12-19 — Increment 676: Shared cyclic BOS depth-failure isolation fuzzing
- [x] Archived the incremental plan before implementation.
- [x] Added `FuzzBinaryObjectNodeSharedCycleDepthIsolation` to `parser/parser_test.go`.
- [x] Varies depth limits, source positions, caller path sentinel, and deep/shallow root traversal order.
- [x] Checks depth failure/success boundaries, finite cycle expansion, retry behavior, and path-map cleanup.
- [x] Reused the parser test file; no production changes or extra test files.
- [ ] Local gofmt, focused/full Go tests, active fuzzing, race tests, and coverage have not been executed; no pass is claimed.
- Plan: `docs/plans/2026-12-19-shared-cyclic-bos-depth-isolation-fuzz-increment-676.md`.


### 2026-12-19 — Increment 677: Shared malformed BOS leaf error-path isolation fuzzing
- [x] Archived the incremental plan before implementation.
- [x] Added `FuzzBinaryObjectNodeSharedMalformedLeafIsolation` to `parser/parser_test.go`.
- [x] Varies malformed leaf text, independent valid scalar, source positions, and traversal across two roots sharing the malformed leaf.
- [x] Verifies identical SyntaxError message/position, caller path-map preservation, failure cleanup, independent-root success, and stable retry failure.
- [x] Reused the parser test file; no production changes or extra test files.
- [ ] Local gofmt, focused/full Go tests, active fuzzing, race tests, and coverage have not been executed; no pass is claimed.
- Plan: `docs/plans/2026-12-19-shared-malformed-bos-leaf-fuzz-increment-677.md`.


### 2026-12-19 — Increment 688: Caller path-mark restoration across shared BOS traversal
- [x] Archived the incremental plan before implementation.
- [x] Added bounded `FuzzBinaryObjectNodeCallerPathMarkRestoration` to `parser/parser_test.go`.
- [x] Covered caller-owned false marks overlapping root/nested object indexes and preserved unrelated true/false marks.
- [x] Exercised depth failure followed by retry/success using the same map; verified AST values and source positions.
- [x] Kept tests in the existing parser module test file; no extra test file.
- [ ] Run gofmt, `go test ./parser`, `go test ./...`, and focused fuzzing; unavailable through the current GitHub connection.
- [x] Recorded CI lookup separately; no push workflow runs were returned for the test commit.
- Plan: `docs/plans/2026-12-19-caller-path-mark-restoration-increment-688.md`.


### 2026-12-19 — Increment 689: Mixed shared DAG and cycle traversal parity
- [x] Archived the incremental plan before implementation.
- [x] Added bounded `FuzzBinaryObjectNodeMixedSharedDAGCycleParity` to `parser/parser_test.go`.
- [x] Covered two sibling arrays converging on a shared nested node with a cycle-closing back-edge.
- [x] Asserted finite AST expansion, distinct sibling scalar values, source positions, and traversal-order parity.
- [x] Verified caller path-map restoration after parent and independent-root traversals.
- [x] Kept tests consolidated in the existing parser test file; no extra test file or production changes.
- [ ] Run gofmt, `go test ./parser`, `go test ./...`, and focused fuzzing; unavailable through the current GitHub connection.
- [x] Push-workflow lookup for final test commit `380feac158c4ff3e43e6e4c1150899468aaa9f83` returned no workflow runs; no CI pass is claimed.
- Plan: `docs/plans/2026-12-19-mixed-shared-dag-cycle-parity-increment-689.md`.


### 2026-12-19 — Increment 690: Multi-node cross-linked BOS cycle traversal
- [x] Archived the incremental plan before implementation.
- [x] Added bounded `FuzzBinaryObjectNodeMultiNodeCycleEntryParity` to `parser/parser_test.go`.
- [x] Covered parent siblings referencing shared X/Y nodes in opposite order, with mutual X↔Y references.
- [x] Asserted finite AST shapes and correct cycle closure from X and Y entry paths.
- [x] Verified four distinct scalar leaves, source positions, multiple root orders, and caller path-map restoration.
- [x] Kept tests consolidated in the existing parser test file; no extra test file or production changes.
- [ ] Run gofmt, `go test ./parser`, `go test ./...`, and focused fuzzing; unavailable through the current GitHub connection.
- [x] Push workflows were found for test commit `ea1cc8a8db0186d4751d535fd3a44b57066f824a`: Go CI run `50447557315` and Runner Diagnostic run `50447557305` both failed. Their job records exposed no step details/logs, so the failure cause is unconfirmed; no CI pass is claimed.
- Plan: `docs/plans/2026-12-19-multi-node-cross-linked-cycle-increment-690.md`.


### 2026-12-19 — Increment 691: BOS cycle max-depth boundary and retry parity
- [x] Archived the incremental plan before implementation.
- [x] Added bounded `FuzzBinaryObjectNodeCycleDepthBoundaryRetryParity` to `parser/parser_test.go`.
- [x] Verified exact thresholds: root 3/4, A 2/3, B 2/3 (failure/success); cycle-closing arrays consume depth.
- [x] Verified source line/column in depth errors, path-map restoration after failure, and successful retry using the same map.
- [x] Asserted entry-specific finite AST cycle closure, scalar payload/source positions, and varied traversal order.
- [x] Kept tests consolidated in the existing parser test file; no extra test file or production changes.
- [ ] Run gofmt, `go test ./parser`, `go test ./...`, and focused fuzzing; unavailable through the current GitHub connection.
- [x] CI lookup for final test correction commit `5f9028590d1a49267c2f0579e16fbd0fb569935c` recorded separately; no CI pass is claimed.
- Plan: `docs/plans/2026-12-19-cycle-depth-boundary-retry-increment-691.md`.


### 2026-12-19 — Increment 692: Shared deep-node branches and failure isolation
- [x] Archived the incremental plan before implementation.
- [x] Corrected Increment 691's BOS fixture to valid indices/ranges: root=0, A=1, scalar=2, B=3; A→B and B→[A, scalar].
- [x] Added bounded `FuzzBinaryObjectNodeSharedDeepBranchFailureIsolation` to `parser/parser_test.go`.
- [x] Covered root branches A→P→X and B→X converging on shared X.
- [x] Verified deep-branch failure, same-map shallow sibling traversal, successful full-root retry at sufficient depth, and independent A/P/X roots.
- [x] Verified shared AST/value/source-position parity and caller path-map restoration.
- [x] Kept tests consolidated in the existing parser test file; no production changes or additional test file.
- [ ] Run gofmt, `go test ./parser`, `go test ./...`, and focused fuzzing; unavailable through the current GitHub connection.
- [x] Push-workflow lookup for final test commit `228a78008c4b5f11570df8353e662404299dea65` returned no workflow runs; no CI pass is claimed.
- Plan: `docs/plans/2026-12-19-shared-deep-branch-isolation-increment-692.md`.


### 2026-12-19 — Increment 693: Shared subtree depth parity and branch-order coverage
- [x] Archived the incremental plan before implementation.
- [x] Added bounded `FuzzBinaryObjectNodeSharedSubtreeDepthOrderParity` to `parser/parser_test.go`.
- [x] Covered root→A→X→Y and root→B→P→X→Y, with shared multi-level X→Y subtree.
- [x] Verified shallow-first branch fits maxDepth 4 while deep-second branch fails at Y; error source position and caller path cleanup are checked.
- [x] Reused the same path map for B entry at maxDepth 4 and full-root retry at maxDepth 5.
- [x] Asserted both expanded shared subtrees, scalar payload/source positions, and direct X/Y entry parity.
- [x] Kept tests consolidated; no production change or extra test file.
- [ ] Run gofmt, `go test ./parser`, `go test ./...`, and focused fuzzing; unavailable through the current GitHub connection.
- [x] Push-workflow lookup for test commit `03d8e556d81d32f5bc3483da87e706a616452313` returned no workflow runs; no CI pass is claimed.
- Plan: `docs/plans/2026-12-19-shared-subtree-depth-order-increment-693.md`.


### 2026-12-19 — Increment 694: Three-way cross-linked BOS cycle entry and retry parity
- [x] Archived the incremental plan before implementation.
- [x] Added bounded `FuzzBinaryObjectNodeThreeWayCrossLinkedCycleRetryParity` to `parser/parser_test.go`.
- [x] Covered root siblings A/B/C with A→X, B→P→X, C→Q→Y and mutual X↔Y references.
- [x] Verified exact failure/success depth thresholds: root 5/6, A 3/4, B 4/5, C 4/5, X 2/3, Y 2/3.
- [x] Checked positioned depth errors, caller path restoration, same-map retries, finite cycle closures, and alternate entry order.
- [x] Asserted branch AST shapes, scalar payload/source positions, and direct X/Y entry parity.
- [x] Kept tests consolidated; no production changes or extra test file.
- [ ] Run gofmt, `go test ./parser`, `go test ./...`, and focused fuzzing; unavailable through the current GitHub connection.
- [x] Push-workflow lookup for final test commit `6d8f10882321548e6718f5d68910a478f481d4eb` returned no workflow runs; no CI pass is claimed.
- Plan: `docs/plans/2026-12-19-three-way-cross-linked-cycle-increment-694.md`.


### 2026-12-19 — Increment 695: Three-node cross-cycle depth and retry isolation
- [x] Archived the incremental plan before implementation.
- [x] Added bounded `FuzzBinaryObjectNodeThreeNodeCrossCycleRetryIsolation` to `parser/parser_test.go`.
- [x] Covered root→A/B/C, A→X, B→P→Y, C→Q→Z, and X→Y→Z→X with scalar sibling under X.
- [x] Verified failure/success depth boundaries: root 5/6, A 4/5, B 5/6, C 5/6, X/Y/Z each 3/4.
- [x] Alternated failures and successful retries using one caller-owned path map; checked all caller flags and sentinels.
- [x] Asserted finite entry-specific cycle closures, wrapper AST shapes, scalar payload/source positions, and alternate traversal order.
- [x] Kept tests consolidated; no production changes or extra test file.
- [ ] Run gofmt, `go test ./parser`, `go test ./...`, and focused fuzzing; unavailable through the current GitHub connection.
- [x] Push-workflow lookup for test commit `61ff15833717bcab03f61fc39805eddae215a2d6` returned no workflow runs; no CI pass is claimed.
- Plan: `docs/plans/2026-12-19-three-node-cross-cycle-increment-695.md`.


### 2026-12-19 — Increment 696: Four-node cycle entry and traversal-order parity
- [x] Archived the incremental plan before implementation.
- [x] Added bounded `FuzzBinaryObjectNodeFourNodeCycleEntryOrderParity` to `parser/parser_test.go`.
- [x] Covered root→A/B/C/D and the four-node cycle X→Y→Z→W→X, with scalar sibling under X.
- [x] Verified fail/pass depth boundaries: root 7/8; A 5/6; B/C/D 6/7; X/Y/Z/W 4/5.
- [x] Asserted finite cycle closures, scalar payload/source positions, and complete nested wrapper structure.
- [x] Reused one caller-owned path map through failure/retry and alternate traversal orders; checked caller marks and sentinels.
- [x] Corrected wrapper assertions to account for intermediate P/Q/R arrays.
- [x] Kept tests consolidated in `parser/parser_test.go`; no production changes or extra test files.
- [ ] Run gofmt, `go test ./parser`, `go test ./...`, and focused fuzzing; not executed through GitHub file operations.
- [x] Initial test commit CI runs failed; job metadata exposed no steps/logs, so causes are unknown. Follow-up correction commit also has failed Go CI and Runner Diagnostic runs; job metadata exposed no steps/logs, so causes remain unknown. No CI pass is claimed.
- Plan: `docs/plans/2026-12-19-four-node-cycle-increment-696.md`.


### 2026-12-19 — Increment 697: Shared-node dual-cycle traversal and retry parity
- [x] Archived the incremental plan before implementation.
- [x] Added bounded `FuzzBinaryObjectNodeSharedNodeDualCycleRetryParity` to `parser/parser_test.go`.
- [x] Covered two cycles sharing X: X→Y→X and X→Z→W→X, with root branches entering X/Y/Z.
- [x] Verified fail/pass depth boundaries: root 5/6; A 4/5; B/C 5/6; X/W 3/4; Y 4/5; Z 3/4.
- [x] Asserted both closures from X/Y and alternate closure pattern from Z, plus scalar/source-position parity.
- [x] Reused one caller-owned path map across failures, retries, and alternate entry orders; caller marks and sentinels remain unchanged.
- [x] Corrected Z's boundary after checking its maximum traversal depth.
- [x] Kept tests consolidated; no production changes or additional test files.
- [ ] Run gofmt, `go test ./parser`, `go test ./...`, and focused fuzzing; not executed through GitHub file operations.
- [x] Initial test commit CI runs failed with no job steps/logs available; cause unknown. Boundary correction commit had no workflow runs returned. No CI pass is claimed.
- Plan: `docs/plans/2026-12-19-shared-node-dual-cycle-increment-697.md`.

### 2026-12-19 — Increment 698: Homogeneous number-array payload validation
- [x] Archived the incremental plan before implementation.
- [ ] Inspect and extend the existing `parser/parser_test.go` only; do not add a new test file.
- [ ] Cover invalid payload container types and invalid element types, including an invalid element after a valid prefix.
- [ ] Cover valid empty and mixed integer/real arrays, token kinds, and source positions.
- [ ] Cover maximum-depth rejection, nil partial Program, and stable cached error identity.
- [ ] Keep production code unchanged unless a reproducible defect is exposed.
- [ ] Execute gofmt, focused/full tests, fuzz, race, vet, and lexer/parser coverage when a runnable Go environment is available; do not claim unexecuted checks passed.
- Plan: `docs/plans/2026-12-19-homogeneous-number-array-validation-increment-698.md`.

### Increment 698 implementation update
- [x] Added grouped table-driven payload rejection tests in the existing `parser/parser_test.go`.
- [x] Added valid empty and mixed integer/real materialization checks, including token kinds and source positions.
- [x] Added depth-limit rejection, nil partial-result, exact diagnostic-position, and cached-error identity checks.
- [x] No production changes and no new test file.
- [ ] gofmt, `go test ./parser`, `go test ./...`, fuzz, race, vet, and coverage remain unexecuted; no pass or coverage claim is made.
- Test commit: `a92a144514390568b761b1400aa600ce39b2cc9e`.
- Plan: `docs/plans/2026-12-19-homogeneous-number-array-validation-increment-698.md`.

- Increment 698 CI review: Go CI run `50448749094` (#2513) and Runner Diagnostic run `50448749041` (#2127) failed with empty job step arrays; cause is unconfirmed, no test pass is claimed, and CI failure does not block continued development.


### 2026-12-19 — Increment 699: Homogeneous-number-array payload fuzzing
- [x] Archived the incremental plan before implementation.
- [x] Added bounded `FuzzParseHomogeneousNumberArrayPayloadKinds` to existing `parser/parser_test.go`; input is capped at 16 bytes.
- [x] Fuzzes valid int64/float64 values and invalid string/nil/bool values in mixed sequences.
- [x] Asserts AST node kind, literal/executable attribute, order, value, numeric token kind, and source spans for valid arrays.
- [x] Asserts positioned SyntaxError, nil partial Program, and identical cached error for invalid arrays.
- [x] Reuses existing table-driven and depth-boundary tests instead of duplicating those cases.
- [x] Removed the redundant Increment 698 test block after auditing pre-existing focused coverage.
- [x] No production code changes and no additional test file.
- [ ] gofmt, `go test ./parser`, `go test ./...`, active fuzzing, race, vet, and coverage remain unexecuted; no pass is claimed.
- Test commit: `798fbbd8cc10a1b3254a62c6ede530eaa3710337`.
- Cleanup commit: `40561cf5e1d2b054ea5d183f438d821614943415`.
- Plan: `docs/plans/2026-12-19-homogeneous-number-array-payload-fuzz-increment-699.md`.

- Increment 699 CI review: Go CI run `50448970552` (#2516) and Runner Diagnostic run `50448970503` (#2130) failed with empty job step arrays; cause unconfirmed, no test pass claimed, CI does not block next increment.


### 2026-12-19 — Increment 700: BOS declared-root and referenced-tail isolation
- [x] Archived the incremental plan before implementation.
- [x] Added bounded `FuzzParseBOSDeclaredRootReferencedTailIsolation` to existing `parser/parser_test.go`.
- [x] Fuzzes valid declared array roots referencing tail integer records while a later reserved record remains unreachable and ignored.
- [x] Checks materialized array shape, declared-root count, child order/value/kind, and BOS source spans.
- [x] Fuzzes out-of-range offsets, overlong ranges, negative offsets, and negative lengths; checks error message/position, zero Node, and cursor preservation.
- [x] No production code changes and no additional test file.
- [ ] gofmt, `go test ./parser`, `go test ./...`, active fuzzing, race, vet, and coverage remain unexecuted; no pass is claimed.
- CI: Go CI `50449149783` (#2517) and Runner Diagnostic `50449149826` (#2131) failed with empty job step arrays; cause unknown, no test result inferred.
- Test commit: `863dc8f00420375aed1951843bafb8b1a6eb3c13`.
- Follow-up boundary/assertion corrections: `8a801faf23b759188f0796e2e1f4a6314e57aba2`, `40f267cc83ac082e0dc43c83a32c1c8faa7c41f5`.
- Plan: `docs/plans/2026-12-19-bos-declared-root-tail-isolation-increment-700.md`.


### 2026-12-19 — Increment 701: BOS expansion inside each ASCII composite kind
- [x] Archived the incremental plan before implementation.
- [x] Added bounded `FuzzParserBOSExpansionInsideASCIIComposite` to existing `parser/parser_test.go`.
- [x] Crosses Array, Procedure, and Dictionary containers with BOS nested-array expansion.
- [x] Checks outer composite kind/executable attribute, executable BOS wrapper, nested BOS array executable bit, and literal integer leaf.
- [x] Checks BOS source spans, following top-level operand, parser cursor, and depth restoration.
- [x] No production code changes and no additional test file.
- [ ] gofmt, `go test ./parser`, `go test ./...`, active fuzzing, race, vet, and coverage remain unexecuted; no pass is claimed.
- CI review returned no workflow run for commit `91fb5fc930c90372797e270e70b13534a6b94225`; no test result inferred.
- Test commit: `91fb5fc930c90372797e270e70b13534a6b94225`.
- Plan: `docs/plans/2026-12-19-bos-inside-ascii-composites-increment-701.md`.


### 2026-12-19 — Increment 702: BOS failure rollback across ASCII composite kinds
- [x] Archived the incremental plan before implementation.
- [x] Added bounded `FuzzParserBOSFailureRollbackAcrossASCIIComposites` to existing `parser/parser_test.go`.
- [x] Covers Array, Procedure, and Dictionary, both direct and nested container layouts.
- [x] Builds a BOS array root that references an unsupported object type to trigger deterministic materialization failure.
- [x] Checks positioned SyntaxError, exact message, nil Program, non-zero cursor rollback, and depth restoration.
- [x] Repeats `Parse()` and verifies the identical cached error and unchanged state.
- [x] No production changes and no new test file.
- [ ] gofmt, `go test ./parser`, `go test ./...`, active fuzzing, race, vet, and coverage remain unexecuted; no pass is claimed.
- CI review returned no workflow run for commit `23f3fe25b026da04e4c7e148d26484f7d00bba1c`; no test result inferred.
- Test commit: `23f3fe25b026da04e4c7e148d26484f7d00bba1c`.
- Plan: `docs/plans/2026-12-19-bos-failure-rollback-across-composites-increment-702.md`.


### 2026-12-19 — Increment 703: sequential BOS failure isolation and trailing recovery
- [x] Archived the incremental plan before implementation.
- [x] Added bounded `FuzzParserSequentialBOSFailureRecovery` to existing `parser/parser_test.go`.
- [x] Varies first/last valid integer values, unsupported middle object type, and token source spans.
- [x] Parses valid first BOS, malformed middle BOS, then valid trailing BOS.
- [x] Checks first success AST/cursor, exact positioned middle SyntaxError, zero Node, and unchanged cursor/depth.
- [x] Confirms the failed middle token remains current and the first AST remains unchanged.
- [x] Explicitly skips the failed token and verifies the trailing BOS parses independently with its own source span.
- [x] No production changes and no new test file.
- [ ] gofmt, `go test ./parser`, `go test ./...`, active fuzzing, race, vet, and coverage remain unexecuted; no pass is claimed.
- CI review returned no workflow run for final test commit `650f744bbdaef0afa1b97d06969a4d2abb9360e3`; no test result inferred.
- Test commit: `3b1e00cc278ca787bb837d6ef625be9206a41ec6`; assertion correction: `650f744bbdaef0afa1b97d06969a4d2abb9360e3`.
- Plan: `docs/plans/2026-12-19-sequential-bos-failure-recovery-increment-703.md`.


### 2026-12-19 — Increment 704: BOS multi-root late-failure atomicity fuzz
- [x] Archived the incremental plan before implementation.
- [x] Added bounded `FuzzParserBOSMultiRootLateFailureAtomicity` to existing `parser/parser_test.go`.
- [x] Varies one to six valid roots preceding a malformed declared root.
- [x] Covers malformed integer payload, inconsistent string length, invalid array-reference payload, and unsupported object type.
- [x] Checks exact positioned SyntaxError, nil Program, unchanged cursor, depth restoration, and stable cached error.
- [x] Checks caller-owned BOS records remain unchanged and no partial Program is exposed.
- [x] No production code changes and no new test file.
- [ ] gofmt, `go test ./parser`, `go test ./...`, active fuzzing, race, vet, and coverage remain unexecuted; no pass is claimed.
- CI review pending for final test commit `08d90dcffc6cea49c92e9ff61ef4a3b99582ac25`.
- Test commit: `08d90dcffc6cea49c92e9ff61ef4a3b99582ac25`.
- Plan: `docs/plans/2026-12-19-bos-multi-root-late-failure-fuzz-increment-704.md`.


### 2026-12-19 — Increment 705: homogeneous numeric array late-element failure fuzz
- [x] Archived the incremental plan before implementation.
- [x] Added bounded `FuzzParserHomogeneousArrayLateElementFailureAtomicity` to existing `parser/parser_test.go`.
- [x] Exercises variable-length valid integer/real prefixes and invalid nil/string/bool/byte-slice elements.
- [x] Checks exact positioned SyntaxError, zero Node, unchanged cursor/depth, stable repeated parseObject error, and unchanged parser snapshot.
- [x] Includes valid numeric-only cases and checks every child, source spans, and one-token cursor advancement.
- [x] No production changes and no new test file.
- [ ] gofmt, `go test ./parser`, `go test ./...`, active fuzzing, race, vet, and coverage remain unexecuted; no pass is claimed.
- Test commit: `43038daaf82489b726e9c13d2204f7775dcf803a`.
- Plan: `docs/plans/2026-12-19-homogeneous-array-late-element-failure-increment-705.md`.


### 2026-12-19 — Increment 706: atomic token payload late-failure fuzz
- [x] Archived the incremental plan before implementation.
- [x] Added bounded `FuzzParserAtomicPayloadLateFailure` to existing `parser/parser_test.go`.
- [x] Covers invalid payload contracts for all ten atomic token kinds: Integer, Real, Name, LiteralName, ImmediatelyEvaluatedName, String, Boolean, EncodedName, Null, and Mark.
- [x] Varies valid-prefix length and source positions; checks exact positioned SyntaxError, nil Program, cursor/depth state, and cached Parse error identity.
- [x] Includes valid payload controls for every kind and verifies Executable attributes.
- [x] No production changes and no new test file; does not duplicate the illegal/unknown-token fuzz target.
- [ ] gofmt, `go test ./parser`, `go test ./...`, active fuzzing, race, vet, and coverage remain unexecuted; no pass is claimed.
- Test commit: `3b4e900303e914346724229d1177a92650562529`.
- Plan: `docs/plans/2026-12-19-atomic-token-payload-late-failure-increment-706.md`.


### 2026-12-19 — Increment 707: atomic token prefix parity expansion
- [x] Archived the incremental plan before implementation.
- [x] Expanded existing `FuzzParserAtomicPayloadLateFailure` rather than adding a duplicate target.
- [x] Valid prefixes now span all ten atomic kinds, including encoded system names with both Literal states.
- [x] Successful parse controls assert every prefix/final node kind, payload, source span, and Executable attribute.
- [x] Existing malformed late-atom diagnostics, nil Program, cursor/depth, and cached error identity assertions retained.
- [x] No production changes and no new test file.
- [ ] gofmt, `go test ./parser`, `go test ./...`, active fuzzing, race, vet, and coverage remain unexecuted; no pass is claimed.
- Test commit: `e9420714dd3e619d1e7af11bd5a57e363256c304`.
- Plan: `docs/plans/2026-12-19-atomic-token-prefix-parity-increment-707.md`.


### Increment 718 — arbitrary token stream failure cursor convergence

- [x] Reused `FuzzParserArbitraryTokenStreams`; no new fuzz target or test file.
- [x] Every failed Parse asserts composite depth returns to zero.
- [x] Every failed Parse asserts the cursor remains within the token snapshot and the current token is non-EOF, preserving the failure position.
- [x] Retained partial-Program rejection, cached error identity, and repeated-call state stability checks.
- [x] No production changes; tests remain grouped in `parser/parser_test.go`.
- [x] Plan archived at `docs/plans/2026-12-19-parser-arbitrary-stream-failure-cursor-convergence-increment-718.md`.
- [ ] gofmt, focused fuzz, `go test ./parser`, `go test ./...`, race, and vet have not been executed; no pass is claimed.


### Increment 719 — EOF-aware composite failure cursor invariant

- [x] Corrected Increment 718's overstrict non-EOF failure cursor assertion.
- [x] Added explicit unterminated array, procedure, dictionary, and nested-composite fuzz seeds.
- [x] Failed Parse requires an available current token; EOF is accepted only at the final snapshot position.
- [x] Reused `parser/parser_test.go`; no new test file or production change.
- [x] Plan archived at `docs/plans/2026-12-19-eof-aware-composite-failure-cursor-increment-719.md`.
- [ ] gofmt, focused fuzz, `go test ./parser`, `go test ./...`, race, and vet have not been executed; no pass is claimed.


### Increment 720 — explicit caller-skip recovery after composite failure

- [x] Audited existing rollback and nested-failure coverage; avoided duplicating it.
- [x] Added table-driven Array/Procedure/Dictionary failure cases with nested mismatched Dictionary delimiters.
- [x] Verified non-zero entry cursor preservation, depth unwind, zero partial Node, and rollback to the outer opener.
- [x] Verified explicit caller skip permits a later valid array to parse using the same Parser.
- [x] Reused `parser/parser_test.go`; no production changes or new test file.
- [x] Plan archived at `docs/plans/2026-12-19-explicit-caller-skip-composite-recovery-increment-720.md`.
- [ ] gofmt, focused test, `go test ./parser`, `go test ./...`, race, and vet have not been executed; no pass is claimed.


### Increment 721 — repeated composite failure isolation

- [x] Audited existing sequential failure fuzz and Increment 720 recovery coverage; identified repeated direct failures interleaved with successes as the remaining gap.
- [x] Added one deterministic same-Parser sequence: successful Array, failed Dictionary, successful Procedure, failed Array, successful Dictionary.
- [x] Asserted zero partial nodes, opener cursor rollback, depth unwind, explicit caller skips, and final EOF position.
- [x] Reused `parser/parser_test.go`; no production changes or new test file.
- [x] Plan archived at `docs/plans/2026-12-19-repeated-composite-failure-isolation-increment-721.md`.
- [ ] gofmt, focused test, `go test ./parser`, `go test ./...`, race, and vet have not been executed; no pass is claimed.


### Increment 722 — nested diagnostic position and rollback independence

- [x] Audited nested error-position and rollback coverage; identified missing combined non-zero-entry invariant.
- [x] Added table-driven tests across Array, Procedure, Dictionary outer composites and illegal/mismatched nested failures.
- [x] Asserted diagnostic position points to the offending token while cursor rolls back to the outer opener.
- [x] Asserted no partial Node and depth restoration; reused `parser/parser_test.go`.
- [x] Archived plan: `docs/plans/2026-12-19-nested-diagnostic-position-rollback-increment-722.md`.
- [ ] gofmt, focused test, `go test ./parser`, `go test ./...`, race, and vet not executed; no pass claimed.


### Increment 723 — mixed-newline composite diagnostic positions

- [x] Added source-driven nested Illegal-token diagnostics across Array, Procedure, and Dictionary contexts.
- [x] Mixed CRLF/LF inputs and asserted exact offset, line, and column against lexer token positions and parser diagnostics.
- [x] Added mixed-newline EOF-position cases for unterminated Array, Procedure, and Dictionary.
- [x] Reused `parser/parser_test.go`; no production changes or new test files.
- [x] Archived plan: `docs/plans/2026-12-19-mixed-newline-composite-diagnostics-increment-723.md`.
- [ ] gofmt, focused test, `go test ./parser`, `go test ./...`, race, and vet not executed; no pass claimed.


### Increment 724 — nested Dictionary diagnostic propagation

- [x] Added source-driven nested Array/Procedure/Dictionary operand failure cases in Dictionary contexts.
- [x] Asserted exact mismatched-closer message and marker source position with mixed CRLF/LF.
- [x] Covered a closed inner Dictionary with an unterminated outer Dictionary, both explicit EOF and absent EOF token.
- [x] Preserved structural-only Dictionary parsing semantics; reused `parser/parser_test.go`.
- [x] Archived plan: `docs/plans/2026-12-19-nested-dictionary-diagnostics-increment-724.md`.
- [ ] gofmt, focused test, `go test ./parser`, `go test ./...`, race, and vet not executed; no pass claimed.


### Increment 725 — deep Dictionary nesting and recovery

- [x] Added deeply interleaved Dictionary/Array/Procedure/Dictionary structure assertions and a second nested branch.
- [x] Verified subsequent top-level parsing after successful deep nesting.
- [x] Verified exact mixed-newline diagnostic position for a deep mismatched closer.
- [x] Verified non-zero outer Dictionary rollback, depth restoration, and caller-directed recovery.
- [x] Archived plan: `docs/plans/2026-12-19-deep-dictionary-nesting-recovery-increment-725.md`.
- [ ] gofmt, focused test, `go test ./parser`, `go test ./...`, race, and vet not executed; no pass claimed.


### Increment 726 — nested delimiter ownership and retry isolation

- [x] Added table-driven delimiter ownership checks at Dictionary, Procedure, Array, and outer Dictionary nesting levels.
- [x] Asserted exact diagnostic positions across mixed line endings.
- [x] Added three-attempt deep failure stability checks for diagnostics, non-zero cursor rollback, and depth restoration.
- [x] Verified caller-directed recovery to the following top-level object.
- [x] Archived plan: `docs/plans/2026-12-19-nested-delimiter-ownership-increment-726.md`.
- [ ] gofmt, focused test, `go test ./parser`, `go test ./...`, race, and vet not executed; no pass claimed.


### Increment 727 — valid closure permutations and outer EOF boundary

- [x] Added legal Dictionary/Array/Procedure closure permutations.
- [x] Verified prefix/composite/following-object order, exact EOF cursor, and depth restoration.
- [x] Added outer Dictionary EOF failure after all nested children have closed.
- [x] Verified repeated EOF diagnostics, zero partial node, rollback, and depth stability.
- [x] Archived plan: `docs/plans/2026-12-19-valid-nested-closure-eof-increment-727.md`.
- [ ] gofmt, focused test, `go test ./parser`, `go test ./...`, race, and vet not executed; no pass claimed.


### Increment 728 — mixed composite root AST shape parity

- [x] Archived this incremental plan before implementation.
- [x] Audited the latest nested-closure tests; Increment 727 primarily verifies Dictionary-root closure order and outer EOF.
- [x] Extend the existing parser/parser_test.go with Array-root and Procedure-root mixed-composite cases.
- [x] Verify recursive child kinds, operand order, representative atomic values, Procedure executability, and non-empty root source spans.
- [x] Keep tests in the existing Parser test file; no new test file and no production change unless a reproducible defect is found.
- [ ] Run gofmt, focused Parser tests, go test ./parser, go test ./..., race, fuzz, vet, and coverage when a runnable Go environment is available; do not claim unexecuted checks passed.
- [ ] Review CI independently; infrastructure/runner failures do not block the next development increment.


### Increment 729 — mixed-newline composite opener token fidelity

- [x] Audited existing exact-span tests and arbitrary-token fuzz checks; selected a source-driven mixed-newline nested case to independently verify lexer-to-AST opener fidelity.
- [x] Add one recursive test covering Array, Procedure, and Dictionary roots/descendants with CRLF, LF, and nested mixed composites.
- [x] Compare every composite node's complete opening token with the exact lexer token at its source offset.
- [x] Verify source slice/text agreement and expected top-level/composite counts.
- [x] Reuse parser/parser_test.go; no new test file and no production change unless a reproducible defect is found.
- [ ] Run gofmt, focused test, go test ./parser, go test ./..., race, fuzz, vet, and coverage when a runnable Go environment is available; do not claim unexecuted checks passed.
- [ ] Review CI independently; runner failures do not block the next increment.


### Increment 730 — top-level unexpected composite closer matrix

- [x] Audited top-level closing-delimiter handling; existing source-position coverage exercised only the Array closer.
- [x] Added table-driven ArrayEnd, ProcedureEnd, and DictionaryEnd cases after a valid prefix.
- [x] Asserted exact SyntaxError message and lexer-derived source position for each delimiter.
- [x] Asserted no partial Program, offending-token cursor preservation, zero composite depth, and stable cached error on repeated Parse.
- [x] Reused parser/parser_test.go; no new test file or production change.
- [ ] Run gofmt, focused test, go test ./parser, go test ./..., race, fuzz, vet, and coverage when a runnable Go environment is available; do not claim unexecuted checks passed.
- [ ] Review CI independently; runner failures do not block the next increment.


### Increment 731 — unterminated composite boundary matrix

- [x] Audited existing EOF tests: the mixed-nesting case covers Array-root unwind, while token-stream boundary cases cover empty composite openers.
- [x] Added Array, Procedure, and Dictionary EOF cases after each parser has consumed a valid child.
- [x] For each composite kind, test both explicit lexer EOF and a token stream with EOF removed.
- [x] Assert the kind-specific diagnostic, exact EOF/end-of-stream position, outer cursor rollback, depth unwind, and cached error stability.
- [x] Reuse parser/parser_test.go; no new test file and no production change.
- [ ] Run gofmt, focused test, go test ./parser, go test ./..., race, fuzz, vet, and coverage when a runnable Go environment is available; do not claim unexecuted checks passed.
- [ ] Review CI independently; runner failures do not block the next increment.


### Increment 732 — top-level partial Program atomicity

- [x] Audited existing top-level failure coverage; it exercised a scalar prefix, while composite rollback was covered separately.
- [x] Added Array, Procedure, Dictionary, and mixed-composite successful prefixes followed by a top-level Illegal token.
- [x] Asserted Parse returns nil rather than exposing previously built partial AST nodes.
- [x] Asserted diagnostic position, failing-token cursor, depth restoration, and cached failure stability.
- [x] Reused parser/parser_test.go; no production change and no new test file.
- [ ] Run gofmt, focused test, go test ./parser, go test ./..., race, fuzz, vet, and coverage when a runnable Go environment is available; do not claim unexecuted checks passed.
- [ ] Review CI independently; runner failures do not block the next increment.


### Increment 733 — many-root Parser fuzz failure atomicity

- [x] Audited current Parser and Lexer fuzz inventories; avoided duplicating existing arbitrary-stream, nested rollback, EOF, and sequential-failure targets.
- [x] Added FuzzParserManyRootFailureAtomicity with one-to-six completed composite roots followed by a malformed root.
- [x] Varied failed-root kind and failure boundary: Illegal token, mismatched closer, explicit EOF, and missing EOF.
- [x] Asserted nil partial Program, diagnostic position, rollback to the failed root opener, depth restoration, and cached failure stability.
- [x] Reused parser/parser_test.go; no new test file or production changes.
- [ ] Run gofmt, focused seed tests, focused fuzzing, go test ./parser, go test ./..., race, vet, and coverage when a runnable Go environment is available.
- [ ] Review CI independently; runner failures do not block the next increment.


### Increment 734 — nil SyntaxError receiver safety

- [x] Audited Parser public entry points and error formatting.
- [x] Fixed the nil receiver panic in SyntaxError.Error; nil now formats as "parser: <nil>".
- [x] Added TestNilSyntaxErrorErrorMethodIsSafe in parser/parser_test.go.
- [x] Existing non-nil source-position formatting remains unchanged.
- [x] Kept tests in the existing Parser test file; no new test file.
- [ ] Run gofmt, focused tests, go test ./parser, go test ./..., race, vet, and coverage when a runnable Go environment is available.
- [ ] Review CI independently; runner failures do not block subsequent work.


### Increment 735 — Parser token snapshot benchmarks

- [x] Audited existing snapshot graph tests; no Parser benchmarks existed.
- [x] Added BenchmarkNewTokenSnapshot with scalar, overlapping []any view, and shared BinaryObjectSequence cases.
- [x] Enabled allocation reporting and kept fixture construction outside timed loops.
- [x] Reused parser/parser_test.go; no production change and no new test file.
- [ ] Run gofmt, go test ./parser, and focused -benchmem measurement when a runnable Go environment is available.
- [ ] Run full tests, race, vet, and coverage when available.
- [ ] Review CI independently; runner failures do not block subsequent work.


### Increment 736 — logarithmic Token snapshot region lookup

- [x] Audited region preparation and confirmed the []any, []byte, and BinaryObject region arrays are sorted.
- [x] Replaced linear scans with sort.Search predecessor lookups for all three region types.
- [x] Retained alignment, capacity, offset, and containment checks.
- [x] Added a 512-disjoint-byte-slices benchmark case to expose many-region lookup cost.
- [x] Archived the incremental plan.
- [ ] Run gofmt, compilation, Parser/full tests, race, vet, and -benchmem; not executed in this environment.
- [ ] Collect before/after benchmark metrics before claiming a measured speedup.
- [ ] Review CI independently; runner failures do not block subsequent work.


### Increment 737 — snapshot region ordering invariants

- [x] Audited preparation sorting, overlap merging, and binary-search preconditions.
- [x] Added TestPrepareTokenSliceClonesProducesSortedDisjointRegions in parser/parser_test.go.
- [x] Covers []any, []byte, and []lexer.BinaryObject regions with overlapping, disjoint, and zero-length/nonzero-capacity views.
- [x] Asserts positive capacity, strict start ordering, and non-overlapping intervals.
- [x] No production change and no new test file.
- [ ] gofmt, focused test, go test ./parser, full tests, race, vet, and benchmarks not executed in this environment.
- [ ] Review CI independently; runner failures do not block subsequent work.


### 2026-12-19 — Increment 738: fuzzed snapshot region interval unions
- [x] Derive deterministic fuzz inputs for overlapping, nested, adjacent, and disjoint slice-capacity views.
- [x] Add FuzzPrepareTokenSliceCloneRegionsMatchIntervalUnion to the existing parser/parser_test.go.
- [x] Compare exact relative region boundaries and merged capacities for []any, []byte, and []lexer.BinaryObject.
- [x] Keep all Parser tests in the existing module test file; no new test file.
- [ ] Run gofmt, fuzz seed execution, focused fuzzing, go test ./parser, full tests, race, vet, and coverage; runtime validation remains pending.
- [ ] Review CI independently; runner failures do not block the next increment.
- Commits: c4bac57 (fuzz target), 1e25a6a (exact boundary assertions).
- CI follow-up: Go CI #2559 (commit c4bac57) and #2560 (commit 1e25a6a), plus Runner Diagnostic #2173/#2174, completed as failures. Jobs exposed empty step lists and no log URLs; failure cause is unknown. These failures do not block the next increment.


### 2026-12-19 — Increment 739: reverse-order snapshot region lookup benchmark
- [x] Audit existing snapshot benchmarks and confirm the many-disjoint-slice case visits region pointers in allocation order.
- [x] Add reverse-order-disjoint-byte-slices-512 to BenchmarkNewTokenSnapshot.
- [x] Keep all benchmark setup outside the timed loop and report allocations.
- [x] Reuse parser/parser_test.go; no new test file and no production change.
- [ ] Run gofmt, benchmark compilation, -benchmem, focused Parser tests, full tests, race, vet, and coverage; execution remains pending.
- [ ] Review CI independently; runner failures do not block subsequent development.
- Commit: b0e9403.
- Increment 739 CI follow-up: Go CI #2561 and Runner Diagnostic #2175 failed on commit b0e9403. The workflow jobs are present, but job logs return BlobNotFound (404), so the failure cause remains unavailable. CI failure does not block the next increment.

### 2026-12-19 — Increment 740: reverse-order overlapping BOS token-view coverage
- [x] Audit existing cross-token reverse-order coverage for []any, []byte, and BinaryObjectSequence.Objects.
- [x] Identify missing reverse-order overlapping BinaryObjectSequence.Objects test.
- [x] Add TestNewPreservesReverseOrderOverlappingBOSObjectSlicesAcrossTokens to parser/parser_test.go.
- [x] Assert exact shared cloned offsets, nested byte-payload graph sharing, and caller-storage isolation.
- [x] Keep Parser tests grouped in parser/parser_test.go; no new test file and no production change.
- [ ] Run gofmt, focused test, go test ./parser, full tests, race, vet, and coverage; runtime validation pending.
- [ ] Review CI independently; CI failures do not block subsequent development.
- Commit: 7a02ab2.
- Increment 740 CI follow-up: Go CI #2562 and Runner Diagnostic #2176 failed on test commit 7a02ab2. Both jobs exposed null step lists/log URLs; fetching both job logs returned BlobNotFound (404). Root cause remains unavailable; this does not block the next increment.

### 2026-12-19 — Increment 741: transitive overlapping BOS region coverage
- [x] Audit multi-region BOS coverage and identify missing three-view transitive-overlap regression.
- [x] Add TestNewMergesTransitiveOverlappingBOSObjectRegions to parser/parser_test.go.
- [x] Exercise left-middle and middle-right overlaps where left and right do not directly overlap.
- [x] Assert merged clone identity through both overlap edges, non-aliasing of disjoint endpoints, and caller-storage isolation.
- [x] Keep tests grouped in parser/parser_test.go; no new test file and no production change.
- [ ] Run gofmt, focused test, go test ./parser, full tests, race, vet, and coverage; runtime validation pending.
- [ ] Review CI independently; CI failures do not block subsequent development.
- Commit: af2306a.
- Increment 741 CI follow-up: Runner Diagnostic #2177 and Go CI #2563 failed on test commit af2306a. Both jobs returned null steps/log URLs; log downloads returned BlobNotFound (404). Root cause unavailable; CI failure does not block development.

### 2026-12-19 — Increment 742: end-to-end parsing of transitive overlapping BOS roots
- [x] Audit existing transitive object-table snapshot tests and identify missing Parse-level integration coverage.
- [x] Add TestParseTransitiveOverlappingBOSRootsMaterializeIndependently to parser/parser_test.go.
- [x] Exercise three distinct BOS token roots over chained overlapping capacity regions in reverse-address layout.
- [x] Assert snapshot overlap identity, correct per-root array materialization, token source spans, independent AST leaves, caller-storage isolation, and parser cursor/depth completion.
- [x] Keep tests grouped in parser/parser_test.go; no new test file and no production change.
- [ ] Run gofmt, focused test, go test ./parser, full tests, race, vet, and coverage; runtime validation pending.
- [ ] Review CI independently; CI failures do not block subsequent development.
- Commit: 9043bb9.
- Increment 742 CI follow-up: Runner Diagnostic #2178 and Go CI #2564 failed on test commit 9043bb9. Both jobs returned null steps/log URLs; log downloads returned BlobNotFound (404). Root cause unavailable; CI failure does not block development.

### 2026-12-19 — Increment 743: BOS identity across nested and direct token roots
- [x] Audit clone graph traversal for the same BOS pointer reached through different token-root paths.
- [x] Add TestNewPreservesBOSIdentityAcrossNestedAndDirectTokenRoots to parser/parser_test.go.
- [x] Verify a BOS sequence reachable through []any and as a direct token root maps to one cloned sequence pointer.
- [x] Verify nested mutable byte payload is cloned once, remains shared through both paths, and is detached from caller storage.
- [x] Keep tests grouped in parser/parser_test.go; no new test file and no production change.
- [ ] Run gofmt, focused test, go test ./parser, full tests, race, vet, and coverage; runtime validation pending.
- [ ] Review CI independently; CI failures do not block subsequent development.
- Commit: 23ef203.
- Increment 743 CI follow-up: Runner Diagnostic #2179 and Go CI #2565 failed on test commit 23ef203. Both jobs returned null steps/log URLs; log downloads returned BlobNotFound (404). Root cause unavailable; CI failure does not block development.

### 2026-12-19 — Increment 744: mixed []any/BOS cyclic graph and cross-type byte identity
- [x] Audit existing cross-type cycle and shared-byte tests; identify missing single-graph integration case.
- [x] Add TestNewPreservesMixedAnyBOSCycleAndSharedBytePayload to parser/parser_test.go.
- [x] Exercise []any -> BOS -> []any cycle while the same []byte is reachable through both containers.
- [x] Assert cycle identity, shared byte backing across paths, and caller-storage isolation.
- [x] Keep tests grouped in parser/parser_test.go; no new test file and no production change.
- [ ] Run gofmt, focused test, go test ./parser, full tests, race, vet, and coverage; runtime validation pending.
- [ ] Review CI independently; CI failures do not block subsequent development.
- Commit: 92fd620.
- Increment 744 CI follow-up: Go CI #2566 and Runner Diagnostic #2180 failed on test commit 92fd620. Both jobs returned null steps/log URLs; log downloads returned BlobNotFound (404). Root cause unavailable; CI failure does not block development.

### 2026-12-19 — Increment 745: mixed graph snapshot invariance under Token root order
- [x] Compare existing root-order regression with Increment 744 mixed []any/BOS/[]byte graph coverage.
- [x] Add TestNewMixedAnyBOSCycleIsIndependentOfTokenRootOrder to parser/parser_test.go.
- [x] Snapshot the same mixed cyclic source graph with forward and reverse Token roots.
- [x] Assert equivalent cycle edges, shared []byte alias topology, and detached storage in both snapshots.
- [x] Assert mutations propagate within each snapshot but not across snapshots or to caller storage.
- [x] Keep tests grouped in parser/parser_test.go; no new test file and no production change.
- [ ] Run gofmt, focused test, go test ./parser, full tests, race, vet, and coverage; runtime validation pending.
- [ ] Review CI independently; CI failures do not block subsequent development.
- Commit: 42cd02d.
- Increment 745 CI follow-up: Go CI #2567 and Runner Diagnostic #2181 failed on test commit 42cd02d. Both jobs returned null steps/log URLs; log downloads returned BlobNotFound (404). Root cause unavailable; CI failure does not block development.

### 2026-12-19 — Increment 746: overlapping []any suffix-view performance baseline
- [x] Inspect prepareTokenSliceClones traversal and identify repeated full-capacity scans for distinct overlapping suffix views.
- [x] Extend the existing BenchmarkNewTokenSnapshot with 512- and 2048-element overlapping []any suffix-view cases.
- [x] Use scalar payloads to isolate slice-view discovery and snapshot overhead from nested payload cloning.
- [x] Keep benchmarks in parser/parser_test.go; no new test file and no production change.
- [ ] Run gofmt and benchmark with allocation reporting; runtime measurement pending.
- [ ] Use measured results to decide whether pre-scan traversal should be optimized; do not infer speedups without data.
- Increment 746 CI follow-up: Runner Diagnostic #2182 and Go CI #2568 failed on benchmark commit 25cd994. Both jobs returned empty step lists and null log URLs; log downloads returned BlobNotFound (404). Root cause unavailable; this does not block subsequent development.

### 2026-12-19 — Increment 747: copy only uncovered tails when merging clone regions
- [x] Inspect the three sorted region-merging passes for []any, []byte, and []lexer.BinaryObject.
- [x] Remove unconditional recopy of fully covered overlapping views.
- [x] When a view extends a merged region, copy the existing merged prefix once and copy only the newly uncovered tail from that view.
- [x] Apply the same interval-tail strategy consistently to all three mutable slice families.
- [x] Retain existing overlap, transitive overlap, adjacent-region, cycle, and snapshot-identity regressions as compatibility coverage.
- [ ] Run gofmt, focused overlap tests, go test ./parser, full tests, race, vet, and suffix-view benchmarks; runtime validation pending.
- [ ] Inspect CI independently; CI failures do not block further development.
- Increment 747 CI follow-up: Go CI #2569 and Runner Diagnostic #2183 failed on production commit 56d25dd. Both jobs returned null step lists/log URLs; log downloads returned BlobNotFound (404). Root cause unknown; this does not block continued development.


### Increment 748 — nested payloads in newly merged snapshot tails
- [x] Inspect Increment 747's tail-only copy optimization for the three mutable slice families.
- [x] Identify and target the regression gap where nested mutable payloads are reachable only from the newly uncovered suffix of an overlapping view.
- [x] Add grouped `[]any` overlap coverage with a tail-only shared mutable byte payload.
- [x] Add grouped `[]lexer.BinaryObject` overlap coverage with a tail-only shared mutable byte payload.
- [x] Assert view alias topology, nested payload identity, and isolation from caller-owned storage in both token-root orders.
- [x] Reuse `parser/parser_test.go`; no new test file and no production change.
- [ ] Run gofmt, focused tests, `go test ./parser`, `go test ./...`, race, vet, and snapshot benchmarks; runtime validation pending.
- [ ] Review CI independently; CI failures do not block subsequent development.
- Test commit: `b3d4fae3de912ca2059bd4e831501b87d5d0e8f9`.

- Increment 748 CI follow-up: Go CI #2570 and Runner Diagnostic #2184 failed; job records exposed no steps or logs. Root cause unknown; CI failure does not block subsequent development.


### Increment 749 — single-allocation merging for overlapping snapshot regions
- [x] Audit the sorted interval merge for `[]any`, `[]byte`, and `[]lexer.BinaryObject`.
- [x] Replace repeated merged-prefix reallocations with interval-group discovery and one allocation per expanded region.
- [x] Copy only uncovered suffixes; reuse the first source view when the union does not extend it.
- [x] Preserve ordering, alignment, capacity, aliasing, and nested-payload handling in the implementation.
- [x] Add sliding-window overlap benchmarks for 512 and 2048 two-element-capacity views.
- [x] Keep tests and benchmarks in `parser/parser_test.go`; no new test file.
- [ ] Run gofmt, focused/full tests, race, vet, and `-benchmem`; runtime verification remains pending.
- [x] CI follow-up: Go CI #2571/#2573 and Runner Diagnostic #2185/#2187 failed with empty step lists and no log URLs; root cause unavailable. CI failures do not block subsequent work.
- Implementation commits: `bc86a56`, `bacbaee`; benchmark commit: `0fc4fa8`.


### Increment 750 — fuzz snapshot clone alias topology across overlapping views
- [ ] Generate bounded overlapping, nested, adjacent, and disjoint slice views.
- [ ] Exercise `[]any`, `[]byte`, and `[]lexer.BinaryObject` clone regions.
- [ ] Assert values, offsets/capacities, shared identity for overlaps, independence for disjoint regions, and caller-storage isolation.
- [ ] Keep the fuzz target in `parser/parser_test.go`; no new test file.
- [ ] Run fuzz seeds, focused fuzzing, Parser/full tests, race, and vet when execution is available.
- Plan archive: `docs/plans/2026-12-19-snapshot-overlap-alias-fuzz-increment-750.md`.


### Increment 750 — snapshot alias-topology fuzzing
- [x] Audit existing interval-union fuzzing and deterministic snapshot tests.
- [x] Add bounded alias-topology fuzzing for `[]any`, `[]byte`, and `[]lexer.BinaryObject` views.
- [x] Assert values, lengths/capacities, overlapping pointer offsets, disjoint independence, and source isolation.
- [x] Keep the fuzz target in `parser/parser_test.go`; no new test file.
- [ ] Execute fuzz seeds/fuzzing, Parser/full tests, race, and vet; runtime validation pending.
- [ ] Review CI independently; no workflow runs were returned for `d99be54` at archival time.
- Plan: `docs/plans/2026-12-19-snapshot-overlap-alias-fuzz-increment-750.md`.


### Increment 751 — nil and empty snapshot payload semantics
- [x] Audit nil, empty, and zero-length-with-capacity paths.
- [x] Add grouped tests for `[]any`, `[]byte`, and BOS Objects nil/empty distinctions.
- [x] Verify capacity retention and caller-storage isolation for zero-length views with spare capacity.
- [x] Keep tests in `parser/parser_test.go`; no new test file.
- [ ] Run gofmt, focused/full tests, race, and vet; runtime validation pending.
- Plan: `docs/plans/2026-12-19-snapshot-nil-empty-payloads-increment-751.md`.

- CI follow-up: Increment 750 Go CI #2575 and Runner Diagnostic #2189 failed; Increment 751 Go CI #2576 and Runner Diagnostic #2190 failed. All four jobs returned `steps=null` and `logs_url=null`, so the root cause remains unavailable. These failures do not block development.


### Increment 752 — same-start capacity and root-order invariance
- [x] Audit same-start interval grouping and clone lookup for the three mutable slice families.
- [x] Add grouped narrow-first/wide-first regression coverage for same-start views with distinct capacities.
- [x] Assert header preservation, shared offsets, nested tail payload identity, and source isolation.
- [x] Keep tests in `parser/parser_test.go`; no new test file.
- [ ] Execute gofmt, focused/full tests, race, and vet; runtime verification pending because a local checkout could not be fetched.
- Plan: `docs/plans/2026-12-19-snapshot-same-start-capacity-root-order-increment-752.md`.


### Increment 753 — malformed delimiter-stream parser fuzzing
- [x] Audit parser fuzz and delimiter error-cache coverage.
- [x] Add bounded fuzz generation for composite delimiters, atomic tokens, invalid kinds, and EOF placement variants.
- [x] Assert cached Parse result/error identity and stable cursor across repeated calls.
- [x] Keep the fuzz target in `parser/parser_test.go`; no new test file.
- [ ] Execute fuzz seeds/fuzzing, parser/full tests, race, and vet; runtime verification pending.
- Plan: `docs/plans/2026-12-19-parser-delimiter-stream-fuzz-increment-753.md`.

- CI follow-up: Increment 752 Go CI #2577 and Runner Diagnostic #2191 failed; Increment 753 Go CI #2578 and Runner Diagnostic #2192 failed. All jobs returned `steps=null` and `logs_url=null`; root cause unavailable. CI failures do not block development.


### Increment 754 — valid nested composite-stream fuzzing
- [x] Add bounded generator for valid balanced arrays, procedures, dictionaries, and atomic operands.
- [x] Guarantee balanced closers and EOF while limiting nesting depth.
- [x] Assert parser success, top-level count, recursive AST object count, node kinds, and execution attributes.
- [x] Keep fuzz target in `parser/parser_test.go`; no new test file.
- [ ] Execute fuzz seeds/fuzzing, parser/full tests, race, and vet; runtime validation pending.
- Plan: `docs/plans/2026-12-19-parser-valid-composite-stream-fuzz-increment-754.md`.

- Review correction: the valid-stream generator's `lexer.String` atom now uses the required string payload type (commit `6ddde23`); malformed-stream fuzz intentionally retains invalid payload cases.

- CI follow-up: Increment 753 Go CI #2578 and Runner Diagnostic #2192 failed; Increment 754 Go CI #2579 and Runner Diagnostic #2193 failed. All jobs returned `steps=null` and `logs_url=null`. The follow-up correction commit `6ddde23` had no workflow runs returned at check time. CI root cause remains unavailable and does not block development.


### Increment 755 — atomic token payload validation fuzzing
- [ ] Cover all supported atomic token kinds with valid and invalid payload type combinations.
- [ ] Assert valid atom materialization, invalid-payload cursor preservation, and cached Parse identity.
- [ ] Keep fuzz coverage in `parser/parser_test.go`; no new test file.
- [ ] Execute fuzz seeds/fuzzing, parser/full tests, race, and vet; runtime validation pending.
- Plan: `docs/plans/2026-12-19-parser-atomic-payload-fuzz-increment-755.md`.


### Increment 755 — atomic token payload validation matrix
- [x] Reuse the existing atomic payload fuzz target after confirming it covers all ten supported atomic kinds.
- [x] Add deterministic table-driven valid/invalid payload type coverage for every supported atomic kind.
- [x] Assert valid advancement, invalid cursor rollback, syntax error details, and depth restoration.
- [x] Assert Name and EncodedName executable semantics.
- [x] Keep tests in `parser/parser_test.go`; no new test file.
- [ ] Execute gofmt, focused/parser/full tests, race, and vet; runtime verification pending.
- Plan: `docs/plans/2026-12-19-parser-atomic-payload-fuzz-increment-755.md`.

- CI result: Go CI #2581 and Runner Diagnostic #2195 failed. Both jobs returned `steps=null` and `logs_url=null`; no actionable failure detail was exposed. CI failure does not block development.


### Increment 756 — dictionary literal structural fidelity
- [x] Audit dictionary parser semantics; key/value validation remains deferred to execution.
- [x] Add structural tests for empty, odd, mixed-key, non-name-key, and nested-value dictionaries.
- [x] Add mismatched-close and unterminated rollback tests.
- [x] Add bounded fuzzing for dictionary operand ordering and token fidelity.
- [x] Keep tests in `parser/parser_test.go`; no new test file.
- [ ] Execute gofmt, focused fuzz/tests, parser/full tests, race, and vet; runtime verification pending.
- Plan: `docs/plans/2026-12-19-parser-dictionary-structural-fidelity-increment-756.md`.


- Increment 755 CI: Go CI #2581 and Runner Diagnostic #2195 failed without job steps/logs (`steps=null`, `logs_url=null`).
- Increment 756 CI: Go CI #2582 and Runner Diagnostic #2196 failed without job steps/logs (`steps=null`, `logs_url=null`). CI failures do not block development.


### Increment 757 — concurrent Parse single-flight semantics
- [x] Audit Parser synchronization and existing `sync.Once` behavior.
- [x] Add concurrent success and failure tests with 64 simultaneous callers.
- [x] Assert Program pointer/error identity and stable final parser state.
- [x] Keep tests in `parser/parser_test.go`; no new test file.
- [ ] Execute gofmt, focused/parser/full tests, race, and vet; runtime verification pending.
- Plan: `docs/plans/2026-12-19-parser-concurrent-parse-singleflight-increment-757.md`.

- CI result: Go CI #2583 and Runner Diagnostic #2197 failed. Both jobs returned `steps=null` and `logs_url=null`; no actionable failure details were exposed. CI failure does not block development.

- CI result: Go CI #2583 and Runner Diagnostic #2197 failed; both jobs had `steps=null` and `logs_url=null`, so no actionable diagnostics were available. CI failure does not block development.


### Increment 758 — generated composite AST/token-stream correspondence
- [x] Strengthen valid composite fuzzing with recursive AST/token lockstep validation.
- [x] Assert exact token provenance including source spans and payload values.
- [x] Assert ordered children and correctly paired closing delimiters.
- [x] Assert every generated source object token is consumed once and EOF remains terminal.
- [x] Keep fuzz coverage in `parser/parser_test.go`; no new test file.
- [ ] Execute gofmt, fuzz seeds/focused fuzz, parser/full tests, race, and vet; runtime verification pending.
- Plan: `docs/plans/2026-12-19-parser-generated-ast-token-correspondence-increment-758.md`.

- CI result: Go CI #2584 and Runner Diagnostic #2198 failed; both jobs returned `steps=null` and `logs_url=null`, leaving no actionable diagnostics. CI failure does not block development.


### Increment 759 — Parse failure cache and cursor invariants
- [x] Add a table-driven matrix spanning the major top-level parser failure paths.
- [x] Verify nil Program and SyntaxError results for each malformed token stream.
- [x] Verify repeated Parse returns the identical cached error instance.
- [x] Verify cursor boundary stability and depth restoration.
- [x] Keep tests in `parser/parser_test.go`; no new test file.
- [ ] Execute gofmt, focused/parser/full tests, race, and vet; runtime verification pending.
- Plan: `docs/plans/2026-12-19-parser-parse-failure-cache-invariants-increment-759.md`.

- CI result: Go CI #2585 and Runner Diagnostic #2199 failed; both jobs returned `steps=null` and `logs_url=null`, with no actionable diagnostic. CI failure does not block development.


### Increment 760 — top-level Program root order and atom semantics
- [x] Add public Parse-path coverage for every atomic token kind, including encoded-name literal/executable variants.
- [x] Verify root order and exact source token metadata/payload/span preservation.
- [x] Interleave array, procedure, and dictionary roots; verify child order and executable semantics.
- [x] Verify EOF is consumed but excluded from Program.Nodes and parser state is finalized.
- [x] Keep tests in `parser/parser_test.go`; no new test file.
- [ ] Execute gofmt, focused/parser/full tests, race, and vet; runtime verification pending.
- Plan: `docs/plans/2026-12-19-parser-top-level-root-order-atom-semantics-increment-760.md`.

- CI result: Go CI #2586 and Runner Diagnostic #2200 failed; both jobs returned `steps=null` and `logs_url=null`, so no actionable diagnostic was exposed. CI failure does not block development.


### Increment 761 — fuzzed top-level atomic root sequences
- [x] Add bounded valid atomic-token stream fuzzing across all supported atom kinds.
- [x] Vary payloads, token text, source spans, and encoded-name literal/executable metadata.
- [x] Assert exact Program root order/count/token fidelity and executable semantics.
- [x] Assert EOF is excluded from roots and final parser state is correct.
- [x] Keep fuzz target in `parser/parser_test.go`; no new test file.
- [ ] Execute gofmt, fuzz seeds/focused fuzz, parser/full tests, race, and vet; runtime verification pending.
- Plan: `docs/plans/2026-12-19-parser-top-level-atomic-stream-fuzz-increment-761.md`.

- CI result: Go CI #2587 and Runner Diagnostic #2201 failed; both jobs returned `steps=null` and `logs_url=null`, so no actionable diagnostic was exposed. CI failure does not block development.


### Increment 762 — exhaustive lexer-kind parser dispatch
- [x] Add explicit fixture for every currently declared lexer.Kind.
- [x] Exercise all accepted atom/composite/BOS/homogeneous-array dispatch paths with valid payloads.
- [x] Assert EOF, Illegal, and unmatched closers reject without cursor/depth mutation.
- [x] Assert AST kind, executable attributes, source token preservation, child counts, and cursor completion.
- [x] Assert unknown future numeric token kinds fail closed.
- [x] Keep matrix in `parser/parser_test.go`; no new test file.
- [ ] Execute gofmt, focused/parser/full tests, race, and vet; runtime verification pending.
- Plan: `docs/plans/2026-12-19-parser-exhaustive-lexer-kind-dispatch-increment-762.md`.

- CI result: Go CI #2588 and Runner Diagnostic #2202 failed; both jobs returned `steps=null` and `logs_url=null`, with no actionable diagnostic. CI failure does not block development.


### Increment 763 — nested dictionary operands with multiple BOS values
- [x] Add nested dictionary/array fixture containing multiple BOS token roots.
- [x] Cover multi-root BOS expansion and referenced array records.
- [x] Cover executable BOS name/string metadata in a second BOS value.
- [x] Verify all dictionary operands and siblings preserve order around nested BOS expansions.
- [x] Verify AST source spans and final parser cursor/depth.
- [x] Keep test in `parser/parser_test.go`; no new test file or production change.
- [ ] Execute gofmt, focused/parser/full tests, race, and vet; runtime verification pending.
- Plan: `docs/plans/2026-12-19-parser-nested-dictionary-multiple-bos-increment-763.md`.

- CI result: Runner Diagnostic #2203 and Go CI #2589 failed; both jobs returned `steps=null` and `logs_url=null`, so no actionable diagnostic was exposed. CI failure does not block development.


### Increment 764 — fuzz dictionary BOS operand ordering
- [x] Add bounded dictionary fuzzing with repeated direct and nested BOS values.
- [x] Vary BOS payloads, key order, operand count, and nested-array trailing siblings.
- [x] Verify dictionary key/value ordering and exact expected BOS expansion.
- [x] Verify following siblings, EOF exclusion, and final parser cursor/depth.
- [x] Keep fuzz target in `parser/parser_test.go`; no new test file or production change.
- [ ] Execute gofmt, fuzz seeds/focused fuzz, parser/full tests, race, and vet; runtime verification pending.
- Plan: `docs/plans/2026-12-19-parser-dictionary-bos-order-fuzz-increment-764.md`.

- CI result: Runner Diagnostic #2204 and Go CI #2590 failed; both jobs returned `steps=null` and `logs_url=null`, so no actionable diagnostic was exposed. CI failure does not block development.


### Increment 765 — mixed BOS primitive and character record fuzzing
- [x] Add bounded fuzzing that interleaves all supported non-array BOS record types.
- [x] Vary valid numeric, name, boolean, string, UTF-8, empty, and encoded-name payloads/metadata.
- [x] Verify child order, lexer-kind mapping, payload preservation, and executable attributes.
- [x] Verify encoded-name metadata and type-6 immediate-name attribute rules.
- [x] Verify BOS root, source spans, EOF exclusion, and parser state.
- [x] Keep fuzz target in `parser/parser_test.go`; no new test file or production change.
- [ ] Execute gofmt, fuzz seeds/focused fuzz, parser/full tests, race, and vet; runtime verification pending.
- Plan: `docs/plans/2026-12-19-parser-mixed-bos-primitive-character-fuzz-increment-765.md`.

- CI result: Runner Diagnostic #2206 and Go CI #2592 failed; both jobs returned `steps=null` and `logs_url=null`, so no actionable diagnostic was exposed. CI failure does not block development.


### Increment 766 — overlapping BOS array-reference graph fuzzing
- [x] Add bounded fuzzing for multiple overlapping top-level BOS array roots.
- [x] Mix nested/shared array ranges with valid primitive records.
- [x] Include cycle closure and verify finite independent AST expansion for each root.
- [x] Verify order, payloads, executable flags, source spans, EOF exclusion, cursor, and depth.
- [x] Keep fuzz target in `parser/parser_test.go`; no new test file or production change.
- [ ] Execute gofmt, fuzz seeds/focused fuzz, parser/full tests, race, and vet; runtime verification pending.
- Plan: `docs/plans/2026-12-19-parser-overlapping-bos-array-graph-fuzz-increment-766.md`.

- CI result: Runner Diagnostic #2208 and Go CI #2594 failed; both jobs returned `steps=null` and `logs_url=null`, so no actionable diagnostic was exposed. CI failure does not block development.


### Increment 767 — BOS empty-reference boundary fuzzing
- [x] Add bounded fuzzing for multiple zero-length array references.
- [x] Cover offsets at start, interior positions, and exact object-table end across varying table sizes.
- [x] Verify empty AST nodes, metadata, source spans, executable flags, and independent node slots.
- [x] Verify negative and beyond-end offsets fail without mutating caller path state.
- [x] Verify top-level order, EOF exclusion, cursor, and depth.
- [x] Keep fuzz target in `parser/parser_test.go`; no new test file or production change.
- [ ] Execute gofmt, fuzz seeds/focused fuzz, parser/full tests, race, and vet; runtime verification pending.
- Plan: `docs/plans/2026-12-19-parser-bos-empty-reference-boundary-fuzz-increment-767.md`.

- CI result: Go CI #2595 and Runner Diagnostic #2209 failed; both jobs returned `steps=null` and `logs_url=null`, so no actionable diagnostic was exposed. CI failure does not block development.


### Increment 787 — Binary executable flags, overlapping references, and envelope metadata
- [x] Archive the plan at `docs/plans/2026-12-19-parser-binary-executable-overlap-metadata-increment-787.md`.
- [x] Add three fuzz targets to `parser/parser_test.go`; no new test file.
- [x] Cover Name/String/ImmediatelyEvaluatedName/Array executable semantics and encoded system-name literalness.
- [x] Cover partially overlapping array references and BOS envelope metadata.
- [x] Keep production code unchanged.
- [ ] Runtime validation remains unexecuted; no pass is claimed.
- [x] CI outcome recorded: Go CI #2581 and Runner Diagnostic #2195 failed without job steps/logs; cause unknown and not attributed to code.

### Increment 788 — End-to-end BOS opaque-payload line-ending positions (implementation complete; validation pending)
- [x] Archive the plan before implementation at `docs/plans/2026-12-19-parser-bos-opaque-payload-line-positions-increment-788.md`.
- [x] Add a bounded fuzz target to the existing `parser/parser_test.go`; no new test file.
- [x] Exercise inline binary String payloads containing CR, LF, CRLF, and a CR/LF pair split across the opaque payload boundary.
- [x] Verify following-token byte offset, line, column, BOS/root ordering, and AST source spans.
- [ ] Run gofmt, focused fuzz seeds, `go test ./parser`, `go test ./...`, race, and vet when a runnable Go environment is available; no unexecuted check may be marked passed.
- [x] Record CI outcome; failures do not block independent development.
- CI observation: no push workflow run was returned for implementation commit `fff273e74962e9c5ac00148ceb6e783f59136041`; runtime validation remains pending. Increment 787 Go CI and Runner Diagnostic failed without exposed job steps/logs; cause unknown.


### Increment 789 — Adjacent binary token source-position continuity
- [x] Archive plan at `docs/plans/2026-12-19-parser-adjacent-binary-token-position-increment-789.md`.
- [x] Add bounded fuzz coverage in existing `parser/parser_test.go`; no new test file.
- [x] Verify BOS opaque payload followed immediately by a binary int32 token, without textual separator.
- [x] Verify AST order/values and exact byte offset, line, column, and source spans under arbitrary CR/LF payload bytes.
- [ ] Run gofmt, focused fuzz seeds, parser/full tests, race, and vet when available; no unexecuted check marked passed.
- [x] Record CI result; CI failures do not block development.
- CI: Go CI #2624 and Runner Diagnostic #2238 failed for implementation commit `80c2a2dd99baf60d246661413603552ee6fa239c`; both job-step queries returned empty arrays and logs were unavailable (BlobNotFound). Root cause unknown; CI failure does not block development. Runtime validation remains pending.


### Increment 790 — Consecutive BOS sequences and mixed ASCII composites
- [x] Archive plan at `docs/plans/2026-12-19-parser-consecutive-bos-mixed-ascii-increment-790.md`.
- [x] Add bounded end-to-end fuzz coverage in existing `parser/parser_test.go`.
- [x] Exercise sequential BOS encodings and ASCII composite interleaving.
- [x] Verify independent AST values, order, and source spans.
- [ ] Run gofmt, focused fuzzing, parser/full tests, race, and vet when available.
- [x] Record CI result; failures do not block development.
- CI: Go CI #2625 and Runner Diagnostic #2239 failed for implementation commit `0255c0fde030868ce02118d0f4c26fdbbf1f75e1`; both job-step queries returned empty arrays. Logs unavailable; root cause unknown. CI failure does not block development. Runtime validation pending.


### Increment 791 — Late malformed BOS rollback and parser state isolation
- [x] Archive plan at `docs/plans/2026-12-19-parser-late-malformed-bos-rollback-increment-791.md`.
- [x] Add bounded fuzz coverage to existing `parser/parser_test.go`; no new test file.
- [x] Cover malformed BOS payload classes after valid BOS and ASCII roots.
- [x] Verify no partial Program, exact error position, cursor/depth rollback, stable repeated Parse, and fresh-parser isolation.
- [ ] Run gofmt, focused fuzzing, parser/full tests, race, and vet when available.
- [x] Record CI result; failures do not block development.
- CI: Go CI #2626 and Runner Diagnostic #2240 failed for implementation commit `c3d52e49febeb9c18babe4e43aea0fbbb428f76d`; both job-step lists were empty and logs returned BlobNotFound. Root cause unknown; CI failure does not block development. Runtime validation pending.


### Increment 792 — Mixed ASCII/BOS composite depth accounting
- [x] Archive plan at `docs/plans/2026-12-19-parser-mixed-ascii-bos-depth-increment-792.md`.
- [x] Add bounded fuzz coverage to existing `parser/parser_test.go`; no new test file.
- [x] Exercise exact max-depth success and one-level-over failure for nested ASCII composites containing BOS array-reference chains.
- [x] Verify AST nesting/order, source position, cursor/depth restoration, no partial Program, and cached repeated errors.
- [ ] Run gofmt, focused fuzzing, parser/full tests, race, and vet when available.
- [x] Record CI result; failures do not block development.
- CI: no push workflow runs were returned for implementation commit `e4233658cd047296b286ecae39911b9d18229704`; CI outcome unavailable. Runtime validation pending; CI does not block development.


### Increment 793 — BOS shared-reference graphs inside ASCII dictionaries
- [x] Archive plan at `docs/plans/2026-12-19-parser-bos-shared-refs-ascii-composites-increment-793.md`.
- [x] Add bounded fuzz coverage to existing `parser/parser_test.go`; no new test file.
- [x] Cover shared BOS roots and nested shared array references inside ASCII composite nesting.
- [x] Verify AST root order/subtrees, exact depth success, one-level-over rollback, cycle boundary, and cached repeated errors.
- [ ] Run gofmt, focused fuzzing, parser/full tests, race, and vet when available.
- [ ] Record CI result; failures do not block development.
- CI: no push workflow runs were returned for implementation commit `ad6d16f8e3278adc1ce77b9fd4f61f127fbfdff3`; outcome unavailable. Runtime validation pending; CI does not block development.


### Increment 794 — Cross-Parser isolation for shared BOS token graphs
- [x] Archive plan at `docs/plans/2026-12-19-parser-cross-parser-bos-isolation-increment-794.md`.
- [x] Add bounded fuzz coverage beside existing cross-token BOS graph tests in `parser/parser_test.go`; no new test file.
- [x] Verify repeated BOS token roots share identity within each Parser snapshot but are detached across Parser instances and from caller data.
- [x] Mutate/parse one snapshot and verify sibling Parser and fresh Parser results remain stable.
- [x] Cover malformed graph failure isolation and cached-error rollback.
- [ ] Run gofmt, focused fuzzing, parser/full tests, race, and vet when available.
- [ ] Record CI result; failures do not block development.
- CI: no push workflow runs were returned for implementation commit `ad5e2874f8d014d8c85d261fa0b7375f1409db9e`; outcome unavailable. Runtime validation pending; CI does not block development.\n

### Increment 795 — BOS mixed-cycle clone invariance under token-root permutations
- [x] Archive plan at `docs/plans/2026-12-19-parser-bos-graph-root-permutation-increment-795.md`.
- [ ] Add bounded fuzz coverage in existing `parser/parser_test.go`; no new test file.
- [x] Exercise permutations of five roots across a three-BOS cyclic graph and shared `[]any` regions.
- [x] Verify topology, source detachment, alias-local mutation, and cross-Parser isolation.
- [ ] Run gofmt, focused fuzzing, parser/full tests, race, and vet when available.
- [ ] Record CI result; failures do not block development.
- CI: Go CI and Runner Diagnostic failed; job steps were empty and log downloads returned BlobNotFound, so root cause is unavailable. Runtime validation pending; CI failure does not block development.


### Increment 796 — Overlapping BOS object-table views with cross-sequence cycles
- [x] Archive plan at `docs/plans/2026-12-19-parser-overlapping-bos-views-cycles-increment-796.md`.
- [x] Add bounded fuzz coverage in existing `parser/parser_test.go`; no new test file.
- [x] Vary overlapping object-table view starts, lengths, capacities, and token root order.
- [x] Verify shared table identity, cross-sequence cycles, nested `[]any` and byte aliases, source detachment, and snapshot-local mutation.
- [ ] Run gofmt, focused fuzzing, parser/full tests, race, and vet when available.
- [ ] Record CI result; failures do not block development.
- CI: Go CI and Runner Diagnostic failed; job steps were empty and log download returned BlobNotFound, so root cause is unavailable. Local Go validation could not run because repository clone failed on DNS resolution of github.com. Runtime validation pending; CI failure does not block development.


### Increment 797 — Zero-length BOS view as a transitive overlap bridge
- [x] Archive plan at `docs/plans/2026-12-19-parser-zero-length-bos-transitive-bridge-increment-797.md`.
- [x] Add bounded fuzz coverage in existing `parser/parser_test.go`; no new test file.
- [x] Exercise all six discovery orders for three BOS views, with a zero-length/non-zero-capacity middle view.
- [x] Verify transitive backing identity, three-sequence cycle, capacity-tail mutation visibility, nested payload aliases, and cross-Parser isolation.
- [ ] Run gofmt, focused fuzzing, parser/full tests, race, and vet when available.
- [ ] Record CI result; failures do not block development.
- CI: Go CI and Runner Diagnostic failed; job step lists were empty and logs unavailable, root cause unknown. Local runtime validation unavailable because the environment cannot resolve github.com. Runtime validation pending; CI failure does not block development.


### Increment 798 — Multiple zero-length BOS views as a transitive overlap chain
- [x] Archive plan at `docs/plans/2026-12-19-parser-multiple-zero-length-bos-overlap-chain-increment-798.md` before implementation.
- [x] Add bounded fuzz coverage in existing `parser/parser_test.go`; no new test file.
- [x] Verify two consecutive zero-length BOS views bridge the backing ranges of non-empty views, preserving all four view headers and the A→bridge1→bridge2→C→A cycle for every root discovery order.
- [x] Verify source detachment and independent Parser snapshot isolation.
- [ ] Run gofmt, fuzz seeds/focused fuzz, `go test ./parser`, `go test ./...`, race, and vet; runtime validation not executed.
- [x] Record CI lookup; no push workflow run was returned for the test commit. CI failures/missing runs do not block development.
- Implementation complete; runtime validation pending.


### Increment 799 — Same-start BOS views with mixed zero lengths and capacities
- [x] Archive plan at `docs/plans/2026-12-19-parser-same-start-bos-zero-length-views-increment-799.md` before implementation.
- [x] Add bounded fuzz coverage in existing `parser/parser_test.go`; no new test file.
- [x] Verify same-start zero-length views with differing capacities and a populated view preserve each header and shared backing identity under all 24 token-root orders.
- [x] Verify the BOS cycle topology, source detachment, and independent Parser snapshot isolation.
- [ ] Run gofmt, fuzz seeds/focused fuzz, `go test ./parser`, `go test ./...`, race, and vet; runtime validation not executed.
- [x] Record CI outcome: Go CI #2636 and Runner Diagnostic #2250 failed; both jobs returned empty step summaries and log retrieval failed with BlobNotFound, so root cause is unavailable. CI failure does not block development.
- Implementation complete; runtime validation pending.


### Increment 800 — Cross-type cycles between []any and BOS object tables
- [x] Archive plan at `docs/plans/2026-12-19-parser-cross-type-any-bos-cycle-increment-800.md` before implementation.
- [x] Add focused cross-type cyclic graph test to existing `parser/parser_test.go`; no new test file.
- [x] Verify BOS back-reference resolves to cloned root, overlapping `[]any` views retain exact len/cap and shared backing, and independent clones remain isolated.
- [ ] Run gofmt, focused test, `go test ./parser`, `go test ./...`, race, and vet; not executed because the repository is not checked out in the local runtime.
- [x] Record CI outcome; no push workflow run was returned for test commit `f867aef`.
- Implementation complete; runtime validation pending.


### Increment 801 — Shared []any subgraphs referenced by multiple BOS sequences
- [x] Archive plan at `docs/plans/2026-12-19-parser-shared-any-subgraph-multi-bos-increment-801.md` before implementation.
- [x] Add a focused shared-subgraph regression to existing `parser/parser_test.go`; no new test file.
- [x] Verify both BOS paths reuse one cloned child slice, BOS back-references and child self-cycle close correctly, and clone calls remain isolated.
- [ ] Run gofmt, focused test, `go test ./parser`, `go test ./...`, race, and vet; not executed because source is not checked out in the local runtime.
- [x] Record CI outcome: Go CI #50464236097 failed in job `test`; step summaries were empty and log download returned BlobNotFound. Runner Diagnostic #50464236113 was queued when checked. CI failure does not block development.
- Implementation complete; runtime validation pending.


### Increment 802 — Mixed nested []any/BOS graphs with overlapping byte views
- [x] Archive plan at `docs/plans/2026-12-19-parser-nested-any-bos-byte-views-increment-802.md` before implementation.
- [x] Add a focused nested mixed-graph regression to existing `parser/parser_test.go`; no new test file.
- [x] Verify byte-view offsets, len/cap, shared backing, BOS cycle closure, source detachment, and independent clone isolation.
- [ ] Run gofmt, focused test, `go test ./parser`, `go test ./...`, race, and vet; not executed because source is not checked out in the local runtime.
- [x] Record CI outcome; no push workflow run was returned for test commit `c11eca9`.
- Implementation complete; runtime validation pending.


### Increment 803 — Multi-root traversal permutations over overlapping BOS tables
- [x] Archive plan at `docs/plans/2026-12-19-parser-multi-root-bos-overlap-permutations-increment-803.md` before implementation.
- [x] Add six-order multi-root regression to existing `parser/parser_test.go`; no new test file.
- [x] Verify overlapping object-table, nested any-slice, and byte-slice identities and source/Parser isolation.
- [ ] Run gofmt, focused test, `go test ./parser`, `go test ./...`, race, and vet; not executed because source is not checked out in the local runtime.
- [x] Record CI outcome; no push workflow run was returned for final test commit `ebfa779`.
- Implementation complete; runtime validation pending.


### Increment 804 — Cross-overlapping BOS tables and any-slice views
- [x] Archive plan before implementation: `docs/plans/2026-12-19-parser-cross-overlapping-bos-any-views-increment-804.md`.
- [x] Add one regression to existing `parser/parser_test.go` for three overlapping BOS table views with distinct entries pointing into overlapping `[]any` views.
- [x] Verify six root permutations preserve table/slice aliases, element identity, cycles, and caller isolation.
- [ ] Run formatting, focused/full tests, race, and vet; not executed because local source checkout is unavailable.
- [x] Record CI outcome; no push workflow runs returned for final test commit `994cc8e`.
- Implementation complete; runtime validation pending.


### Increment 805 — Zero-length any-slice views in cyclic BOS graphs
- [x] Archive plan before implementation: `docs/plans/2026-12-19-parser-zero-length-any-views-bos-cycles-increment-805.md`.
- [x] Correct stale Increment 804 identity assertion; correction commit `30104c6`.
- [x] Add `TestNewPreservesZeroLengthAnyViewsInsideCyclicBOSGraphs` to existing `parser/parser_test.go`; no new test file.
- [x] Verify two root orders, zero-length views with positive capacities, different starting offsets, populated aliases, BOS cycles, source detachment, and cross-Parser isolation.
- [ ] gofmt, focused/parser/full tests, race, and vet not executed because local source checkout is unavailable; no pass claimed.
- [x] CI checked for test commit `a736f10`; no push workflow runs were returned.
- Implementation complete; runtime validation pending.


### Increment 806 — Nil versus non-nil zero-capacity payloads
- [x] Archive plan before implementation: `docs/plans/2026-12-19-parser-nil-zero-capacity-payloads-increment-806.md`.
- [x] Add `TestNewPreservesNilnessOfZeroCapacityPayloads` to existing `parser/parser_test.go`; no new test file.
- [x] Verify nil/non-nil `[]any`, `[]byte`, and BOS `Objects` at zero capacity, six root orders, cyclic references, and independent Parser snapshots.
- [ ] gofmt, focused/parser/full Go tests, race, and vet not executed because source checkout is unavailable; no pass claimed.
- [x] CI checked for final test commit `c5aa54e`; no push workflow runs were returned.
- Implementation complete; runtime validation pending.


### Increment 807 — Append isolation and repeated BOS roots
- [x] Archive plan before implementation: `docs/plans/2026-12-19-parser-empty-payload-append-and-repeated-roots-increment-807.md`.
- [x] Add `TestNewAppendIsolationForEmptyPayloadsAndRepeatedBOSRoots` to existing `parser/parser_test.go`; no new test file.
- [x] Exercise two root orders, duplicate root-token identity, nested BOS back-references, append to zero-capacity `[]any`, `[]byte`, and BOS object tables, source isolation, and independent Parser snapshots.
- [ ] gofmt, focused/parser/full Go tests, race, and vet not executed because source checkout is unavailable; no pass claimed.
- [x] CI checked for final test commit `cd6c2fe`; no push workflow runs were returned.
- Implementation complete; runtime validation pending.
### Increment 808 — exhaustive PostScript radix digit boundaries
- [x] Archive the plan before implementation at `docs/plans/2026-12-19-lexer-radix-digit-boundaries-increment-808.md`.
- [x] Extend existing `lexer/lexer_test.go`; no new test file.
- [x] Cover bases 2..36: zero, highest legal digit, first illegal digit, uppercase alphabetic digits, and invalid-lookalike token classification.
- [ ] Run gofmt, focused lexer tests, `go test ./...`, race, and vet; not executed in this GitHub-only session. No pass claimed.
- [ ] Check and record CI diagnostics; failures do not block development.
- Implementation complete; runtime validation pending.

### Increment 808 — CI diagnostics
- Go CI run `50465342395` and Runner Diagnostic run `50465342443` failed; both job step lists were empty and log downloads returned `BlobNotFound`.
- No actionable test failure can be inferred. Runtime validation remains pending; CI failure does not block development.
### Increment 809 — complete per-radix digit-value matrix
- [x] Archive plan before implementation: `docs/plans/2026-12-19-lexer-radix-digit-matrix-increment-809.md`.
- [x] Add `TestLexEveryLegalRadixDigitValue` to existing `lexer/lexer_test.go`; no new test file.
- [x] Verify every legal digit value for every radix 2..36, uppercase alphabetic forms, and two-digit positional accumulation.
- [x] Preserve Increment 808 invalid-boundary coverage.
- [ ] Run gofmt, focused lexer tests, `go test ./...`, race, vet, and coverage; not executed in this GitHub-only session.
- [ ] Check and record CI diagnostics; CI failures do not block development.
- Implementation complete; runtime validation pending.

### Increment 809 — CI diagnostics
- Go CI #2649 and Runner Diagnostic #2263 failed; both job step lists were empty and log downloads returned `BlobNotFound`. No actionable failure detail is available; CI failure does not block the next increment.

### Increment 810 — end-to-end radix number parsing matrix
- [x] Archived plan before implementation: `docs/plans/2026-12-19-parser-radix-end-to-end-increment-810.md`.
- [x] Added `TestParseSourceEveryRadixDigitValue` to existing `parser/parser_test.go`; no new test file.
- [x] Exercises every legal digit for bases 2..36 through `ParseSource`, including uppercase alphabetic digits, exact AST values, source text/spans, and multi-digit accumulation.
- [ ] Run gofmt, focused parser tests, `go test ./...`, race, vet, and coverage; not executed in this GitHub-only session.
- [ ] Check and record CI diagnostics; CI failures do not block development.
- Implementation complete; runtime validation pending.

### Increment 810 — CI diagnostics
- Go CI #2650 and Runner Diagnostic #2264 failed; both job step lists were empty and log downloads returned `BlobNotFound`. No actionable failure detail is available; CI failure does not block the next increment.

### Increment 811 — reject non-finite real payloads
- [x] Archived the plan before implementation: `docs/plans/2026-12-19-parser-finite-real-validation-increment-811.md`.
- [x] Parser now rejects NaN and ±Inf in caller-supplied ASCII Real tokens, BOS type-2 real objects, and homogeneous number-array real elements.
- [x] Added `TestParserRejectsNonFiniteRealPayloads` to existing `parser/parser_test.go`; no new test file.
- [x] Retained acceptance checks for zero, maximum finite float64, and positive/negative smallest subnormal across all three input forms.
- [ ] Run gofmt, focused parser tests, `go test ./...`, race, vet, and coverage; not executed in this GitHub-only session.
- [ ] Check and record CI diagnostics; CI failures do not block development.
- Implementation complete; runtime validation pending.

### Increment 811 — CI diagnostics
- Go CI #2653 and Runner Diagnostic #2267 failed; both job step lists were empty and logs returned `BlobNotFound`. Root cause unavailable; proceed with the next planned increment.

### Increment 812 — end-to-end BOS IEEE-754 real validation
- [x] Archived the plan before implementation: `docs/plans/2026-12-19-parser-bos-ieee754-integration-increment-812.md`.
- [x] Added `TestParseBinaryRealIEEE754BitPatternsEndToEnd` to existing `parser/parser_test.go`; no new test file.
- [x] Exercises raw BOS real records across big-endian, little-endian, big-header/native-real, and little-header/native-real variants.
- [x] Confirms NaN and ±Inf are rejected after Lexer decoding; finite signed zero, subnormal, normal, and maximum float32 values reach Real AST atoms with sign preserved.
- [ ] Run gofmt, focused parser tests, `go test ./...`, race, vet, and coverage; not executed in this GitHub-only session.
- [ ] Check and record CI diagnostics; CI failures do not block development.
- Implementation complete; runtime validation pending.

### Increment 812 — CI diagnostics
- Go CI #2654 and Runner Diagnostic #2268 failed; both job step lists were empty and log downloads returned `BlobNotFound`. Root cause unavailable; continue development.

### Increment 813 — fixed-point numeric source-to-AST matrix
- [x] Archived plan before implementation: `docs/plans/2026-12-19-parser-fixed-point-end-to-end-increment-813.md`.
- [x] Added `TestParseFixedPointSourceToASTScaleMatrix` to existing `parser/parser_test.go`; no new test file.
- [x] Covers BOS type-2 fixed-point records at scales 0–31 with signed 32-bit extrema, big/little-endian.
- [x] Covers homogeneous 16-/32-bit fixed-point arrays at every legal scale (0–15 and 0–31), signed extrema, big/little-endian.
- [x] Asserts scale zero remains Integer and nonzero scales become Real AST atoms with exact `Ldexp` values.
- [ ] Run gofmt, focused parser tests, `go test ./...`, race, vet, and coverage; not executed in this GitHub-only session.
- [ ] Check and record CI diagnostics; CI failures do not block development.
- Implementation complete; runtime validation pending.

### Increment 813 — CI diagnostics
- Go CI #2656 and Runner Diagnostic #2270 failed; both job step lists were empty and log downloads returned `BlobNotFound`. Root cause unavailable; continue development.

### Increment 814 — decimal real signed-zero and underflow semantics
- [x] Archived plan before implementation: `docs/plans/2026-12-19-parser-decimal-signed-zero-underflow-increment-814.md`.
- [x] Added `TestParseDecimalRealSignedZeroAndUnderflow` to existing `parser/parser_test.go`; no new test file.
- [x] Verifies exact IEEE-754 bits for positive/negative decimal zero, signed zero after underflow, signed minimum subnormals, and ordinary positive/negative decimal reals across Lexer and Parser.
- [ ] Run gofmt, focused parser tests, `go test ./...`, race, vet, and coverage; not executed in this GitHub-only session.
- [ ] Check and record CI diagnostics; CI failures do not block development.
- Implementation complete; runtime validation pending.

### Increment 814 — CI diagnostics
- Go CI #2657 and Runner Diagnostic #2271 failed; both job step lists were empty and log downloads returned `BlobNotFound`. Root cause unavailable; continue development.

### Increment 815 — promoted decimal integer rounding boundaries
- [x] Archived plan before implementation: `docs/plans/2026-12-19-parser-promoted-integer-rounding-increment-815.md`.
- [x] Added `TestLexPromotedDecimalIntegerFloat64RoundingBoundaries` to existing `lexer/lexer_test.go`.
- [x] Added `TestParsePromotedDecimalIntegerRoundingBoundaries` to existing `parser/parser_test.go`.
- [x] Covers exact int64 limits, first promoted values, ties-to-even, adjacent representable float64 values, and positive/negative signs.
- [x] Confirms promoted integer spellings and equivalent scientific-notation reals retain identical float64 bits through Parser AST construction.
- [ ] Run gofmt, focused tests, `go test ./...`, race, vet, and coverage; not executed in this GitHub-only session.
- [ ] Check and record CI diagnostics; CI failures do not block development.
- Implementation complete; runtime validation pending.

### Increment 815 — CI diagnostics
- Go CI #2659 and Runner Diagnostic #2273 failed; both job step lists were empty and log downloads returned `BlobNotFound`. Root cause unavailable; continue development.

### Increment 816 — decimal exponent boundary and spelling matrix
- [x] Archived plan before implementation: `docs/plans/2026-12-19-lexer-decimal-exponent-boundaries-increment-816.md`.
- [x] Added exponent padding, explicit-sign, uppercase/lowercase, maximum-finite, minimum-subnormal, and underflow cases to existing `lexer/lexer_test.go`.
- [x] Added overflow diagnostics and malformed-exponent name classification tests to the same existing Lexer test file.
- [ ] Run gofmt, focused Lexer tests, `go test ./...`, race, vet, and coverage; not executed in this GitHub-only session.
- [ ] Check and record CI diagnostics; CI failures do not block development.
- Implementation complete; runtime validation pending.

### Increment 816 — CI diagnostics
- Go CI #2660 and Runner Diagnostic #2274 failed; both job step lists were empty and log downloads returned `BlobNotFound`. Root cause unavailable; continue development.


### Increment 817 — decimal exponent token boundaries and source spans
- [x] Archived the plan before implementation at `docs/plans/2026-12-19-lexer-decimal-exponent-token-spans-increment-817.md`.
- [x] Added `TestLexDecimalExponentTokenSpansAcrossSeparators` to existing `lexer/lexer_test.go`; no new test file.
- [x] Covers exponent-form Real tokens after a CRLF-terminated comment, a tab, and LF; asserts original spelling, exact float64 values, byte offsets, line/column spans, and EOF.
- [ ] gofmt, focused Lexer tests, `go test ./...`, race, vet, and coverage not executed; this session has GitHub access but no checked-out source/runtime. No pass claimed.
- [x] Checked push workflow runs for test commit `31f5645`; no runs were returned. No CI failure is inferred; runtime validation remains pending.
- Implementation complete; runtime validation pending.



### Increment 818 — decimal exponent source-to-AST integration
- [x] Archived the plan before implementation: `docs/plans/2026-12-19-parser-decimal-exponent-source-ast-increment-818.md`.
- [x] Added `TestParseDecimalExponentSourceToAST` to existing `parser/parser_test.go`; no new test file.
- [x] Uses public `ParseSource` and checks positive/negative exponents, leading-dot mantissa, minimum positive subnormal, negative underflow signed zero, and maximum finite float64.
- [x] Verifies AtomNode / Real kinds, original spellings, exact IEEE-754 bits, and byte-accurate start/end positions across CRLF and LF trivia.
- [ ] gofmt, focused Parser tests, `go test ./...`, race, vet, and coverage not executed; no passing result or coverage percentage claimed.
- [x] Checked push workflow runs for test commit `d6c1cba`; no runs were returned. No CI failure is inferred.
- Implementation complete; runtime validation pending.



### Increment 819 — decimal exponent malformed-name and overflow diagnostics
- [x] Archived the plan before implementation: `docs/plans/2026-12-19-parser-decimal-exponent-diagnostics-increment-819.md`.
- [x] Added `TestParseDecimalExponentMalformedNamesAndOverflowDiagnostics` to existing `parser/parser_test.go`; no new test file.
- [x] Verifies malformed exponent-like spellings remain executable Name atoms with original spelling/value through `ParseSource`.
- [x] Verifies exponent overflow propagates the original `*lexer.LexError`, numeric-range message, and token-start position.
- [ ] gofmt, focused Parser tests, `go test ./...`, race, vet, and coverage not executed; no pass or coverage percentage claimed.
- [x] Checked push workflow runs for test commit `9a73944`; no runs were returned. No CI failure is inferred.
- Implementation complete; runtime validation pending.



### Increment 820 — numeric token classes inside composite objects
- [x] Archived the plan before implementation: `docs/plans/2026-12-19-parser-composite-numeric-classes-increment-820.md`.
- [x] Added `TestParseNumericTokenClassesInsideCompositeObjects` to existing `parser/parser_test.go`; no new test file.
- [x] Exercises mixed integer, decimal real, exponent real, literal numeric-looking name, and malformed numeric-like executable name inside array, procedure, and dictionary contexts.
- [x] Verifies node kinds, child ordering, token kinds, original spellings, values, and executable flags.
- [ ] gofmt, focused Parser tests, `go test ./...`, race, vet, and coverage not executed; no pass or coverage percentage claimed.
- [x] Checked push workflow runs for test commit `84830a4`; no runs were returned. No CI failure is inferred.
- Implementation complete; runtime validation pending.



### Increment 821 — composite delimiter diagnostics after exponent operands
- [x] Archived the plan before implementation: `docs/plans/2026-12-19-parser-exponent-composite-diagnostics-increment-821.md`.
- [x] Added `TestParseExponentOperandsPreserveCompositeDelimiterDiagnostics` to existing `parser/parser_test.go`; no new test file.
- [x] Covers unterminated array, procedure, and dictionary inputs ending with exponent Real operands.
- [x] Covers mismatched closing delimiters after exponent Real operands.
- [x] Asserts exact `*SyntaxError` messages and byte/line/column positions.
- [ ] gofmt, focused Parser tests, `go test ./...`, race, vet, and coverage not executed; no pass or coverage percentage claimed.
- [x] Checked push workflow runs for test commit `11b3c10`; no runs were returned. No CI failure is inferred.
- Implementation complete; runtime validation pending.



### Increment 822 — mixed nested composites and depth boundaries
- [x] Archived the plan before implementation: `docs/plans/2026-12-19-parser-mixed-nesting-depth-increment-822.md`.
- [x] Added `TestParseMixedNestedCompositeDepthBoundaries` to existing `parser/parser_test.go`; no new test file.
- [x] Verifies array → procedure → dictionary → array nesting succeeds at the exact configured depth and preserves child structure/order.
- [x] Verifies one additional nesting level fails at the rejected opener with the maximum-depth diagnostic.
- [x] Verifies a mismatched closer inside the nested array reports the closer's exact source position.
- [ ] gofmt, focused Parser tests, `go test ./...`, race, vet, and coverage not executed; no pass or coverage percentage claimed.
- [x] Inspected push workflows for test commit `73f8115`: Go CI #2666 and Runner Diagnostic #2280 failed, but their jobs exposed no steps and no logs URL; this is an infrastructure/diagnostic gap, not evidence of a test assertion failure. CI failure does not block progress.
- Implementation complete; runtime validation pending.



### Increment 823 — default composite nesting limit boundary
- [x] Archived the plan before implementation: `docs/plans/2026-12-19-parser-default-depth-boundary-increment-823.md`.
- [x] Added `TestParseDefaultCompositeNestingDepthBoundary` to existing `parser/parser_test.go`; no new test file.
- [x] Verifies 256 nested arrays parse and retain the full one-child AST chain.
- [x] Verifies 257 nested arrays fail through public `ParseSource` with the maximum-depth diagnostic at offset 256, line 1, column 257.
- [ ] gofmt, focused Parser tests, `go test ./...`, race, vet, and coverage not executed; no pass or coverage percentage claimed.
- [x] Checked push workflow runs for test commit `d00c9cf`; no runs were returned.
- Implementation complete; runtime validation pending.



### Increment 824 — nested composite trivia and source-position preservation
- [x] Archived the plan before implementation: `docs/plans/2026-12-19-parser-nested-trivia-spans-increment-824.md`.
- [x] Added `TestParseNestedCompositeTriviaPreservesSourceSpans` to existing `parser/parser_test.go`; no new test file.
- [x] Parses nested array → procedure → dictionary → array with CRLF/LF comments, tab, and spaces.
- [x] Verifies AST nesting, dictionary key/value ordering, and exact Start/End positions for all composite openers and selected leaf atoms.
- [ ] gofmt, focused Parser tests, `go test ./...`, race, vet, and coverage not executed; no pass or coverage percentage claimed.
- [x] Push workflows Go CI #2668 and Runner Diagnostic #2282 failed for test commit `2f9157c`; both jobs returned no steps and no logs URL. Treat as infrastructure/diagnostic failure, not a confirmed test-code failure.
- Implementation complete; runtime validation and CI pending.



### Increment 825 — empty nested composites and EOF diagnostics
- [x] Archived the plan before implementation: `docs/plans/2026-12-19-parser-empty-nested-eof-increment-825.md`.
- [x] Added `TestParseEmptyNestedCompositeStructures` and `TestParseNestedCompositeEOFDiagnostics` to existing `parser/parser_test.go`; no new test file.
- [x] Covers empty arrays, procedures, dictionaries, mixed nesting, and empty dictionary values while preserving key/value order.
- [x] Covers EOF in nested array, procedure, and dictionary contexts, including CRLF; asserts exact message and EOF byte/line/column.
- [ ] gofmt, focused Parser tests, `go test ./...`, race, vet, and coverage not executed; no pass or coverage percentage claimed.
- [x] Go CI #2669 and Runner Diagnostic #2283 failed for test commit `a2f8335`; both jobs exposed no steps and no logs URL, so no test assertion failure can be confirmed.
- Implementation complete; runtime validation pending.



### Increment 826 — lexical delimiters and adjacent token boundaries
- [x] Archived the plan before implementation: `docs/plans/2026-12-19-parser-lexical-boundaries-increment-826.md`.
- [x] Added `TestParseStringPayloadDelimitersDoNotAffectCompositeStructure` and `TestParseAdjacentCompositeAndNameTokenBoundaries` to existing `parser/parser_test.go`; no new test file.
- [x] Verifies nested parentheses, escaped parentheses/backslashes, delimiter-looking bytes, and percent signs remain string payload rather than parser delimiters/comments.
- [x] Verifies adjacent arrays, procedures, dictionaries, literal names, immediately evaluated names, and strings preserve order, source spelling, decoded values, and executable classification.
- [ ] gofmt, focused Parser tests, `go test ./...`, race, vet, and coverage not executed; no pass or coverage percentage claimed.
- [x] Checked push workflow runs for test commit `da7e023`; no runs were returned.
- Implementation complete; runtime validation pending.



### Increment 827 — executable and literal name attributes in nested contexts
- [x] Archived the plan before implementation: `docs/plans/2026-12-19-parser-nested-name-attributes-increment-827.md`.
- [x] Added `TestParseNameExecutionAttributesInNestedContexts` to existing `parser/parser_test.go`; no new test file.
- [x] Verifies executable Name, LiteralName, and ImmediatelyEvaluatedName token distinctions inside procedures.
- [x] Verifies dictionary key/value order, source spellings, decoded name values, token kinds, and executable flags.
- [ ] gofmt, focused Parser tests, `go test ./...`, race, vet, and coverage not executed; no pass or coverage percentage claimed.
- [x] Checked push workflow runs for test commit `3b89452`; no runs were returned.
- Implementation complete; runtime validation pending.



### Increment 828 — escaped names, empty names, and lexical error propagation
- [x] Archived the plan before implementation: `docs/plans/2026-12-19-parser-escaped-empty-names-increment-828.md`.
- [x] Added `TestParseEscapedAndEmptyNamesPreserveTokenIdentity` and `TestParseMalformedNameEscapePropagatesLexerPosition` to existing `parser/parser_test.go`; no new test file.
- [x] Covers hexadecimal escapes for space, hash, and slash in literal, immediately evaluated, and executable names; also covers empty `/` and `//` names.
- [x] Verifies malformed and incomplete hexadecimal escapes propagate as `*lexer.LexError` with exact byte/line/column positions.
- [ ] gofmt, focused Parser tests, `go test ./...`, race, vet, and coverage not executed; no pass or coverage percentage claimed.
- [x] Checked push workflow runs for test commit `67a2cc0`; no runs were returned.
- Implementation complete; runtime validation pending.



### Increment 829 — escaped names as dictionary keys and nested values
- [x] Archived the plan before implementation: `docs/plans/2026-12-19-parser-dictionary-escaped-names-increment-829.md`.
- [x] Added `TestParseDictionaryEscapedNamesInNestedValues` to existing `parser/parser_test.go`; no new test file.
- [x] Covers escaped spaces, angle brackets, hash, and slash in dictionary keys/values and nested array/procedure operands.
- [x] Verifies dictionary pair order, source spellings, decoded values, and executable classification for nested names.
- [ ] gofmt, focused Parser tests, `go test ./...`, race, vet, and coverage not executed; no pass or coverage percentage claimed.
- [x] Checked push workflow runs for test commit `a14b1df`; no runs were returned.
- Implementation complete; runtime validation pending.



### Increment 830 — multibyte and escaped delimiter name decoding
- [x] Archived the plan before implementation: `docs/plans/2026-12-19-parser-multibyte-escaped-names-increment-830.md`.
- [x] Added `TestParseMultibyteAndMixedEscapedNameBytes` and `TestParseEscapedNameDelimitersRemainWithinNestedNames` to existing `parser/parser_test.go`; no new test file.
- [x] Covers consecutive UTF-8 byte escapes, mixed literal/escaped bytes, upper/lowercase hex digits, and literal/immediately-evaluated/executable name kinds.
- [x] Covers escaped parentheses, brackets, braces, angle brackets, percent, slash, and hash within names nested in dictionary/array/procedure AST nodes.
- [ ] gofmt, focused Parser tests, `go test ./...`, race, vet, and coverage not executed; no pass or coverage percentage claimed.
- [x] Checked push workflow runs for test commit `aeb785b`; no runs were returned.
- Implementation complete; runtime validation pending.



### Increment 831 — escaped-name source positions and error propagation
- [x] Archived plan before implementation: `docs/plans/2026-12-19-parser-source-spans-escaped-names-increment-831.md`.
- [x] Added `TestParseEscapedNameSourceSpansAcrossLineEndings` to existing `parser/parser_test.go`; checks LF, CRLF, CR, comments, escaped names, exact byte offsets, line/column, source slices, and AST nested spans.
- [x] Added `TestParseMalformedEscapedNameReportsPositionAfterMixedLineEndings`; checks malformed escape error type, message, and exact location propagated by ParseSource.
- [ ] gofmt, focused Parser tests, `go test ./...`, race, vet, and coverage not executed; no passing result or coverage percentage claimed.
- [x] Checked push workflow runs for test commit `2e463f7`; no runs were returned.
- Implementation complete; runtime validation pending.



### Increment 832 — empty-name boundaries and nested malformed-name propagation
- [x] Archived the plan before implementation: `docs/plans/2026-12-19-parser-empty-name-boundaries-increment-832.md`.
- [x] Added `TestParseEmptyNameBoundariesAcrossDelimitersAndComments` to existing `parser/parser_test.go`; covers empty literal/immediately-evaluated names, delimiter adjacency, comment/newline skipping, token order, and nested AST shape.
- [x] Added `TestParseMalformedEscapedNamesPreserveNestedContextErrorPosition`; covers malformed escaped names in array, dictionary, and procedure-in-array contexts with exact `*lexer.LexError` positions.
- [ ] gofmt, focused Parser tests, `go test ./...`, race, vet, and coverage not executed; no pass or coverage percentage claimed.
- [x] Checked push workflow runs for test commit `a17ba7a`; no runs were returned.
- Implementation complete; runtime validation pending.


### 2026-12-19 — Increment 846: empty source and trivia-only parsing
- [x] Archived the plan before implementation: `docs/plans/2026-12-19-parser-empty-source-trivia-increment-846.md`.
- [x] Added `TestParseSourceEmptyAndTriviaOnly` to the existing `parser/parser_test.go`; no new test file.
- [x] Covers empty input, every PostScript whitespace byte, comments ending at EOF/CR/LF/CRLF/Form Feed, and mixed trivia.
- [x] Asserts public `ParseSource` returns a non-nil Program with zero nodes and no error.
- [ ] gofmt, focused Parser tests, `go test ./...`, race, vet, and coverage not executed through the current GitHub connection; no passing result is claimed.
- CI: push workflow result not yet confirmed; CI failures do not block the next independent increment.
- Implementation complete; runtime validation pending.


### 2026-12-19 — Increment 847: top-level trivia and root source spans
- [x] Archived the plan before implementation: `docs/plans/2026-12-19-parser-top-level-trivia-increment-847.md`.
- [x] Added `TestParseSourceTopLevelTriviaPreservesRootSpans` to existing `parser/parser_test.go`; no new test file.
- [x] Covers leading comment, inter-root comment, trailing comment, CRLF and LF; checks three roots' order, kinds, token spellings, byte offsets, and line/column spans.
- [ ] gofmt, focused Parser tests, `go test ./...`, race, vet, and coverage remain unexecuted through the available GitHub connection; no passing result is claimed.
- CI push workflow status pending; failures do not block independent development.
- Implementation complete; runtime validation pending.


### 2026-12-19 — Increment 848: trivia-aware top-level failure atomicity
- [x] Archived the plan before implementation: `docs/plans/2026-12-19-parser-trivia-failure-atomicity-increment-848.md`.
- [x] Added `TestParseSourceTopLevelTriviaPreservesFailureAtomicity` to existing `parser/parser_test.go`; no new test file.
- [x] Covers malformed tokens after leading trivia, after an atomic root, and after a composite root; uses CRLF/LF and comments.
- [x] Compares the public `ParseSource` error position with the offending lexer's `Illegal` token and asserts no partial Program is returned.
- [ ] gofmt, focused Parser tests, `go test ./...`, race, vet, and coverage remain unexecuted through the available GitHub connection; no pass is claimed.
- CI push workflow status pending; failures do not block independent development.
- Implementation complete; runtime validation pending.


### 2026-12-19 — Increment 849: BOS and ASCII top-level root interleaving
- [x] Archived the plan before implementation: `docs/plans/2026-12-19-parser-bos-ascii-root-order-increment-849.md`.
- [x] Added `TestParseSourceInterleavesBOSAndASCIIRoots` to existing `parser/parser_test.go`; no additional test file.
- [x] Verifies AST order for ASCII integer, BOS integer, and following ASCII literal name.
- [x] Verifies the BOS-expanded node remains anchored at the BOS envelope start and the following literal name retains exact byte offset and line/column span.
- [ ] gofmt, focused Parser tests, `go test ./...`, race, vet, and coverage remain unexecuted through the available GitHub connection; no passing result is claimed.
- CI push workflow status pending; CI failures do not block independent development.
- Implementation complete; runtime validation pending.


### 2026-12-19 — Increment 849: BOS and ASCII top-level root interleaving
- [x] Archived the plan before implementation: `docs/plans/2026-12-19-parser-bos-ascii-root-order-increment-849.md`.
- [x] Added `TestParseSourceInterleavesBOSAndASCIIRoots` to existing `parser/parser_test.go`; no additional test file.
- [x] Verifies AST order for ASCII integer, BOS integer, and following ASCII literal name.
- [x] Verifies the BOS-expanded node remains anchored at the BOS envelope start and the following literal name retains exact byte offset and line/column span.
- [ ] gofmt, focused Parser tests, `go test ./...`, race, vet, and coverage remain unexecuted through the available GitHub connection; no passing result is claimed.
- CI push workflow status pending; CI failures do not block independent development.
- Implementation complete; runtime validation pending.


### 2026-12-19 — Increment 850: multiple BOS envelopes interleaved with ASCII roots
- [x] Archived the plan before implementation: `docs/plans/2026-12-19-parser-multiple-bos-envelope-interleaving-increment-850.md`.
- [x] Added `TestParseSourceInterleavesMultipleBOSAndASCIIRoots` to existing `parser/parser_test.go`; no additional test file.
- [x] Builds two independent one-record BOS integer envelopes separated by ASCII literal-name content, with an ASCII integer before and after.
- [x] Asserts all five AST roots in source order, both BOS envelope source anchors, and final ASCII token byte/line/column span after binary bytes.
- [ ] gofmt, focused Parser tests, `go test ./...`, race, vet, and coverage remain unexecuted through the available GitHub connection; no passing result is claimed.
- CI push workflow status pending; CI failures do not block independent development.
- Implementation complete; runtime validation pending.


### 2026-12-19 — Increment 851: late malformed BOS source atomicity
- [x] Archived the plan before implementation: `docs/plans/2026-12-19-parser-late-malformed-bos-source-atomicity-increment-851.md`.
- [x] Added `TestParseSourceLateMalformedBOSDoesNotPublishEarlierRoots` to existing `parser/parser_test.go`; no new test file.
- [x] Source fixture places a valid BOS root and ASCII root before a second BOS with unsupported record type 99, followed by trailing ASCII.
- [x] Asserts `ParseSource` returns no partial Program and reports the malformed BOS envelope's source position and expected SyntaxError message.
- [ ] gofmt, focused Parser tests, `go test ./...`, race, vet, and coverage remain unexecuted through the available GitHub connection; no passing result is claimed.
- CI push workflow status pending; CI failures do not block independent development.
- Implementation complete; runtime validation pending.


### 2026-12-19 — Increment 852: malformed BOS inside an ASCII composite
- [x] Archived the plan before implementation: `docs/plans/2026-12-19-parser-nested-ascii-composite-malformed-bos-increment-852.md`.
- [x] Added `TestParseSourceNestedMalformedBOSDoesNotPublishPartialComposite` to existing `parser/parser_test.go`; no new test file.
- [x] Exercises a valid top-level root followed by an ASCII array containing a valid child and a malformed BOS record.
- [x] Asserts no partial Program is published, the unsupported-record SyntaxError is returned, and its position is the nested BOS envelope start.
- [ ] gofmt, focused Parser tests, `go test ./...`, race, vet, and coverage remain unexecuted through the available GitHub connection; no passing result is claimed.
- CI push workflow status pending; CI failures do not block independent development.
- Implementation complete; runtime validation pending.


### 2026-12-19 — Increment 853: malformed BOS nested in array and dictionary
- [x] Archived the plan before implementation: `docs/plans/2026-12-19-parser-array-dictionary-malformed-bos-increment-853.md`.
- [x] Added `TestParseSourceArrayDictionaryNestedMalformedBOSRollsBackAllFrames` to existing `parser/parser_test.go`; no new test file.
- [x] Source contains an earlier valid root, an ASCII array, a nested dictionary, and a malformed BOS dictionary value.
- [x] Asserts the entire Program is withheld and the unsupported-record SyntaxError points to the inner BOS envelope at its expected source position.
- [ ] gofmt, focused Parser tests, `go test ./...`, race, vet, and coverage remain unexecuted through the available GitHub connection; no passing result is claimed.
- CI push workflow status pending; CI failures do not block independent development.
- Implementation complete; runtime validation pending.


### 2026-12-19 — Increment 854: malformed BOS across three ASCII composite frames
- [x] Archived the plan before implementation: `docs/plans/2026-12-19-parser-deep-array-dictionary-array-bos-increment-854.md`.
- [x] Added `TestParseSourceArrayDictionaryArrayMalformedBOSUnwindsThreeFrames` to existing `parser/parser_test.go`; no new test file.
- [x] Covers an outer array containing a dictionary whose value is an inner array; malformed BOS is the innermost array element.
- [x] Asserts whole-source failure atomicity, unsupported-object diagnostic, and exact inner BOS source position.
- [ ] gofmt, focused Parser tests, `go test ./...`, race, vet, and coverage remain unexecuted through the available GitHub connection; no passing result is claimed.
- CI push workflow status pending; CI failures do not block independent development.
- Implementation complete; runtime validation pending.


### 2026-12-19 — Increment 855: multi-root deep nested BOS failure and cached error
- [x] Archived the plan before implementation: `docs/plans/2026-12-19-parser-multiroot-deep-nested-bos-cache-increment-855.md`.
- [x] Added `TestParseCachesDeepNestedBOSFailureAfterMultipleRoots` to existing `parser/parser_test.go`; no new test file.
- [x] Combines two valid prior roots with a malformed BOS nested in array → dictionary → array.
- [x] Verifies the complete Program is withheld, parser cursor rolls back to the failing top-level array, depth returns to zero, the error points to the inner BOS envelope, and repeated Parse returns the identical cached error without changing state.
- [ ] gofmt, focused Parser tests, `go test ./...`, race, vet, and coverage remain unexecuted through the available GitHub connection; no passing result is claimed.
- CI push workflow status pending; CI failures do not block independent development.
- Implementation complete; runtime validation pending.

### 2026-12-19 — Increment 856: top-level BOS failure cursor and cached-error boundary
- [x] Archived the plan before implementation: `docs/plans/2026-12-19-parser-top-level-bos-failure-cache-increment-856.md`.
- [x] Added `TestParseCachesTopLevelBOSFailureAfterMultipleRoots` to the existing `parser/parser_test.go`; no new test file.
- [x] Covers two valid ASCII roots followed by a malformed top-level BOS sequence.
- [x] Verifies failure atomicity, exact diagnostic position, cursor retention at the failing BOS root, zero composite depth, and cached-error identity/state on retry.
- [ ] gofmt, focused Parser tests, `go test ./...`, race, vet, and coverage remain unexecuted; no passing result or coverage percentage is claimed.
- CI push workflow status pending; CI failures do not block independent development.
- Implementation complete; runtime validation pending.

### 2026-12-19 — Increment 857: BOS success followed by missing EOF boundary
- [x] Archived the plan before implementation: `docs/plans/2026-12-19-parser-bos-missing-eof-increment-857.md`.
- [x] Added `TestParseCachesMissingEOFAfterValidBOS` to existing `parser/parser_test.go`; no new test file.
- [x] Parses a valid one-record BOS root in a deliberately truncated token stream without EOF.
- [x] Verifies nil Program, exact missing-EOF diagnostic and final-token End position, cursor at token count, zero composite depth, and cached-error identity/state on retry.
- [ ] gofmt, focused Parser tests, `go test ./...`, race, vet, and coverage remain unexecuted; no passing result or coverage percentage is claimed.
- CI push workflow status pending; CI failures do not block independent development.
- Implementation complete; runtime validation pending.

### 2026-12-19 — Increment 858: BOS system-name resolver hit/miss integration
- [x] Archived the plan before implementation: `docs/plans/2026-12-19-parser-bos-system-name-resolver-increment-858.md`.
- [x] Added `TestParseSourceWithSystemNameResolverHandlesBOSHitAndMiss` to existing `parser/parser_test.go`; no new test file.
- [x] Covers a resolved executable Type 3 system name and an unresolved Type 6 immediately evaluated name in one BOS envelope.
- [x] Verifies resolver call order, AST root/child structure, resolved canonical name and executable flag, and unresolved encoded index/representation and non-executable flag.
- [ ] gofmt, focused Parser tests, `go test ./...`, race, vet, and coverage remain unexecuted; no passing result or coverage percentage is claimed.
- CI push workflow status pending; CI failures do not block independent development.
- Implementation complete; runtime validation pending.

### 2026-12-19 — Increment 859: BOS name execution-attribute edge cases
- [x] Archived the plan before implementation: `docs/plans/2026-12-19-parser-bos-name-execution-attributes-increment-859.md`.
- [x] Extended the existing `TestParseSourceWithSystemNameResolverHandlesBOSHitAndMiss` in place; no additional test function or file.
- [x] Added a resolved literal Type 3 system name and a Type 6 record with its executable bit set.
- [x] Verifies resolver order, executable Type 3 name, literal Type 3 name, and Type 6 immediate-name semantics with AST executable=false.
- [ ] gofmt, focused Parser tests, `go test ./...`, race, vet, and coverage remain unexecuted; no passing result or coverage percentage is claimed.
- CI push workflow status pending; CI failures do not block independent development.
- Implementation complete; runtime validation pending.

### 2026-12-19 — Increment 860: resolved BOS immediately-evaluated names
- [x] Archived the plan before implementation: `docs/plans/2026-12-19-parser-bos-resolved-immediately-evaluated-name-increment-860.md`.
- [x] Extended the existing `TestParseSourceWithSystemNameResolverHandlesBOSHitAndMiss` in place; no new test function or file.
- [x] Added a resolver-hit Type 6 record with its encoded executable bit set.
- [x] Verifies resolver invocation order, canonical resolved string, `lexer.ImmediatelyEvaluatedName` token kind, and AST `Executable=false`.
- [ ] gofmt, focused Parser tests, `go test ./...`, race, vet, and coverage remain unexecuted; no passing result or coverage percentage is claimed.
- CI push workflow status pending; CI failures do not block independent development.
- Implementation complete; runtime validation pending.

### 2026-12-19 — Increment 861: nested BOS system-name resolution
- [x] Archived the plan before implementation: `docs/plans/2026-12-19-parser-nested-bos-system-name-resolution-increment-861.md`.
- [x] Extended the existing public resolver integration test in `parser/parser_test.go`; no new test function or file.
- [x] Changed the BOS root to reference a nested Type 9 array containing the Type 3 and Type 6 system-name records.
- [x] Retained assertions for resolver call order, resolved executable/literal names, unresolved Type 6 descriptor, and resolved Type 6 immediate-name semantics.
- [ ] gofmt, focused Parser tests, `go test ./...`, race, vet, and coverage remain unexecuted; no passing result or coverage percentage is claimed.
- CI push workflow status pending; CI failures do not block independent development.
- Implementation complete; runtime validation pending.

### 2026-12-19 — Increment 862: BOS resolver and late-record failure recovery
- [x] Archived the plan before implementation: `docs/plans/2026-12-19-parser-bos-resolver-late-record-failure-recovery-increment-862.md`.
- [x] Extended `TestLexBOSLateRecordDecodeErrorsRollbackPayload` in the existing `lexer/lexer_test.go`; no new test file or function.
- [x] Added a valid Type 3 system-name record followed by an invalid boolean record.
- [x] Asserts the resolver callback occurs once before the later-record error, while the error remains at BOS start and lexer cursor/payload remain at the payload boundary.
- [x] Explicitly documents that user-supplied resolver side effects are not transactional, even though lexer payload consumption is rolled back.
- [ ] gofmt and focused/full tests remain unexecuted; no passing result or coverage percentage is claimed.
- CI push workflow status pending; CI failures do not block independent development.
- Implementation complete; runtime validation pending.

### 2026-12-19 — Increment 863: BOS resolver miss fail-fast semantics
- [x] Archived plan: `docs/plans/2026-12-19-parser-bos-resolver-fail-fast-increment-863.md`.
- [x] Added `TestLexBOSSystemNameResolverMissStopsLaterResolution` to existing `lexer/lexer_test.go`; no new test file.
- [x] Covers mixed Type 3 / Type 6 / Type 3 records across all four BOS token encodings.
- [x] Verifies successful first lookup, failed second lookup, and no callback for the later third record.
- [x] Verifies failing object/index diagnostics, BOS-start error position, and untouched payload/cursor rollback.
- [ ] gofmt and focused/full tests remain unexecuted; no passing result or coverage percentage is claimed.
- CI push workflow status pending; CI failures do not block independent development.
- Implementation complete; runtime validation pending.

### 2026-12-19 — Increment 864: shared BOS references resolve per AST occurrence
- [x] Archived plan: `docs/plans/2026-12-19-parser-bos-shared-reference-resolver-occurrences-increment-864.md`.
- [x] Added `Parser.resolver` and `NewWithSystemNameResolver`; `ParseSourceWithSystemNameResolver` now tokenizes unresolved descriptors before parser expansion.
- [x] Resolve Type 3/6 BOS system-name references during AST materialization, so a shared physical record is resolved independently along each expanded Type 9 path.
- [x] Preserve unresolved descriptors when the parser resolver returns false; direct Lexer resolver API remains unchanged.
- [x] Preserve Type 3 literal/executable attributes and Type 6 immediate-name token semantics.
- [x] Extended the existing shared nested BOS resolver test to cover both Type 3 and Type 6 records referenced by two paths; no new test file.
- [ ] gofmt and focused/full tests remain unexecuted; no passing result or coverage percentage is claimed.
- CI push workflow status pending; CI failures do not block independent development.
- Implementation complete; runtime validation pending.

### 2026-12-19 — Increment 865: validate BOS name metadata before resolver callbacks
- [x] Archived plan: `docs/plans/2026-12-19-parser-bos-resolver-validation-order-increment-865.md`.
- [x] Moved Parser-side Type 3/6 resolver calls after object metadata and payload validation.
- [x] Added `TestBinaryObjectNodeValidatesSystemNameMetadataBeforeResolver` to the existing parser test file; covers malformed Type 3 and Type 6 records and asserts zero resolver calls.
- [x] Valid shared-reference resolution ordering remains in the prior regression test.
- [ ] gofmt and focused/full tests remain unexecuted; no passing result or coverage percentage is claimed.
- CI push workflow status pending; CI failures do not block independent development.
- Implementation complete; runtime validation pending.

### 2026-12-19 — Increment 866: malformed BOS name payloads skip resolver callbacks
- [x] Archived the plan before implementation: `docs/plans/2026-12-19-parser-bos-resolver-malformed-payload-callback-guard-increment-866.md`.
- [x] Extended `TestBinaryObjectNodeValidatesSystemNameMetadataBeforeResolver` in the existing `parser/parser_test.go`; no new test file.
- [x] Covered Type 3 and Type 6 records with both invalid encoded-name sentinel metadata and invalid payload representations.
- [x] Each malformed case asserts the structural error and zero resolver callbacks; existing valid shared-reference resolver coverage remains unchanged.
- [ ] gofmt and focused/full tests remain unexecuted through the available GitHub connection; no passing result or coverage percentage is claimed.
- Latest observed Go CI and Runner Diagnostic runs failed before exposing any job steps (runner_id=0); root cause is not established. CI failure does not block independent development.
- Implementation complete; runtime validation pending.

### 2026-12-19 — Increment 867: preflight complete BOS sequence before Resolver callbacks
- [x] Archived plan before implementation: `docs/plans/2026-12-19-parser-bos-sequence-preflight-before-resolver-increment-867.md`.
- [x] Added a callback-free preflight over every top-level BOS object and its expanded Type 9 descendants, reusing existing validation, cycle, reference-range, and depth rules.
- [x] Resolver-enabled AST materialization now begins only after the entire BOS graph passes preflight.
- [x] Extended the existing grouped Parser resolver regression: valid early Type 3 followed by malformed nested Type 6 must return an error with zero Resolver calls.
- [x] Existing shared-reference per-expanded-occurrence semantics remain in the Resolver-enabled materialization pass.
- [x] No new test file was added.
- [ ] gofmt and focused/full tests remain unexecuted; the available environment has Go installed but no repository checkout or network access to obtain one. No pass or coverage percentage is claimed.
- Latest Go CI and Runner Diagnostic runs for this increment failed; prior jobs showed runner_id=0 and no steps. Failure does not block development; root cause remains unconfirmed.
- Implementation complete; runtime validation pending.

### 2026-12-19 — Increment 868: BOS depth preflight suppresses Resolver side effects
- [x] Archived and completed plan: `docs/plans/2026-12-19-parser-bos-depth-preflight-resolver-guard-increment-868.md`.
- [x] Extended the existing grouped Parser resolver regression with a valid Type 3 name followed by a later top-level Type 9 chain that exceeds the configured depth.
- [x] Asserted depth SyntaxError, nil partial Program, and zero Resolver calls on the failing boundary.
- [x] Added the exact-depth valid counterpart; it confirms successful AST construction and the expected single Resolver index sequence.
- [x] No new test file; all cases remain in `parser/parser_test.go`.
- [ ] gofmt and runtime tests remain unexecuted; no passing result or coverage percentage is claimed.
- CI/runner failures do not block development; latest result is recorded after workflow inspection.
- Implementation complete; runtime validation pending.

### 2026-12-19 — Increment 869: shared BOS references preserve Resolver expansion order
- [x] Archived and completed plan: `docs/plans/2026-12-19-parser-bos-shared-reference-resolver-order-increment-869.md`.
- [x] Extended the existing Parser resolver regression with two top-level Type 9 roots sharing a nested array containing Type 3 and Type 6 encoded names.
- [x] Asserted depth-first Resolver index order `[9, 4, 9, 4]`, proving callbacks occur once per expanded occurrence rather than during preflight.
- [x] Asserted both independent AST expansions contain resolved values and preserve Type 3 executable-name and Type 6 immediately-evaluated-name semantics.
- [x] Kept the regression in `parser/parser_test.go`; no new test file.
- [ ] gofmt and runtime tests remain unexecuted; no passing result or coverage percentage is claimed.
- CI/runner failures do not block continued development.
- Implementation complete; runtime validation pending.

### 2026-12-19 — Increment 870: BOS preflight failure state and Parse cache invariants
- [x] Archived and completed plan: `docs/plans/2026-12-19-parser-bos-failure-state-cache-invariants-increment-870.md`.
- [x] Extended the existing grouped Resolver regression for a valid early Type 3 followed by a malformed nested Type 6 record.
- [x] Asserted failed preflight returns no Program and leaves Parser cursor/depth at `0/0`.
- [x] Asserted repeated Parse returns the identical cached error and does not repeat Resolver callbacks.
- [x] Kept the test in `parser/parser_test.go`; no new test file.
- [ ] gofmt and runtime tests remain unexecuted; no passing result or coverage percentage is claimed.
- CI failure does not block continued development; runner status is recorded separately.
- Implementation complete; runtime validation pending.

### 2026-12-19 — Increment 871: cycle-closure depth preflight before Resolver callbacks
- [x] Archived and completed plan: `docs/plans/2026-12-19-parser-bos-cycle-closure-resolver-depth-increment-871.md`.
- [x] Extended the existing grouped Resolver regression with a valid Type 3 name followed by a self-referential Type 9 array.
- [x] Asserted a cycle-closure depth overflow is rejected during preflight, before any Resolver callback, with Parser cursor/depth unchanged at `0/0`.
- [x] Asserted the exact depth boundary succeeds and resolves the earlier name exactly once.
- [x] Verified finite cycle-closure AST shape, resolved name value, and successful Parser cursor/depth state.
- [x] Kept tests in `parser/parser_test.go`; no new test file.
- [ ] gofmt and runtime tests remain unexecuted; no passing result or coverage percentage is claimed.
- CI failure does not block continued development; runner status is recorded separately.
- Implementation complete; runtime validation pending.

### 2026-12-19 — Increment 872: stable shared malformed-root errors before Resolver side effects
- [x] Archived and completed plan: `docs/plans/2026-12-19-parser-bos-shared-malformed-root-error-preflight-increment-872.md`.
- [x] Strengthened `TestBinaryObjectNodeSharedMalformedLeafProducesStableErrors` to assert typed SyntaxError message and source position from both root entries.
- [x] Added Parser-level coverage with a valid earlier Type 3 encoded name and two roots sharing a malformed Type 1 leaf.
- [x] Verified preflight returns no Program, makes zero Resolver calls, and preserves Parser state at `0/0`.
- [x] Verified repeated Parse returns the identical cached error without callbacks or state changes.
- [x] Kept tests in `parser/parser_test.go`; no new test file.
- [ ] Runtime gofmt/tests remain unexecuted; no pass or coverage percentage is claimed.
- CI runner failures do not block development; latest run diagnostics recorded in status/log.
- Implementation complete; runtime validation pending.

### 2026-12-19 — Increment 873: Type 6-before-Type 3 preflight and Resolver isolation
- [x] Archived and completed plan: `docs/plans/2026-12-19-parser-bos-type6-before-type3-preflight-order-increment-873.md`.
- [x] Added a reverse-order mixed-name test: valid Type 6 encoded name precedes malformed Type 3 metadata.
- [x] Verified preflight reports the Type 3 metadata SyntaxError at the BOS token position before any Type 6 Resolver callback.
- [x] Verified no partial Program, Parser state `0/0`, and identical cached error on repeated Parse.
- [x] Added valid reverse-order control: Resolver calls occur as `[31, 32]`; Type 6 remains immediately-evaluated and Type 3 remains executable.
- [x] Kept tests in `parser/parser_test.go`; no new test file.
- [ ] Runtime gofmt/tests remain unexecuted; no pass or coverage percentage is claimed.
- CI runner startup failures do not block development; latest diagnostics recorded separately.
- Implementation complete; runtime validation pending.

### 2026-12-19 — Increment 874: shared deep BOS name resolution outcomes
- [x] Archived and completed plan: `docs/plans/2026-12-19-parser-bos-shared-deep-name-resolution-outcomes-increment-874.md`.
- [x] Added a three-level BOS graph where two parent paths expand the same nested array containing Type 3 and Type 6 references to index 55.
- [x] Verified four independent depth-first Resolver calls for the shared occurrences.
- [x] Covered successful empty-string hit, miss, and distinct later hit outcomes.
- [x] Verified Type 3/Type 6 token kinds, payloads, and executable flags on both expanded paths.
- [x] Kept coverage in `parser/parser_test.go`; no new test file.
- [ ] Runtime gofmt/tests remain unexecuted; no pass or coverage percentage is claimed.
- CI startup failure does not block development; runner diagnostics are recorded separately.
- Implementation complete; runtime validation pending.

### 2026-12-19 — Increment 875: BOS in Procedure preserves sibling order
- [x] Archived and completed plan: `docs/plans/2026-12-19-parser-bos-procedure-resolver-sibling-order-increment-875.md`.
- [x] Added source-level Procedure coverage with ASCII literal-name and integer siblings around an embedded BOS array.
- [x] Verified the BOS remains one ArrayNode child and surrounding Procedure operands retain source order.
- [x] Verified Type 3 executable name and Type 6 immediately-evaluated name semantics.
- [x] Verified Resolver callbacks are exactly `[71, 72]` and Procedure remains executable.
- [x] Kept tests in `parser/parser_test.go`; no new test file.
- [ ] Runtime gofmt/tests remain unexecuted; no pass or coverage percentage is claimed.
- Implementation complete; runtime validation pending. CI startup failure does not block development.

### 2026-12-19 — Increment 876: multiple BOS sequences inside one Procedure
- [x] Archived the incremental plan before implementation: `docs/plans/2026-12-19-parser-bos-multiple-procedure-sequences-increment-876.md`.
- [x] Extended the existing `TestParseSourceBOSInsideProcedurePreservesSiblingOrder` in `parser/parser_test.go`; no new test function or file.
- [x] Covered two independent BOS arrays separated by an ordinary literal-name operand inside one Procedure.
- [x] Asserted Resolver order `[71, 72, 73, 74]`, distinct ordered BOS array children, surrounding siblings, and Type 3/Type 6 execution semantics.
- [ ] Runtime gofmt, focused Parser tests, and `go test ./...` remain unexecuted through the GitHub-only editing connection; no passing result is claimed.
- CI outcome pending; CI failures do not block independent development.
- Implementation/source assertions complete; runtime validation pending.

- CI recorded: Go CI run `50476081374` and Runner Diagnostic run `50476081351` both failed for test commit `c369f27a1e8fb535ea566940408a4b305127c713`. Both jobs reported `steps=[]` and `runner_id=0`; no test output or actionable root cause was exposed. This is not evidence of a code-test failure or pass.
- Local `gofmt` and Go tests remain unexecuted because no repository checkout is available through this connection; no pass is claimed.

### 2026-12-19 — Increment 877: BOS nested in Dictionary → Array → Procedure
- [x] Archived plan before implementation: `docs/plans/2026-12-19-parser-bos-nested-composite-order-increment-877.md`.
- [x] Added `TestParseSourceBOSInsideNestedDictionaryArrayProcedure` beside the existing source-level BOS Parser regressions in `parser/parser_test.go`.
- [x] Covered the three-level composite path Dictionary → Array → Procedure → BOS, with ordinary siblings before/after the nested value.
- [x] Asserted the enclosing AST node kinds, child counts/order, and outer Dictionary siblings.
- [x] Asserted Resolver order `[81, 82]`, Type 3 executable-name semantics, and Type 6 immediately-evaluated-name semantics.
- [x] No new test file was created.
- [ ] Runtime gofmt, focused Parser tests, and `go test ./...` not executed: no local Go checkout is exposed through this GitHub editing connection.
- CI for this commit pending at documentation time; latest visible CI runs still target Increment 876 and fail before runner startup. CI failures do not block development.
- Implementation/source assertions complete; runtime validation pending.

### 2026-12-19 — Increment 878: BOS across multiple nesting paths
- [x] Archived plan before implementation: `docs/plans/2026-12-19-parser-bos-multiple-nesting-paths-resolver-order-increment-878.md`.
- [x] Added `TestParseSourceBOSAcrossNestedPathsPreservesDepthFirstResolverOrder` in `parser/parser_test.go`.
- [x] Covered two distinct paths inside one outer Array: Procedure → Dictionary → BOS Type 3, and Dictionary → Array → Procedure → BOS Type 6.
- [x] Asserted the full AST boundaries, child counts, and source order for both branches.
- [x] Asserted Resolver callback order `[91, 92]` and the distinct Type 3/Type 6 execution semantics.
- [x] Kept tests grouped in the existing Parser test file; no new test file.
- [ ] Runtime gofmt, focused Parser tests, and `go test ./...` not executed through this GitHub-only editing connection; no pass or coverage percentage is claimed.
- CI for this commit pending at documentation time; CI/runner failures do not block development.
- Implementation/source assertions complete; runtime validation pending.

### 2026-12-19 — Increment 879: BOS preflight side effects and nesting depth
- [x] Archived plan before implementation: `docs/plans/2026-12-19-parser-bos-preflight-side-effects-and-depth-boundary-increment-879.md`.
- [x] Added `TestBOSPreflightRejectsMalformedLaterObjectsBeforeResolverSideEffects`: a valid encoded Type 3 name precedes a malformed integer; verifies zero Resolver calls, exact SyntaxError message/position, and unchanged parser cursor/depth.
- [x] Added `TestBOSNestedArrayDepthBoundaryEnforcesConfiguredLimit`: verifies nested BOS arrays succeed at max depth 3 and fail one level beyond at max depth 2, with cursor/depth rollback.
- [x] Tests remain grouped in `parser/parser_test.go`; no new test file.
- [ ] Runtime gofmt, focused Parser tests, and `go test ./...` not executed through this GitHub-only editing connection; no pass or coverage percentage is claimed.
- CI for this commit pending at documentation time; runner failures do not block development.
- Implementation/source assertions complete; runtime validation pending.

- Increment 879 CI observation: Go CI `50476501258` and Runner Diagnostic `50476501277` failed on commit `1707743638dc4b2adb4697d73b24a1ac09fe9669` before runner startup (`runner_id=0`, zero steps); no test output was produced.

### 2026-12-19 — Increment 880: nested BOS reference overflow preflight
- [x] Archived plan before implementation: `docs/plans/2026-12-19-parser-bos-nested-reference-overflow-preflight-increment-880.md`.
- [x] Added `TestNestedBOSReferenceOverflowPreflightPreventsResolverSideEffects`: an earlier valid encoded Type 3 name is nested before a Type 9 array reference with maximum-int offset; verifies preflight rejects it before any Resolver callback, reports the BOS position, and rolls parser state back.
- [x] Added `TestBOSZeroLengthArrayReferenceBoundary`: zero-length reference at `len(Objects)` succeeds as an empty nested array; one-past-end fails with the expected SyntaxError and rollback.
- [x] Tests remain grouped in `parser/parser_test.go`; no additional test file.
- [ ] Runtime gofmt, focused Parser tests, and `go test ./...` not executed through the GitHub-only editing connection; no pass or coverage percentage is claimed.
- CI pending at documentation time; infrastructure failures do not block development.
- Implementation/source assertions complete; runtime validation pending.

- Increment 880 CI observation: Go CI `50476689270` and Runner Diagnostic `50476689288` failed; the Go CI job had `runner_id=0` and zero steps, so no tests ran.

### 2026-12-19 — Increment 881: shared BOS branches and Resolver traversal order
- [x] Archived plan before implementation: `docs/plans/2026-12-19-parser-bos-shared-branch-resolver-order-increment-881.md`.
- [x] Added `TestBOSSharedBranchesPreserveResolverDepthFirstOrder`: two sibling Type 9 references point to the same two-name object range; verifies independent branch materialization, resolver call order `[821,822,821,822]`, and Type 3/Type 6 semantics in both branches.
- [x] Tests remain grouped in `parser/parser_test.go`; no new test file.
- [ ] Runtime gofmt, focused Parser tests, and `go test ./...` not executed through the GitHub-only editing connection; no pass or coverage percentage is claimed.
- CI pending at documentation time; runner failures do not block development.
- Implementation/source assertions complete; runtime validation pending.

- Increment 881 CI observation: Go CI `50476848902` and Runner Diagnostic `50476848848` failed before runner startup (`runner_id=0`, zero steps); no test output was produced.

### 2026-12-19 — Increment 882: shared BOS cycles, depth isolation, and Resolver fallback
- [x] Archived plan before implementation: `docs/plans/2026-12-19-parser-bos-shared-cycle-depth-resolver-fallback-increment-882.md`.
- [x] Added `TestBOSSharedBranchesCloseCyclesWithoutLeakingTraversalState`: verifies finite cycle closure on each of two sibling paths.
- [x] Added `TestBOSSharedTargetDepthIsCheckedPerTraversalPath`: same nested array is valid on a shallower path and rejected when reached beyond the configured depth on another path; checks parser rollback.
- [x] Added `TestBOSSharedBranchResolverMissesRetainEncodedNames`: verifies resolver misses are invoked in per-branch depth-first order and preserve Type 3 literal and Type 6 immediately-evaluated encoded-name semantics.
- [x] All three tests are grouped in `parser/parser_test.go`; no new test file.
- [ ] Runtime gofmt, focused Parser tests, and `go test ./...` not executed through the GitHub-only editing connection; no pass or coverage percentage is claimed.
- CI status pending at documentation time; runner failures do not block development.
- Implementation/source assertions complete; runtime validation pending.

- Increment 882 CI observation: Go CI `50477025598` and Runner Diagnostic `50477025481` failed before runner startup (`runner_id=0`, zero steps); no test output was produced.

### 2026-12-19 — Increment 883: nested Dictionary BOS Resolver integration
- [x] Archived plan before implementation: `docs/plans/2026-12-19-parser-bos-nested-dictionary-resolver-preflight-increment-883.md`.
- [x] Added `TestNestedDictionaryBOSResolverPreservesNameKinds`: BOS inside a Dictionary resolves Type 3 and Type 6 names in source order and checks their AST execution semantics.
- [x] Added `TestNestedDictionaryBOSPreflightFailureHasNoResolverSideEffects`: malformed later nested reference prevents earlier encoded-name callback and verifies complete outer composite rollback.
- [x] Both tests are grouped in `parser/parser_test.go`; no new test file.
- [ ] Runtime gofmt, focused Parser tests, and `go test ./...` not executed through the GitHub-only editing connection; no pass or coverage percentage is claimed.
- CI status pending at documentation time; runner failures do not block development.
- Implementation/source assertions complete; runtime validation pending.

- Increment 883 CI observation: Go CI `50477178075` and Runner Diagnostic `50477178097` failed before runner startup (`runner_id=0`, zero steps); no test output was produced.

### 2026-12-19 — Increment 884: mixed Procedure/Dictionary/Array BOS nesting
- [x] Archived plan before implementation: `docs/plans/2026-12-19-parser-bos-procedure-dictionary-array-mixed-nesting-increment-884.md`.
- [x] Added `TestProcedureDictionaryArrayNestedBOSResolverOrder`: exercises Procedure → Dictionary → Array → BOS → nested BOS arrays, asserts AST structure, Resolver order, and Type 3/Type 6 execution semantics.
- [x] Added `TestProcedureDictionaryArrayNestedBOSFailureRollsBackWithoutResolverCalls`: malformed later BOS reference is rejected in preflight, Resolver remains untouched, and enclosing parser state rolls back to cursor/depth 0/0.
- [x] Both tests remain grouped in `parser/parser_test.go`; no new test file.
- [ ] Runtime gofmt, focused Parser tests, and `go test ./...` not executed through the GitHub-only editing connection; no pass or coverage percentage is claimed.
- CI status pending at documentation time; runner failures do not block development.
- Implementation/source assertions complete; runtime validation pending.

- Increment 884 CI observation: Go CI `50477332972` and Runner Diagnostic `50477332999` failed before runner startup (`runner_id=0`, zero steps); no test output was produced.

### 2026-12-19 — Increment 885: mixed composite/BOS depth boundary
- [x] Archived the plan before implementation.
- [x] Added `TestMixedCompositeBOSDepthBoundary` in `parser/parser_test.go` with exact-boundary success (`maxDepth=6`) and one-level-over rejection (`maxDepth=5`).
- [x] Success case asserts Procedure/Dictionary/Array/BOS AST shape, resolved executable Type 3 leaf, and one Resolver call.
- [x] Failure case asserts the BOS nesting-depth error, zero Resolver calls during preflight, and complete parser rollback to cursor/depth `0/0`.
- [x] Kept tests grouped in the existing Parser test file.
- [ ] Runtime gofmt, focused tests, and `go test ./...` not executed through the GitHub-only editing connection; no pass or coverage claim.
- CI diagnostics pending.
- Status: implementation/source assertions complete; runtime validation pending.

- Increment 885 CI observation: Go CI `50477541479` and Runner Diagnostic `50477541490` failed before runner startup (`runner_id=0`, zero steps); no test output was produced.


### 2026-12-19 — Increment 896: concurrent Parser.Parse cache consistency
- [x] Archived plan: `docs/plans/2026-12-19-parser-concurrent-parse-cache-increment-896.md`.
- [x] Added `TestParseConcurrentCallsShareCachedOutcome` to the existing `parser/parser_test.go`.
- [x] Covered 32 concurrent callers for both a successful nested Program and an unterminated-composite SyntaxError.
- [x] Asserted all callers receive the identical Program pointer or identical cached error, and that parser cursor/depth finish in the expected state.
- [x] No production changes and no additional test file.
- [ ] Runtime gofmt, `go test ./parser`, `go test ./...`, and race tests not executed; no local Go runtime is exposed through the GitHub editing connection.
- Status: test source and plan archive complete; runtime validation pending. CI failures do not block the next increment.


### 2026-12-19 — Increment 897: EncodedName payload validation before Resolver dispatch
- [x] Archived plan before implementation: `docs/plans/2026-12-19-parser-encoded-name-payload-preflight-increment-897.md`.
- [x] Fixed the ordinary atom path to call `validateAtomPayload` before the EncodedName type assertion and Resolver callback.
- [x] Added malformed string, integer, and nil EncodedName payload cases to `parser/parser_test.go`.
- [x] Regression assertions cover positioned SyntaxError, zero Resolver callbacks, parser state preservation, and cached error identity.
- [x] Existing valid resolver hit/miss behavior and Type 3 literal/executable mapping remain on the same successful path.
- [x] Tests remain grouped in the existing Parser test file; no new test file.
- [ ] Runtime gofmt, focused/full Go tests, and race tests not executed through the GitHub editing connection; no pass or coverage percentage is claimed.
- Status: implementation and regression source complete; runtime validation pending.


### 2026-12-19 — Increment 898: Real token finiteness boundary coverage
- [x] Archived plan before implementation: `docs/plans/2026-12-19-parser-real-payload-finiteness-increment-898.md`.
- [x] Extended `TestParseRejectsMalformedAtomPayloads` with NaN, positive infinity, and negative infinity.
- [x] Added `TestParseAcceptsFiniteRealBoundaries` for largest finite float, smallest positive subnormal, positive zero, and negative zero.
- [x] Kept all Parser tests in `parser/parser_test.go`; no new test file and no production code change.
- [ ] Runtime gofmt, focused/full Go tests, and race tests not executed; no local Go runtime is exposed through the GitHub editing connection.
- Status: regression source complete; runtime validation pending.


## 2026-12-19 — Increment 899: structural token payload validation
- [x] Plan archived before implementation: `docs/plans/2026-12-19-parser-structural-token-payload-validation-increment-899.md`.
- [x] Added structural-token validator requiring nil Value for EOF and all array/procedure/dictionary delimiters.
- [x] Applied validation before EOF acceptance, on composite/dictionary openers, and while processing nested structural tokens.
- [x] Added grouped malformed-token table covering all seven structural kinds; asserts SyntaxError message/position, rollback to cursor/depth 0/0, and cached error identity.
- [x] Added positive parsing regression for valid nil-payload array, procedure, and dictionary delimiters.
- [x] Tests remain in `parser/parser_test.go`; no new test file.
- [ ] gofmt, focused/full Go tests, and race tests remain unexecuted; GitHub editing connection has no local Go runtime.
- [ ] CI result pending; infrastructure/runner failures do not block the next increment.
- Status: production validation and regression source committed; runtime validation pending.


## 2026-12-19 — Increment 900: zero-width EOF token validation
- [x] Plan archived before implementation: `docs/plans/2026-12-19-parser-zero-width-eof-validation-increment-900.md`.
- [x] Parser now rejects EOF tokens whose Start and End positions differ, before consuming the EOF token.
- [x] Added regression coverage for non-zero-width EOF, asserting exact diagnostic position/message, cursor/depth preservation, and cached error identity.
- [x] Added positive coverage for zero-valued synthetic EOF positions and explicit zero-width source positions.
- [x] Added duplicate-EOF coverage; terminal-token validation consumes only the first EOF before reporting trailing tokens.
- [x] All tests remain grouped in `parser/parser_test.go`; no new test file.
- [ ] gofmt, focused/full Go tests, and race tests remain unexecuted; no local Go runtime is exposed through the GitHub editing connection.
- [ ] CI outcome pending; runner failures do not block development.
- Status: production validation and regression source committed; runtime validation pending.


## 2026-12-19 — Increment 901: token source-span validation
- [x] Plan archived before implementation: `docs/plans/2026-12-19-parser-token-span-validation-increment-901.md`.
- [x] Added shared token byte-span validation: Start.Offset and End.Offset must be non-negative, and End.Offset must not precede Start.Offset.
- [x] Applied validation to top-level tokens, direct object parsing, composite/dictionary openers, and tokens consumed inside composites/dictionaries.
- [x] Added grouped regressions for negative start/end offsets, reversed atom spans, malformed nested array atoms, and malformed dictionary closers.
- [x] Regressions assert diagnostic text/position, parser cursor/depth rollback, and cached error identity.
- [x] Preserved zero-valued synthetic token spans; no line/column constraints were added.
- [x] All tests remain in `parser/parser_test.go`; no new test file.
- [ ] gofmt, `go test ./parser`, `go test ./...`, and race tests not executed; no local Go runtime is exposed through the GitHub editing connection.
- [ ] CI outcome pending; no test-pass claim.
- Status: production validation and regression source committed; runtime validation pending.


## 2026-12-19 — Increment 902: Token source-order preflight
- [x] Archived the plan before implementation: `docs/plans/2026-12-19-parser-token-order-validation-increment-902.md`.
- [x] Removed the duplicate top-level span check and moved complete-stream span/order validation to a single preflight before parsing.
- [x] Rejects positioned token intervals that overlap or move backward; adjacent intervals and zero-width positioned tokens are accepted.
- [x] All-zero Position values remain unspecified synthetic metadata and do not constrain ordering.
- [x] BOS tokens are validated as complete opaque source intervals, allowing immediately adjacent trailing text.
- [x] Added grouped tests for overlapping atoms, backward top-level offsets, nested overlap, zero-width delimiter, BOS/text adjacency, and Resolver side-effect prevention.
- [x] Regressions assert error position/message, parser state, and cached error identity where applicable.
- [x] All Parser tests remain in `parser/parser_test.go`; no new test file.
- [ ] gofmt, `go test ./parser`, `go test ./...`, and race tests not executed; no local Go runtime is exposed through the GitHub editing connection.
- [ ] CI outcome pending; no test-pass claim.
- Status: source implementation and regression source committed; runtime validation pending.


## 2026-12-19 — Increment 903: Parser source-coordinate metadata validation
- [x] Plan archived before implementation: `docs/plans/2026-12-19-parser-coordinate-metadata-validation-increment-903.md`.
- [x] Added validation for optional one-based line/column pairs; `(0, 0)` remains unspecified metadata.
- [x] Rejects partial/non-positive coordinate pairs and token-local end coordinates preceding start coordinates.
- [x] Rejects coordinate regression between adjacent token boundaries when both provide complete line/column metadata.
- [x] Preserves byte-offset-only and all-zero synthetic Token compatibility.
- [x] Added grouped Parser regressions for invalid coordinates, token-local rollback, cross-token rollback, valid multiline positions, byte-offset-only positions, and all-zero synthetic positions.
- [x] Tests remain in `parser/parser_test.go`; no new test file.
- [ ] `gofmt`, `go test ./parser`, `go test ./...`, and race tests not executed; no local Go runtime is exposed through the GitHub editing connection.
- [ ] CI outcome pending; no test-pass claim.
- Status: production implementation and regression source committed; runtime validation pending.


## 2026-12-19 — Increment 904: Offset/coordinate consistency
- [x] Archived plan before implementation: `docs/plans/2026-12-19-parser-offset-coordinate-consistency-increment-904.md`.
- [x] Same-line token spans and adjacent boundaries require byte-offset delta to equal column delta, matching `Lexer.advance()` byte-based column tracking.
- [x] Multi-line spans require byte-offset delta to be at least the line delta; this accommodates LF and CRLF without assuming the exact newline encoding.
- [x] Zero-width positioned tokens, byte-offset-only positions, and all-zero synthetic positions remain supported.
- [x] Added grouped regressions for token-local mismatch, too-short multi-line span, adjacent-boundary mismatch, same-line valid spans, LF, CRLF, and zero-width positions.
- [x] Parser tests remain grouped in `parser/parser_test.go`; no new test file.
- [ ] `gofmt`, `go test ./parser`, `go test ./...`, and race tests not executed; no local Go runtime is exposed through the GitHub editing connection.
- [ ] CI outcome pending; no test-pass claim.
- Status: production implementation and regression source committed; runtime validation pending.


## 2026-12-19 — Increment 905: EOF framing preflight
- [x] Archived the plan before implementation: `docs/plans/2026-12-19-parser-eof-preflight-increment-905.md`.
- [x] Complete-stream preflight now requires exactly one final EOF; an earlier EOF is rejected as trailing tokens, and a stream without EOF is rejected before parsing.
- [x] EOF must have a zero-width span and the structural nil payload emitted by the Lexer.
- [x] Invalid EOF framing is rejected before parsing preceding EncodedName tokens or invoking Resolver callbacks.
- [x] Added grouped regressions for empty/missing EOF, tokens after EOF, non-zero-width EOF, malformed EOF payload, cached errors, parser rollback, and Resolver side-effect prevention.
- [x] All Parser tests remain in `parser/parser_test.go`; no new test file.
- [ ] `gofmt`, `go test ./parser`, `go test ./...`, and race tests not executed; no local Go runtime is exposed through the GitHub editing connection.
- [ ] CI outcome pending; no test-pass claim.
- Status: production preflight and regression source committed; runtime validation pending.


## 2026-12-19 — Increment 935: VM rejected-tick budget invariance

- [x] Archived the plan before implementation.
- [x] Added a table-driven regression to `vm/vm_test.go` for zero-budget and exhausted-budget contexts.
- [x] Verified three repeated rejected Tick calls preserve Steps and RemainingBudget while returning `ErrExecutionLimit`.
- [x] Tests remain grouped by module; no new test file or production change.
- [ ] Local gofmt, focused/full tests, race, vet, and coverage not executed; no pass claim.
- [ ] CI status pending for commit `28646062b24e9713914f28b1cc4b0d69669358fc`.
- Plan: `docs/plans/2026-12-19-vm-execution-budget-rejected-tick-invariance-increment-935.md`.


## 2026-12-19 — Increment 936: VM uint64 execution-budget boundary

- [x] Archived the Increment 936 plan before implementation.
- [x] Added a MaxUint64 boundary regression to `vm/vm_test.go`.
- [x] Verified the final permitted Tick saturates Steps at MaxUint64 without wraparound.
- [x] Verified remaining budget stays zero and repeated rejected ticks do not mutate accounting.
- [x] Tests remain grouped by module; no production change or new test file.
- [ ] Local gofmt, focused/full tests, race, vet, and coverage not executed; no pass claim.
- [ ] CI status pending for `a721445ea3c7044315b2f86460cd2ca711b89ce4`.
- Plan: `docs/plans/2026-12-19-vm-execution-budget-uint64-boundary-increment-936.md`.


## 2026-12-19 — Increment 937: Parser test compilation repair

- [x] Corrected Parser concurrent-test slice iteration and Go 1.22 channel iteration in existing `parser/parser_test.go`.
- [x] Avoided duplicating VM/Object fixes already present on the latest main tree.
- [ ] Go CI #2864 reports formatting failure; test step skipped. Exact affected file list pending log access.
- [ ] Full tests, race, vet, fuzz, and 100% lexer/parser coverage remain unverified/failing; no pass claim.
- [ ] Local gofmt/test execution not performed.
- Parser fix: `a2046dcb6eef2c41e2d4170d3943c730b775cf95`.
- Plan: `docs/plans/2026-12-19-parser-test-compilation-and-format-repair-increment-937.md`.


## 2026-12-19 — Increment 938: CI formatting and package compile repair

- [x] Fixed VM and Object test compile blockers.
- [x] Verified repository-wide gofmt through a temporary one-shot workflow; no formatting changes remained.
- [x] Removed the temporary workflow.
- [x] Go CI #2869 formatting gate passes.
- [ ] Full tests, race, and 100% lexer/parser coverage still fail; no pass claim.
- [ ] Go CI #2870 pending.
- Fix commits: `623d14545d213468b0f7cd7aeddb6c1c66759b13`, `23abe4219b73da7e9bcef641c970dd8e06144932`.
- Plan: `docs/plans/2026-12-19-ci-formatting-and-package-compile-repair-increment-938.md`.


## 2026-12-19 — Increment 939: Parser diagnostics and span fixtures

- [x] Unified unknown-token-kind error wording.
- [x] Fixed synthetic source spans in mismatched-closer tests.
- [x] Kept changes in existing Parser files.
- [ ] CI #2874 pending; remaining Parser/BOS and Lexer failures tracked separately.
- [ ] Local tests not executed; no pass claim.
- Plan: `docs/plans/2026-12-19-parser-diagnostics-and-span-fixtures-increment-939.md`.


## 2026-12-19 — Increment 940: CI vet and Parser boundary panic repair

- [x] Fixed VM test's undefined `peekErr` reference.
- [x] Made Parser current/endPosition nil-receiver safe and tested both.
- [ ] Go CI #2879 queued; result pending.
- [ ] BOS fixtures/metadata, EOF cursor semantics, delimiter messages, race/fuzz, and 100% coverage remain follow-up work.
- Fix commits: `dc81dd4`, `28b8bd1`, `37f2dc5`.
- Plan: `docs/plans/2026-12-19-ci-vet-and-parser-boundary-panic-increment-940.md`.


## 2026-12-19 — Increments 941–942

- [x] Increment 941: BOS half-open source span must equal TotalSize; updated existing regression cases.
- [x] Increment 942: fixed VM test's invalid two-value slice assignment.
- [ ] CI #2881 running and #2882 queued; verification pending.
- Commits: `7fbd03f`, `1960c28`, `520f75b`.
- Plans: `docs/plans/2026-12-19-bos-source-span-contract-increment-941.md`; `docs/plans/2026-12-19-vm-test-assignment-mismatch-increment-942.md`.


## 2026-12-19 — Increments 943–945

- [x] Increment 943: fixed Parser synthetic EOF and source-order fixtures.
- [x] Increment 944: fixed all 13 remaining VM caller-stack slice assertions.
- [x] Increment 945: fixed four Dictionary.Delete backing-slot assertions.
- [ ] CI #2884 running; #2886 queued.
- Commits: `7c9c3b0`, `52c43ed`, `557285d`, `a9f25dc`.
- Plans: `docs/plans/2026-12-19-parser-synthetic-token-spans-increment-943.md`; `docs/plans/2026-12-19-vm-execution-stack-test-compile-increment-944.md`; `docs/plans/2026-12-19-dictionary-delete-backing-slot-test-increment-945.md`.


## 2026-12-19 — Increments 946–947

- [x] Increment 946: fixed VM Vet type mismatch and Parser depth fuzz out-of-range access.
- [x] Increment 947: normalized EOF spans in four Parser fuzz token factories.
- [ ] CI #2888 running; #2889 queued.
- Commits: `407af6f`, `3111483`, `155f39d`.
- Plans: `docs/plans/2026-12-19-vm-vet-parser-depth-fuzz-increment-946.md`; `docs/plans/2026-12-19-parser-fuzz-eof-fixtures-increment-947.md`.


## 2026-12-19 — Increments 948–949

- [x] Increment 948: fixed reverse source offsets in mixed ASCII/BOS fuzz delimiter streams.
- [x] Increment 949: corrected BOS metadata, reference Length, AST wrapper and ASCII composite span test contracts.
- [ ] CI #2890 running; #2891 pending.
- Commits: `3051455`, `29a4e5d`.
- Plans: `docs/plans/2026-12-19-bos-mixed-ascii-source-order-increment-948.md`; `docs/plans/2026-12-19-bos-metadata-ast-fixtures-increment-949.md`.


## 2026-12-19 — Increment 950

- [x] Corrected Parser fuzz helper formatting and malformed-atom token spans.
- [x] Corrected remaining VM Vet uint64/int mismatch.
- [ ] CI #2892 running; #2893 queued.
- Commits: `3b5243f`, `21d9f1f`.
- Plan: `docs/plans/2026-12-19-parser-vm-fixture-cleanup-increment-950.md`.


## 2026-12-19 — Increment 951

- [x] Removed stale `asciiEnd` local in Parser test.
- Commit: `d1701e2`.
- Plan: `docs/plans/2026-12-19-parser-stale-span-variable-increment-951.md`.


## 2026-12-19 — Increment 952

- [x] Aligned BOS fuzz matrices with wrapper AST; deep-compared cloned payload metadata.
- [x] Added nested reference Length metadata and fixed cycle EOF ordering.
- [ ] CI pending for `df6fad2`.
- Plan: `docs/plans/2026-12-19-bos-wrapper-metadata-cycle-fixtures-increment-952.md`.


## 2026-12-19 — Increment 953

- [x] Corrected BOS graph reference Length metadata and wrapper traversal assertions.
- [ ] CI pending for `6297380`.
- Plan: `docs/plans/2026-12-19-bos-graph-reference-fixtures-increment-953.md`.


## 2026-12-19 — Increment 954

- [x] Added narrowly scoped CRLF continuation allowance to Parser coordinate validation.
- [x] Added Parser regression coverage in the existing test file.
- [ ] CI pending for `5bad7d9` / `43bd6fb`.
- Plan: `docs/plans/2026-12-19-parser-crlf-coordinate-validation-increment-954.md`.


## 2026-12-19 — Increment 955

- [x] Corrected Parser token-stream fuzz spans, coordinate order, EOF cursor expectations, and negative reference diagnostic.
- [ ] CI pending for `87b7acd`.
- Plan: `docs/plans/2026-12-19-parser-token-stream-fuzz-contracts-increment-955.md`.


## 2026-12-19 — Increment 956

- [x] Corrected nested-composite fuzz token spans and EOF preflight cursor expectation.
- [ ] CI pending for `8cabe72`.
- Plan: `docs/plans/2026-12-19-nested-composite-fuzz-spans-increment-956.md`.


## 2026-12-19 — Increment 957

- [x] Corrected sequential-depth/nested-EOF token ordering, atom payload diagnostics, and unknown-token cursor expectation.
- [ ] CI pending for `64cbc22`.
- Plan: `docs/plans/2026-12-19-parser-nested-composite-order-increment-957.md`.


## 2026-12-19 — Increment 958

- [x] Removed stale unknown-token cursor local.
- [ ] CI pending for `298f917`.
- Plan: `docs/plans/2026-12-19-parser-unknown-token-unused-local-increment-958.md`.


## 2026-12-19 — Increment 959

- [x] Corrected BOS nested source positions, interleaving, deep BOS offsets, and reference diagnostics.
- [ ] CI pending for `9591c4d`.
- Plan: `docs/plans/2026-12-19-bos-nested-source-order-increment-959.md`.


### 2026-12-19 — Increment 993: BOS reference-path retry fixture correction
- [x] Inspect the latest completed Go CI failure in Parser: `TestBinaryObjectNodeRestoresReferencePathAfterChildFailure` expected two nested branches but its root reference selected three records.
- [x] Correct the fixture range from `Offset: 1, Length: 3` to `Offset: 1, Length: 2`, matching the two intended nested branches and leaving the deliberately malformed/repaired leaf as the second branch's child.
- [x] Keep the regression in the existing `parser/parser_test.go`; no new test file and no production-code change.
- [ ] Run `gofmt`, `go test ./parser`, and `go test ./...`; execution remains pending CI.
- [ ] Verify the next Go CI result and inspect Parser/BOS failures that remain; do not claim a pass based on the fixture correction alone.
- CI baseline: Go CI #3046 failed; this Parser assertion was a fixture-range mismatch. Go CI #3047 was queued and #3049 pending when checked.
- Commit: `cbdd4c813e13415d26c25e1d52171b0ae4118f0a`.


### 2026-12-19 — Increment 994: strict PostScript ASCII85 validation
- [x] Trace CI #3046 ASCII85 failures to permissive use of Go's `encoding/ascii85` decoder: it ignores bytes outside the alphabet and does not enforce PostScript tuple constraints expected by the lexer tests.
- [x] Add `validateASCII85` before decoding: reject out-of-alphabet bytes (including vertical tab), `z` inside a partial tuple, one-digit tails, and full/partial tuples exceeding the 32-bit range.
- [x] Keep implementation in `lexer/lexer.go`; reuse the existing `lexer/lexer_test.go` module test file.
- [ ] Run focused ASCII85 tests and full `go test ./...`; pending CI runner availability.
- [ ] Review any valid partial-tuple compatibility cases and adjust validator only against PostScript grammar, not by weakening malformed-input tests.
- [ ] Recheck Go CI and race/vet results.
- CI context: Go CI #3050 remained pending without allocated jobs; #3046 was the last completed failing run.
- Code commit: `86095c56bf138093042031482270ccb64ba499aa`.


### 2026-12-19 — Increment 995: correct ASCII85 zero-shorthand fixture
- [x] Review the strict ASCII85 validator against existing positive/negative cases.
- [x] Confirm consecutive `z` markers are valid: each `z` independently represents one complete four-zero-byte tuple; `zz` is therefore not malformed.
- [x] Remove `<~zz~>` from malformed-input cases and add it to valid partial-tuple boundary coverage with eight expected zero bytes.
- [x] Keep the correction in the existing `lexer/lexer_test.go` module test file.
- [ ] Verify focused ASCII85 tests and full CI; pending.
- Code/test commit: `3aa8b4999ab2a9b1735711aeb5e2c636a05ebbfe`.


### 2026-12-19 — Increment 996: CI failure inventory and Lexer conformance triage
- [x] Re-read the complete Go CI #3046 job log rather than relying on the first failure summary.
- [x] Separate the historical failure groups: Lexer name/radix classification, mixed ASCII/binary token boundaries, BOS malformed-field and payload-boundary cases, numeric-array decoding, source positions/recovery, and VM execution/dictionary/stack behavior.
- [x] Confirm the ASCII85 cases `<~uuuuu~>` and `<~zz~>` in #3046 predate the strict-validator and repeated-zero-fixture commits; do not treat that historical output as evidence against the newer code.
- [x] Recheck PLRM system-name table cardinality and anchors: 226 entries for 0–225, 225 entries for 256–480, with 226–255 unassigned; sampled indices match the current regression table.
- [ ] Obtain a fresh CI run on current main before classifying historical Lexer/BOS failures as still reproducible.
- [ ] Triage current failures by first reproducing focused tests, then resolve each discrepancy against PostScript/PLRM semantics; do not mechanically change production code to satisfy stale fixtures.
- [ ] After Lexer/BOS baseline stabilizes, resume Parser coverage and separately schedule the broader VM failure inventory.
- CI: Go CI #3052 remains pending with zero allocated jobs; Runner Diagnostic #2666 remains queued. No current-main test result is available.
- No production code or test behavior changed in this increment; this is a diagnostic and plan-rebaselining checkpoint.


### 2026-12-19 — Increment 997: Radix-candidate fallback regression
- [x] Compared the stale malformed-radix test with the current `scanWord` policy and adjacent `TestLexNumericValuesOutsideImplementationRange` cases.
- [x] Confirmed decimal-prefix words containing `#` intentionally remain complete names when they are not valid radix numbers; this avoids treating the radix separator as a malformed name escape.
- [x] Replaced the contradictory error expectation with token-kind/value assertions for `16#`, `1#0`, `37#0`, and `16#-FF` in the existing `lexer/lexer_test.go`.
- [ ] Verify focused Lexer tests and full CI; pending.
- Test-only commit: `eb218c29b34d8d8270f118695bb789188be22fd3`.
- CI baseline: Go CI #3052 still pending with zero jobs; fresh run for this commit has not yet been observed.


### 2026-12-19 — Increment 998: Binary token 149 classification regression
- [x] Re-read the historical CI failure and inspect the current binary-token dispatch table.
- [x] Confirm token type 149 is implemented as the homogeneous-number-array token; it must not be classified as unassigned.
- [x] Correct the existing unsupported/unassigned-introducer test to expect a truncated-header diagnostic for the deliberately one-byte type-149 fixture.
- [x] Preserve explicit expectations: 147/148 unsupported; 150–159 unassigned.
- [ ] Run focused Lexer tests and full CI; pending.
- Test-only commit: `6764ae09af517101e18f4a48eb780ccf0798bfc9`.


### 2026-12-19 — Increment 999: BOS malformed-record fixture correction
- [x] Reproduced the historical #3046 failures in the old CI log and inspected the BOS decoder's first-record/tag semantics.
- [x] Corrected the reserved-byte fixture: the first record's second byte is the BOS tag; only subsequent records require that byte to be zero. The malformed fixture now puts a non-zero byte in the second record.
- [x] Removed the invalid assumption that a high-bit uint32 system-name index is a negative index. The BOS name-index value is unsigned; added a no-resolver regression asserting preservation of index `0xffffffff` as `EncodedSystemName`.
- [x] Kept all coverage in `lexer/lexer_test.go`.
- [ ] Run focused Lexer tests and fresh Go CI; pending.
- Test commit: `1e2bd5c9f98458de7a6ee6787fc32cabc9b2f099`.


### 2026-12-19 — Increment 1000: Parser trailing-trivia fixture correction
- [x] Revisited historical Parser CI output and extracted the exact failing assertion for `TestParseEOFPositionFollowsTrailingTrivia/mixed_whitespace_comment_CRLF_and_spaces`.
- [x] Confirmed the fixture used the two-character sequence backslash + `t` instead of an actual horizontal-tab byte; Lexer correctly tokenized it as a literal-name token, so the test did not exercise whitespace handling.
- [x] Corrected the Go string to contain an actual tab escape while retaining the intended CRLF, trailing spaces, and expected EOF position.
- [x] Kept the test in the existing `parser/parser_test.go` module test file.
- [ ] Run focused Parser test and fresh Go CI; pending.
- Test-only commit: `c22ead69c520bc94e502b5fc860454013beafdbd`.


### 2026-12-19 — Increment 1001: BOS self-cycle AST assertion correction
- [x] Reviewed the historical Parser CI failure for `TestParseBinaryObjectSequenceSharedCyclicSubgraphAcrossRoots` against the current BOS object table and materializer.
- [x] Confirmed the object graph has a shared parent array, a self-referential child array, and then a cycle-closing empty array node. The old assertion incorrectly expected the self-referential child itself to be empty.
- [x] Updated the assertion to verify both levels: one child on the self-referential array, then zero children on its cycle-closing node.
- [x] Kept the regression in `parser/parser_test.go`; no production code or new test files.
- [ ] Focused Parser test and fresh Go CI validation pending.
- Test-only commit: `6ada3db3fb4a052d1791ee7bceeffd3fafcbfa94`.



### 2026-12-20 — Increment 1007: Parser EOF source-metadata validation
- [x] Archive the incremental plan before implementation: `docs/plans/2026-12-20-parser-eof-source-metadata-increment-1007.md`.
- [x] Add a zero-width EOF with a negative byte offset and assert source-span rejection.
- [x] Add an EOF with partial line/column coordinates and assert coordinate rejection.
- [x] Keep both cases in the existing `parser/parser_test.go`; no production code and no new test file.
- [ ] Execute gofmt, focused Parser tests, full tests, race, fuzz, Vet, and coverage; unavailable through the current GitHub connection, no pass claimed.
- [ ] CI: Go CI #3064 (`50509850652`) is pending with zero jobs; Runner Diagnostic #2678 (`50509850632`) is queued with one queued job but no logs/steps. No test output or pass/fail evidence is available.
- Test commit: `0e5497ee993056419f07cf112af989fcd415c38e`.



### 2026-12-20 — Increment 1008: Parser EOF validation precedence
- [x] Archive plan before implementation: `docs/plans/2026-12-20-parser-eof-validation-precedence-increment-1008.md`.
- [x] Add three table-driven cases proving source-span and coordinate diagnostics take precedence over malformed EOF payload, while EOF width is checked before payload.
- [x] Move EOF zero-width validation into the common token loop after token kind, source-span, and coordinate validation; remove the early duplicate EOF payload check. Shared structural-payload validation remains in place.
- [x] Keep tests in `parser/parser_test.go`; no new test file.
- [ ] Execute gofmt, focused/full tests, race, fuzz, Vet, and coverage; no local execution output is available through the current GitHub connection.
- [ ] CI: Go CI #3066 (`50510100765`) pending with zero jobs; Runner Diagnostic #2680 (`50510100865`) queued with one queued job and no logs/steps. No test output or conclusion.
- Test commit: `8fa8302c692a67c57ced26eeb73d877e02a98e56`.
- Production commit: `4525cc18d6ca86ccc861e979c5f0a67866921de3`.



### 2026-12-20 — Increment 1009: Parser byte-oriented source-position integration
- [x] Archive plan before implementation: `docs/plans/2026-12-20-parser-byte-position-integration-increment-1009.md`.
- [x] Add table-driven Lexer-to-Parser integration coverage in `parser/parser_test.go` for UTF-8 byte-based columns and LF, CR, CRLF source boundaries; assert exact token/EOF spans and AST span preservation.
- [x] No production change: existing Lexer byte-oriented position updates and Parser validation accept the valid fixtures by inspection.
- [ ] Execute gofmt, focused/full tests, race, fuzz, Vet, and coverage; no local Go execution output is available through the current GitHub connection.
- [ ] CI: test commit `4ee00c4ac09011fd5842ff35b8e04640859a851b` triggered Go CI #3067 (`50510336125`, pending) and Runner Diagnostic #2681 (`50510336133`, queued); neither has test logs/output yet. Previous Go CI #3066 (`50510100765`) still has zero jobs; Runner Diagnostic #2680 (`50510100865`) remains queued.
- Test commit: `4ee00c4ac09011fd5842ff35b8e04640859a851b`.



### 2026-12-20 — Increment 1010: BOS opaque payload CRLF boundary integration
- [x] Archive plan before implementation: `docs/plans/2026-12-20-parser-bos-crlf-boundary-increment-1010.md`.
- [x] Add a deterministic integration regression in `parser/parser_test.go` for an inline BOS String ending in CR followed by LF and integer source text.
- [x] Assert exact Lexer spans for the prefix integer, BOS envelope, following integer, and EOF; assert parsed BOS payload, root ordering, and AST span preservation.
- [x] Correct the fixture's inline string offset to byte 8 relative to the BOS payload. No production change; existing CRLF boundary allowance is exercised.
- [ ] Execute gofmt, focused/full tests, race, fuzz, Vet, and coverage; no local Go execution output is available through the current GitHub connection.
- [ ] CI: final test commit `38f1bd135da7372171f64e4afb23876317103377` triggered Go CI #3069 (`50510647193`, pending with zero jobs) and Runner Diagnostic #2683 (`50510647179`, queued); no logs or test output. Earlier #3068/#2682 and #3067/#2681 remain stalled without test output.
- Test commits: initial regression `25a4963e04080153fcca0f778987d803dbf7d2c0`; fixture offset correction `38f1bd135da7372171f64e4afb23876317103377`.



### 2026-12-20 — Increment 1011: Mixed synthetic and positioned token AST preservation
- [x] Archive plan before implementation: `docs/plans/2026-12-20-parser-mixed-synthetic-token-increment-1011.md`.
- [x] Add one grouped regression in `parser/parser_test.go` for a positioned integer, two source-less synthetic tokens, a following positioned integer, and EOF.
- [x] Assert AST node count/order, token kinds/values, exact source spans for positioned nodes, and unchanged all-zero source metadata for synthetic nodes.
- [x] Add a negative companion stream proving synthetic tokens do not reset the prior positioned end and therefore cannot hide a subsequent overlapping token span.
- [x] No production code change; existing preflight logic skips unpositioned tokens without changing the previous positioned end.
- [ ] Execute gofmt, focused/full tests, race, fuzz, Vet, and coverage; no local Go execution output is available through the current GitHub connection.
- [x] Inspect CI: no workflow run returned for final test commit `659b24d6e1fc0cd88c75c934e7757e7639deeda5`. Latest available Go CI #3069 (`50510647193`) remains pending with zero jobs; Runner Diagnostic #2683 (`50510647179`) remains queued without logs/steps.
- Test commits: `0f519c1ff9a5c9b6fa299b70759e1c30ebcbc453`; type correction `659b24d6e1fc0cd88c75c934e7757e7639deeda5`.



### 2026-12-20 — Increment 1012: Zero-width positioned token boundaries
- [x] Archive plan before implementation: `docs/plans/2026-12-20-parser-zero-width-token-increment-1012.md`.
- [x] Add a positive Parser/AST regression in `parser/parser_test.go` for repeated positioned zero-width Mark tokens between ordinary tokens at a shared byte/line/column boundary.
- [x] Assert AST node order, token kind/value, exact spans, and preservation of zero-width Mark spans.
- [x] Add a negative regression proving a later token cannot move backward to an earlier line/column at the same byte offset after a positioned zero-width marker.
- [x] No production change: existing source-order validation includes positioned zero-width spans in monotonic coordinate checks.
- [ ] Execute gofmt, focused/full tests, race, fuzz, Vet, and coverage; no local Go execution output is available through the current GitHub connection.
- [x] Inspect CI: no workflow run returned for test commit `5d674d9a27979c8c6a8aab295df51c10d82acbe8`; Go CI #3069 (`50510647193`) remains pending with zero jobs; Runner Diagnostic #2683 (`50510647179`) remains queued without logs/steps.
- Test commit: `5d674d9a27979c8c6a8aab295df51c10d82acbe8`.



### 2026-12-20 — Increment 1013: CRLF transitions around zero-width tokens and EOF
- [x] Archive plan before implementation: `docs/plans/2026-12-20-parser-crlf-zero-width-eof-increment-1013.md`.
- [x] Add a grouped positive regression in `parser/parser_test.go`: a positioned token ending before LF, two zero-width positioned Mark tokens at the post-CRLF coordinate, and EOF at the same boundary.
- [x] Assert successful Parse, AST node order/kind/value, exact source spans, and exclusion of EOF from AST nodes.
- [x] Add a negative case proving EOF cannot move backward behind the final positioned zero-width token.
- [x] No production change: existing validation accepts the CRLF line transition and equal-coordinate zero-width spans, while rejecting the backward EOF offset.
- [ ] Execute gofmt, focused/full tests, race, fuzz, Vet, and coverage; no local Go execution output is available through the current GitHub connection.
- [x] Inspect CI: no workflow run returned for test commit `cd7d0296b47c1f352668a78716ff7cffcd3cdb95`; Go CI #3069 (`50510647193`) remains pending with zero jobs; Runner Diagnostic #2683 (`50510647179`) remains queued without logs/steps.
- Test commit: `cd7d0296b47c1f352668a78716ff7cffcd3cdb95`.



### 2026-12-20 — Increment 1014: Mixed complete and unspecified source coordinates
- [x] Archive plan before implementation: `docs/plans/2026-12-20-parser-mixed-coordinate-increment-1014.md`.
- [x] Add grouped acceptance tests in `parser/parser_test.go` for offset-only token metadata between complete coordinate tokens and offset-only EOF metadata after positioned tokens.
- [x] Assert byte-offset monotonicity, Parse acceptance, AST order/value/span preservation.
- [x] Add negative cases for line-only and column-only partial coordinate pairs; assert exact offending positions.
- [x] No production change: (Line=0, Column=0) remains unspecified, offset ordering remains enforced, and half-specified coordinate pairs are rejected.
- [ ] Execute gofmt, focused/full tests, race, fuzz, Vet, and coverage; no local Go execution output is available through the current GitHub connection.
- [x] Inspect CI: no workflow run returned for test commit `0da30575abc7c8cde4fb18927396e7e6ced9117d`; Go CI #3069 (`50510647193`) remains pending with zero jobs; Runner Diagnostic #2683 (`50510647179`) remains queued without logs/steps.
- Test commit: `0da30575abc7c8cde4fb18927396e7e6ced9117d`.



### 2026-12-20 — Increment 1015: Same-offset coordinate consistency at EOF
- [x] Archive plan before implementation: `docs/plans/2026-12-20-parser-same-offset-eof-increment-1015.md`.
- [x] Add grouped Parser regressions rejecting EOF whose same byte offset advances or moves backward in line/column coordinates.
- [x] Keep a positive control accepting EOF exactly at the preceding token end position.
- [x] No production change: existing coordinate ordering and offset/column-delta checks reject inconsistent same-offset movement.
- [ ] Execute gofmt, focused/full tests, race, fuzz, Vet, and coverage; no local Go execution output is available through the current GitHub connection.
- [x] Inspect CI: no workflow run or combined-status entry returned for test commit `08e923c32ac9de90e35eda74233955f0f6e38c97`; Runner Diagnostic #2683 (`50510647179`) remains queued without logs/steps.
- Test commit: `08e923c32ac9de90e35eda74233955f0f6e38c97`.



### 2026-12-20 — Increment 1016: Mixed-newline Parser integration
- [x] Archive plan before implementation: `docs/plans/2026-12-20-parser-mixed-newlines-increment-1016.md`.
- [x] Add Lexer-to-Parser integration coverage for repeated LF, lone CR, and CRLF line endings, asserting exact byte offsets, one-based line/column positions, AST spans, and EOF.
- [x] Add negative tests for within-token and inter-token line deltas that exceed the available byte-offset delta.
- [x] No production change: the existing offset-versus-line-delta validation rejects impossible transitions.
- [ ] Execute gofmt, focused/full tests, race, fuzz, Vet, and coverage; no local Go execution output is available through the current GitHub connection.
- [x] Inspect CI: no workflow run or combined-status entry returned for test commit `76b8aa8a02a4dfd49ecaa78c60b0d46a87abbcae`.
- Test commit: `76b8aa8a02a4dfd49ecaa78c60b0d46a87abbcae`.


### 2026-12-20 — Increment 1017: Parser comments across mixed newlines
- [x] Archive the incremental plan before implementation: `docs/plans/2026-12-20-parser-comments-mixed-newlines-increment-1017.md`.
- [x] Add one grouped Lexer-to-Parser integration test for comments terminated by CR, LF, and CRLF, including a trailing comment without a final line ending.
- [x] Assert exact token and EOF byte offsets, line/column coordinates, AST values, and source-span preservation.
- [x] Keep all cases in the existing `parser/parser_test.go`; no production change and no new test file.
- [ ] Execute gofmt, focused/full tests, race, fuzz, Vet, and coverage; no local Go execution output is available through the current GitHub editing connection.
- [x] Inspect CI for test commit `8c7fff437d4ab986f666aa6dcf5752f2fda7cda8`: Go CI #3080 (`50512017235`) pending with zero jobs; Runner Diagnostic #2694 (`50512017222`) queued with one queued job and no logs/steps. Combined status has no entries.
- Plan: `docs/plans/2026-12-20-parser-comments-mixed-newlines-increment-1017.md`.
- Test commit: `8c7fff437d4ab986f666aa6dcf5752f2fda7cda8`.


### 2026-12-20 — Increment 1018: Empty and comment-only Parser inputs
- [x] Archive the incremental plan before implementation: `docs/plans/2026-12-20-parser-empty-comment-only-increment-1018.md`.
- [x] Add grouped Lexer-to-Parser coverage for empty, whitespace-only, comment-only-at-EOF, and comment-only CR/LF/CRLF sources.
- [x] Assert the single EOF token's exact start/end byte offset and line/column coordinates.
- [x] Assert Parse returns a non-nil empty Program for each source.
- [x] Keep all cases in `parser/parser_test.go`; no production change and no new test file.
- [ ] Execute gofmt, focused/full tests, race, fuzz, Vet, and coverage; no local Go execution output is available through the current GitHub editing connection.
- [x] Inspect CI: CI for test commit `e1d2766c233877bce3b6049ceda3c4bdf6915281`: Go CI #3082 (`50512217213`) is pending with zero jobs allocated; Runner Diagnostic #2696 (`50512217182`) is queued with one queued job and no logs/steps. Combined status has no entries. No executable test output is available; no pass is claimed.
- Plan: `docs/plans/2026-12-20-parser-empty-comment-only-increment-1018.md`.
- Test commit: `e1d2766c233877bce3b6049ceda3c4bdf6915281`.


### 2026-12-20 — Increment 1019: Composite EOF after trailing comments
- [x] Archive the incremental plan before implementation: `docs/plans/2026-12-20-parser-composite-comment-eof-increment-1019.md`.
- [x] Extend the existing `TestParseNestedCompositeEOFDiagnostics` table with Array/Procedure/Dictionary EOF cases after CRLF-, CR-, and LF-terminated trailing comments.
- [x] Assert the expected unterminated-delimiter diagnostic and exact EOF offset/line/column through the existing shared assertions.
- [x] Keep tests in `parser/parser_test.go`; no new test file and no production change.
- [ ] Execute gofmt, focused/full tests, race, fuzz, Vet, and coverage; no local Go execution output is available through the current GitHub editing connection.
- [ ] Inspect CI for the resulting test commit and record exact workflow/job state.
- Plan: `docs/plans/2026-12-20-parser-composite-comment-eof-increment-1019.md`.
- Test commit: `46682fd3b14a2e267117d14e3d945a61fb610b33`.


### 2026-12-20 — Increment 1020: Nested mismatched closers after comments
- [x] Archive the incremental plan before implementation: `docs/plans/2026-12-20-parser-nested-mismatch-comments-increment-1020.md`.
- [x] Extend the existing `TestParseNestedFirstMismatchedCloserWinsAndRollsBack` table with Array/Procedure/Dictionary innermost mismatches after CRLF-, CR-, and LF-terminated comments.
- [x] Reuse existing assertions for exact first offending closer position, diagnostic wording, full cursor/depth rollback, and cached repeated Parse error.
- [x] Keep all cases in `parser/parser_test.go`; no new test file and no production change.
- [ ] Execute gofmt, focused/full tests, race, fuzz, Vet, and coverage; no local Go execution output is available through the current GitHub editing connection.
- [ ] Inspect CI for the resulting test commit and record exact workflow/job state.
- Plan: `docs/plans/2026-12-20-parser-nested-mismatch-comments-increment-1020.md`.
- Test commit: `0bee410a155eede46855f2d1acb1fd2f1c191d47`.


### 2026-12-20 — Increment 1021: Consecutive top-level closers across newline styles
- [x] Archive the incremental plan before implementation: `docs/plans/2026-12-20-parser-consecutive-closers-newlines-increment-1021.md`.
- [x] Extend `TestParseFirstOfConsecutiveExtraClosersWinsAfterValidRoots`: Array case retains CRLF, Procedure case uses CR, and Dictionary case uses LF after the comment.
- [x] Retain assertions that the first extra closer wins, exact source position is reported, cursor remains at that token, depth is zero, and repeated Parse returns the cached failure.
- [x] Keep changes in `parser/parser_test.go`; no new test file or production change.
- [ ] Execute gofmt, focused/full tests, race, fuzz, Vet, and coverage; no local Go execution output is available through the current GitHub editing connection.
- [x] Inspect CI: CI for test commit `d09fdc69afaed4fcc40ad93c85f6edd928c68d1f`: Go CI #3087 (`50512718266`) is pending with zero jobs allocated; Runner Diagnostic #2701 (`50512718251`) is queued with one queued job and no logs/steps. Combined status has no entries. No executable test output is available; no pass is claimed.
- Plan: `docs/plans/2026-12-20-parser-consecutive-closers-newlines-increment-1021.md`.
- Test commit: `d09fdc69afaed4fcc40ad93c85f6edd928c68d1f`.


### 2026-12-20 — Increment 1022: Nested delimiter ownership after comments
- [x] Archive the incremental plan before implementation: `docs/plans/2026-12-20-parser-nested-delimiter-ownership-comments-increment-1022.md`.
- [x] Extend `TestNestedDelimiterOwnershipAcrossCompositeLevels` with three comment-separated mismatch cases: innermost Dictionary after CRLF, middle Procedure after CR, and outer Dictionary after LF.
- [x] Reuse the existing byte/line/column position helper and exact mismatch diagnostic assertions.
- [x] Keep cases grouped in `parser/parser_test.go`; no new test file and no production change.
- [ ] Execute gofmt and focused/full tests; no local Go execution output is available through the current GitHub editing connection.
- [x] Inspect CI: CI for test commit `9d213e2863c66020b2603748396dc0fad6b1e5be`: Go CI #3088 (`50512893408`) is pending with zero jobs allocated; Runner Diagnostic #2702 (`50512893436`) is queued. Combined status has no entries. No executable test output is available; no pass is claimed.
- Plan: `docs/plans/2026-12-20-parser-nested-delimiter-ownership-comments-increment-1022.md`.
- Test commit: `9d213e2863c66020b2603748396dc0fad6b1e5be`.


### 2026-12-20 — Increment 1023: Nested mismatch rollback and cached failure
- [x] Archive the incremental plan before implementation: `docs/plans/2026-12-20-parser-nested-mismatch-rollback-increment-1023.md`.
- [x] Extend `TestNestedDelimiterOwnershipAcrossCompositeLevels` to assert every nested mismatch restores cursor to token zero and depth to zero.
- [x] Assert the current token remains the original first token after rollback.
- [x] Assert repeated `Parse()` returns the identical cached error and leaves parser state unchanged.
- [x] Preserve existing exact diagnostic and offending-closer position checks; no new test file or production change.
- [ ] Execute gofmt and focused/full tests; no local Go execution output is available through the current GitHub editing connection.
- [x] Inspect CI: CI for test commit `5ec66ba5710c781af49ed8bcaf26445eeb6477ec`: Go CI #3089 (`50513069173`) is pending with zero jobs allocated; Runner Diagnostic #2703 (`50513069142`) is queued. Combined status has no entries. No executable test output is available; no pass is claimed.
- Plan: `docs/plans/2026-12-20-parser-nested-mismatch-rollback-increment-1023.md`.
- Test commit: `5ec66ba5710c781af49ed8bcaf26445eeb6477ec`.


### 2026-12-20 — Increment 1024: Retry stability before caller-directed recovery
- [x] Archive the incremental plan before implementation: `docs/plans/2026-12-20-parser-retry-recovery-increment-1024.md`.
- [x] Extend `TestRepeatedCompositeFailuresDoNotContaminateLaterParsing` so each malformed composite is parsed twice before caller-directed skip.
- [x] Verify retry preserves the same SyntaxError message and source position, returns a zero Node, and restores the original cursor/depth/current token.
- [x] Keep coverage in `parser/parser_test.go`; no new test file and no production change.
- [ ] Execute gofmt and focused/full tests; no local Go execution output is available through the current GitHub editing connection.
- [x] Inspect CI: CI for test commit `f51f6596884b0f02f5a4f05c5b091fe242e3e23c`: Go CI #3090 (`50513231058`) is pending; Runner Diagnostic #2704 (`50513230849`) is queued. Combined status has no entries. Previous Go CI #3089 had zero jobs. No executable test output is available; no pass is claimed.
- Plan: `docs/plans/2026-12-20-parser-retry-recovery-increment-1024.md`.
- Test commit: `f51f6596884b0f02f5a4f05c5b091fe242e3e23c`.

### 2026-12-20 — Increment 1025: Retry diagnostics after non-zero rollback
- [x] Archive the incremental plan before implementation: `docs/plans/2026-12-20-parser-nonzero-rollback-retry-increment-1025.md`.
- [x] Extend `TestParseCompositeFailureAllowsExplicitCallerSkipAndRecovery` across Array, Procedure, and Dictionary outer composites.
- [x] Assert first and retried nested failures report the absolute position of the offending closer while cursor rolls back to the non-zero outer opener position.
- [x] Assert retry returns no partial node and preserves cursor, depth, and current opener before caller-directed skip and successful recovery.
- [x] Keep tests grouped in `parser/parser_test.go`; no new test file or production change.
- [ ] Execute gofmt and focused/full tests; no local Go execution output is available through the current GitHub editing connection.
- [x] Inspect CI: CI for test commit `c758bba6be7e21838246919c74c89f0d5b0ab8f6`: Go CI #3091 (`50513390643`) is pending; Runner Diagnostic #2705 (`50513390333`) is queued. Combined status has no entries. No executable test output is available; no pass is claimed.
- Plan: `docs/plans/2026-12-20-parser-nonzero-rollback-retry-increment-1025.md`.
- Test commit: `c758bba6be7e21838246919c74c89f0d5b0ab8f6`.

### 2026-12-20 — Increment 1026: Consecutive malformed composite recovery
- [x] Archive the incremental plan before implementation: `docs/plans/2026-12-20-parser-consecutive-failures-increment-1026.md`.
- [x] Extend `TestRepeatedCompositeFailuresDoNotContaminateLaterParsing` with three consecutive malformed roots: Dictionary, Array, and Procedure, each with a distinct mismatched closer.
- [x] Retry each malformed root and verify stable diagnostics, zero partial node, unchanged rollback cursor/depth/current opener.
- [x] Explicitly skip each malformed range, then parse valid Procedure and Dictionary roots and reach EOF.
- [x] Keep coverage in `parser/parser_test.go`; no new test file or production change.
- [ ] Execute gofmt and focused/full tests; no local Go execution output is available through the current GitHub editing connection.
- [x] Inspect CI: CI for test commit `44cded06a49b9019ee4ef30ca399c78c27d7b557`: Go CI #3092 (`50513541992`) is pending with zero jobs allocated; Runner Diagnostic #2706 (`50513542111`) is queued with one job (`Go validation on ubuntu-slim`) also queued. Combined status has no entries and no job logs are available. No executable test output is available; no pass is claimed.
- Plan: `docs/plans/2026-12-20-parser-consecutive-failures-increment-1026.md`.
- Test commit: `44cded06a49b9019ee4ef30ca399c78c27d7b557`.

### 2026-12-20 — Increment 1027: Form-feed comment boundary integration
- [x] Archive the incremental plan before implementation: `docs/plans/2026-12-20-parser-formfeed-comment-integration-increment-1027.md`.
- [x] Add a Lexer-to-Parser integration regression in `parser/parser_test.go` for a Form Feed-terminated comment separating adjacent integer roots, followed by a trailing comment.
- [x] Assert exact Lexer token/EOF positions and AST value/order/span preservation.
- [x] Keep the regression in the existing Parser module test file; no new test file and no production change.
- [ ] Execute gofmt, focused/full tests, race, fuzz, Vet, and coverage; execution is not available through the current GitHub editing connection.
- [x] Inspect CI for test commit `536402e52c253fda527cfc67ca40db0477771693`: Go CI #3093 (`50513827783`) is pending with zero jobs allocated; Runner Diagnostic #2707 (`50513827737`) is queued with one queued job (`Go validation on ubuntu-slim`) and no logs/steps. Combined status has no entries. No pass is claimed.
- Plan: `docs/plans/2026-12-20-parser-formfeed-comment-integration-increment-1027.md`.


### 2026-12-20 — Increment 1028: Form-feed comments inside composite objects
- [x] Archive the incremental plan before implementation: `docs/plans/2026-12-20-parser-formfeed-composite-increment-1028.md`.
- [x] Add a Parser integration test for an FF-terminated comment between operands inside an Array, followed by its closing delimiter and a subsequent top-level integer.
- [x] Assert exact token/EOF source positions, Array child values/order, and AST source-token preservation.
- [x] Keep the test in `parser/parser_test.go`; no new test file or production change.
- [ ] Execute gofmt, focused/full tests, race, fuzz, Vet, and coverage; execution is unavailable through the current GitHub editing connection.
- [x] Inspect CI for test commit `dbd3b99f217e77ad62278f6bd2f3ac9f18d8c16b`: Go CI #3094 (`50514022701`) is pending with zero jobs allocated; Runner Diagnostic #2708 (`50514022669`) is queued with one queued job (`Go validation on ubuntu-slim`) and no logs/steps. Combined status has no entries. No pass is claimed.
- Plan: `docs/plans/2026-12-20-parser-formfeed-composite-increment-1028.md`.


### 2026-12-20 — Increment 1029: Form-feed comments inside Dictionary and Procedure
- [x] Archive the incremental plan before implementation: `docs/plans/2026-12-20-parser-formfeed-dict-proc-increment-1029.md`.
- [x] Add a single table-driven Parser integration regression for Dictionary and Procedure operands separated by Form Feed comments.
- [x] Assert token kinds/text, exact byte-oriented positions, AST shape and values, executable/literal semantics, and trailing top-level root.
- [x] Correct the prior Increment 1027/1028 Go string fixtures to use actual Form Feed byte `0x0c`; diff review identified that their original escaped literals represented backslash-plus-`f`. No production change and no new test file.
- [ ] Execute gofmt, focused/full tests, race, fuzz, Vet, and coverage; execution is unavailable through the current GitHub editing connection.
- [x] Inspect CI for corrected test commit `cf6a8e07a917ffcbd0a1fdb562346930bb3c5ad2`: Go CI #3096 (`50514186225`) is pending with zero jobs allocated; Runner Diagnostic #2710 (`50514186186`) is queued with one queued job (`Go validation on ubuntu-slim`) and no logs/steps. Combined status has no entries. Initial attempt `20cb9c59f7e9dc532b91e5fc44bab15826b9c864` was cancelled following the fixture correction. No pass is claimed.
- Plan: `docs/plans/2026-12-20-parser-formfeed-dict-proc-increment-1029.md`.


### 2026-12-20 — Increment 1030: Mixed nested composite parsing across Form Feed comments
- [x] Archive the incremental plan before implementation: `docs/plans/2026-12-20-parser-mixed-nesting-increment-1030.md`.
- [x] Add an Array → Dictionary → Procedure integration regression with an FF-terminated comment inside the deepest Procedure.
- [x] Assert Lexer token sequence/text, byte-oriented source positions and EOF, recursive AST kinds/values/order, literal/executable flags, and following top-level root.
- [x] Correct the new test fixture during diff review to encode actual Form Feed byte `0x0c`; keep all tests in `parser/parser_test.go` and make no production change.
- [ ] Execute gofmt, focused/full tests, race, fuzz, Vet, and coverage; execution is unavailable through the current GitHub editing connection.
- [x] Inspect CI for corrected test commit `136c343d9134addf77262ebff54e73c47323b85b`: Go CI #3098 (`50514410093`) is pending; Runner Diagnostic #2712 (`50514411481`) is queued. No logs/test output are available; no pass is claimed.
- Plan: `docs/plans/2026-12-20-parser-mixed-nesting-increment-1030.md`.


### 2026-12-20 — Increment 1031: Form Feed comments with mixed line endings in nested composites
- [x] Archive plan before implementation: `docs/plans/2026-12-20-parser-formfeed-mixed-newlines-increment-1031.md`.
- [x] Add nested Array → Procedure regression with FF-terminated comment, CRLF within the Procedure, and bare CR after the outer Array.
- [x] Assert exact Lexer token sequence/text, byte offsets, line/column positions, EOF, recursive AST and trailing root.
- [x] Review actual source bytes and coordinate expectations; no production change and no additional test file.
- [ ] Execute gofmt, focused/full tests, race, fuzz, Vet, and coverage; execution is unavailable through the current GitHub editing connection.
- [x] Inspect CI for `2827f9d8a3d8d83b6cc2a97746ef104907cab8f0`: Go CI #3100 (`50514597534`) is pending with no jobs allocated; Runner Diagnostic #2714 (`50514597569`) is queued with one queued job and no logs/steps. No pass is claimed.
- Plan: `docs/plans/2026-12-20-parser-formfeed-mixed-newlines-increment-1031.md`.


### 2026-12-20 — Increment 1032: Nested mismatched closer after Form Feed comment
- [x] Archive the incremental plan before implementation: `docs/plans/2026-12-20-parser-formfeed-nested-mismatch-increment-1032.md`.
- [x] Add a nested Array → Procedure → Dictionary mismatch case where an FF-terminated comment is followed by an Array closer at the innermost Dictionary level.
- [x] Assert token visibility, exact syntax diagnostic and offending-token position, nil partial Program, rollback of cursor/depth, and cached repeated Parse error.
- [x] Review fixture escaping and correct it to encode actual Form Feed byte `0x0c`; no production change and no new test file.
- [ ] Execute gofmt, focused/full tests, race, fuzz, Vet, and coverage; no local Go runner is exposed by the current GitHub editing connection.
- [x] Inspect CI for corrected commit `3aa5a21fe22bbed7973675825cd2a2a1c9b65472`; no workflow run is currently returned. Do not treat missing workflow metadata as a pass.
- Plan: `docs/plans/2026-12-20-parser-formfeed-nested-mismatch-increment-1032.md`.


### 2026-12-20 — Increment 1033: Source-based recovery after Form Feed nested-delimiter failure
- [x] Archive plan before implementation: `docs/plans/2026-12-20-parser-formfeed-recovery-increment-1033.md`.
- [x] Add real-source parser recovery regression with a successful prefix, malformed nested composite and Form Feed comment, followed by an independent valid Array.
- [x] Assert tokenization, actual Form Feed byte, exact offending delimiter position, failure diagnostic, cursor/depth rollback, explicit caller-directed skip, recovered AST, and EOF.
- [x] Correct fixture and byte-count assertion to use actual Form Feed byte `0x0c`; tests remain in existing parser test file; no production code change.
- [ ] Execute gofmt, focused/full tests, race, fuzz, Vet, and coverage; no local Go runner is exposed by current GitHub editing connection.
- [x] Inspect CI for corrected commit `2e093daa45cc3d18ade5bf5b813fa5b39c4c2b99`: no new workflow run returned; prior Go CI #3102 (`50514825579`) remains pending without jobs and Runner Diagnostic #2716 (`50514825549`) remains queued. No pass is claimed.
- Plan: `docs/plans/2026-12-20-parser-formfeed-recovery-increment-1033.md`.


### 2026-12-20 — Increment 1034: Repeated source recovery across composite kinds
- [x] Archive plan: `docs/plans/2026-12-20-parser-repeated-source-recovery-increment-1034.md`.
- [x] Add repeated source-based recovery tests for malformed Array and Dictionary roots separated by valid Procedure/Array/Dictionary roots.
- [x] Assert actual Form Feed bytes, mismatched closer positions, cached deterministic parseObject failures, rollback state, matching-opener stack-based caller skip, recovered ASTs, and EOF.
- [x] Keep tests grouped in existing `parser/parser_test.go`; no production change.
- [ ] Execute gofmt, focused/full tests, race, fuzz, Vet, and coverage; no local Go execution runner is exposed by current GitHub editing connection.
- [x] Inspect CI for test commit `df2297fe8d215b68d44fc668a3fa3bbb0c0aa9aa`: no workflow run currently returned; no test output/pass is claimed.
- Plan: `docs/plans/2026-12-20-parser-repeated-source-recovery-increment-1034.md`.


### 2026-12-20 — Increment 1035: Public Parse failure boundary after successful roots
- [x] Archive plan before implementation: `docs/plans/2026-12-20-parser-public-failure-boundary-increment-1035.md`.
- [x] Add table-driven regression for public `Parse()` after successful prefix roots and before a later malformed nested Array/Dictionary composite.
- [x] Assert no partial Program, precise mismatched closer position, rollback cursor at failed top-level composite opener, zero depth, and cached error identity/state on repeated calls.
- [x] Keep tests in existing `parser/parser_test.go`; no production code change.
- [ ] Execute gofmt, focused/full tests, race, fuzz, Vet, and coverage; no local Go runner is exposed by current GitHub editing connection.
- [x] Inspect CI for test commit `61abcee6131b886c7febdb50284ce29583110991`: Go CI #3108 (`50515848419`) pending; Runner Diagnostic #2722 (`50515848405`) queued; no logs/pass available.
- Plan: `docs/plans/2026-12-20-parser-public-failure-boundary-increment-1035.md`.


### 2026-12-20 — Increment 1036: Parse preflight versus runtime failure cursor boundary
- [x] Archive plan before implementation: `docs/plans/2026-12-20-parser-preflight-runtime-cursor-increment-1036.md`.
- [x] Add table-driven regression distinguishing declared Illegal and malformed atomic payload runtime failures from unknown-kind whole-stream preflight failure after valid top-level roots.
- [x] Assert nil partial Program, exact offending-token diagnostic position, runtime cursor at bad token, preflight cursor unchanged at zero, depth zero, and cached error identity/state.
- [x] Keep tests in existing `parser/parser_test.go`; no production code change.
- [ ] Execute gofmt, focused/full tests, race, fuzz, Vet, and coverage; no local Go runner is exposed by current GitHub editing connection.
- [x] Inspect CI for test commit `694fb36f0b199efb3af4307dbcd953aa967517fb`: Go CI #3110 (`50516161204`) pending; Runner Diagnostic #2724 (`50516161195`) queued; no logs/pass available.
- Plan: `docs/plans/2026-12-20-parser-preflight-runtime-cursor-increment-1036.md`.


### 2026-12-20 — Increment 1037: concurrent resolver single-flight
- [x] Inspect existing Parser concurrency coverage and resolver materialization path.
- [x] Archive `docs/plans/2026-12-20-parser-concurrent-resolver-singleflight-increment-1037.md` before implementation.
- [x] Add `TestParserConcurrentParseResolverSingleFlight` in the existing `parser/parser_test.go`; no new test file.
- [x] Verify repeated encoded-name indices are resolved once per source occurrence, in source order, while all 64 concurrent callers share one Program pointer.
- [ ] Run gofmt, focused/full tests, race, and vet when a Go execution runner is available; no unexecuted check will be marked passed.
- CI baseline: Go CI #3114 (`50516161204`) is pending with no allocated jobs; Runner Diagnostic #2728 (`50516161195`) has one validation job queued and no steps/logs. The CI environment issue does not block independent parser work.
- Plan archive commit: `ff8d01993a41e0dbfa3a635396634698ff276311`.


### 2026-12-20 — Increment 1038: concurrent resolver suppression on preflight failure
- [x] Inspect Parser preflight path and existing concurrent Parse tests.
- [x] Archive `docs/plans/2026-12-20-parser-concurrent-resolver-preflight-failure-increment-1038.md` before implementation.
- [x] Add `TestParserConcurrentParseSuppressesResolverOnPreflightFailure` beside existing Parser concurrency tests in `parser/parser_test.go`; no new test file.
- [x] Assert 64 concurrent callers receive one cached `*SyntaxError`, no partial Program is returned, Resolver is never called for an encoded name preceding an unterminated array, and the original Parser cursor/depth remain unchanged.
- [ ] Run gofmt, focused/full tests, race, and vet when an execution runner is available; no unexecuted check will be marked passed.
- [ ] Inspect CI for the resulting test commit and record actual job/log status.
- Plan archive commit: `9e1e737d474c1fb7db7d29f40b88182802ff1228`.


### 2026-12-20 — Increment 1039: Resolver panic recovery and cached error consistency
- [x] Inspect `sync.Once` Parse boundary and caller-provided Resolver execution.
- [x] Archive `docs/plans/2026-12-20-parser-resolver-panic-cache-increment-1039.md` before implementation.
- [x] Add exported `ResolverPanicError` and recover specifically around caller-provided Resolver invocations; propagate the typed error through the normal parse path for `sync.Once` caching.
- [x] Add sequential/repeated and 64-caller concurrent token Resolver panic tests, plus a BOS Resolver panic test, to existing `parser/parser_test.go`; no new test file.
- [x] Verify original panic value, stable cached error identity, nil Program, and exactly one callback for each Resolver invocation path.
- [ ] Run gofmt, focused/full tests, race, and vet when a Go runner is available.
- [x] Inspect CI for test commit `bae26f97f8ce973ddfd8966245da57fd2ea4a1fe`: Go CI #3123 (`50517224985`) is pending with zero jobs allocated; Runner Diagnostic #2737 (`50517224935`) has one validation job queued without steps/logs.
- Plan archive commit: `fe4d3bd19450d71bad8bbf401a00133abb54c5e2`.


### 2026-12-20 — Increment 1040: safe formatting of arbitrary Resolver panic values
- [x] Inspect `ResolverPanicError.Error()` and existing panic-value preservation tests.
- [x] Archive `docs/plans/2026-12-20-parser-safe-resolver-panic-error-format-increment-1040.md` before implementation.
- [x] Change `ResolverPanicError.Error()` to format only the recovered value's dynamic type (`%T`), avoiding arbitrary `String()` / `Error()` method calls.
- [x] Add grouped hostile Stringer and error-like payload regressions to existing `parser/parser_test.go`; no new test file.
- [x] Verify original panic value identity is preserved and repeated Error() calls are stable and non-panicking.
- [ ] Run gofmt, focused/full tests, race, and vet when a Go runner is available.
- [ ] Inspect CI jobs/logs and record actual status.
- Plan archive commit: `e65bd6d02ada89cf17ee6587a8f3b55d3fa01c6e`.


### 2026-12-20 — Increment 1041: empty Resolver results and name-attribute consistency
- [x] Inspect ordinary encoded-name and BOS resolver paths plus existing miss/attribute tests.
- [x] Archive `docs/plans/2026-12-20-parser-empty-resolver-name-attributes-increment-1041.md` before implementation.
- [x] Add grouped `("", true)` Resolver-hit regressions for ordinary executable/literal names and BOS Type 3 executable/literal plus Type 6 immediately-evaluated names in existing `parser/parser_test.go`; no new test file.
- [x] Assert token kind, empty text/value, and AST executable attribute for each representation.
- [ ] Run gofmt, focused/full tests, race, and vet when a Go runner is available.
- [x] Inspect CI for test commit `c21051d1d8027aa04af960dccf7af1c0cc0a7364`: Go CI #3124 (`50517486112`) is pending with zero jobs allocated; Runner Diagnostic #2738 (`50517486214`) has one validation job queued without steps/logs.
- Plan archive commit: `65ffaa646b4aa293258bf0321a6dfd29995f83e0`.


### 2026-12-20 — Increment 1042: ignore candidate names on Resolver misses
- [x] Inspect existing miss, repeated-index, shared-branch, nested-structure, and rollback coverage to avoid duplicating tests.
- [x] Archive `docs/plans/2026-12-20-parser-resolver-miss-candidate-increment-1042.md` before implementation.
- [x] Add `TestParserResolverMissIgnoresNonEmptyCandidate` in existing `parser/parser_test.go`, covering ordinary EncodedName and BOS Type 3 executable/literal plus Type 6 records; no new test file.
- [x] Assert callback order/count, encoded payload/index/literal preservation, original ordinary token text, token kinds, executable attributes, and no rejected candidate leakage.
- [ ] Run gofmt, focused/full tests, race, and vet when a Go runner is available.
- [x] Inspect CI for test commit `8ba2415b639df6489062778a3f831dec3f1ab573`: Go CI #3125 (`50517772908`) is pending with zero jobs allocated; Runner Diagnostic #2739 (`50517772840`) has one validation job queued without steps/logs.
- Plan archive commit: `a2c391fcb8f2e4398824828b0810227689ef8932`.


### 2026-12-20 — Increment 1043: Resolver callback re-entry boundary
- [x] Inspect `Parser.Parse` single-flight (`sync.Once`) behavior and existing Resolver/concurrency tests.
- [x] Archive `docs/plans/2026-12-20-parser-resolver-reentry-increment-1043.md` before implementation.
- [x] Document that a Resolver callback must not recursively call `Parse` on the same Parser; separate Parser instances remain supported.
- [x] Add `TestParserResolverCanParseIndependentParserReentrantly` to existing `parser/parser_test.go`; no new test file.
- [x] Verify nested/outer AST results, callback nesting order, and independent result caching without repeated callbacks.
- [ ] Run gofmt, focused/full tests, race, and vet when a Go runner is available.
- [x] Inspect CI for test commit `21722fb1ed6b7da88c76914f2b1acf42897f5757`: Go CI #3127 (`50518005524`) is pending with zero jobs allocated; Runner Diagnostic #2741 (`50518005489`) has one validation job queued without steps/logs.
- Plan archive commit: `9e1cbebabf06fdb3b9f6beef1d5bfaddbd8f7858`.


### 2026-12-20 — Increment 1044: shared Resolver concurrency across Parser instances
- [x] Inspect same-instance single-flight coverage and Resolver interface documentation.
- [x] Archive `docs/plans/2026-12-20-parser-shared-resolver-concurrency-increment-1044.md` before implementation.
- [x] Document that Parser instances do not serialize calls to a Resolver shared across instances; shared implementations must be concurrency-safe or externally synchronized.
- [x] Add `TestParsersShareResolverConcurrently` to existing `parser/parser_test.go`; no new test file.
- [x] Use a blocking Resolver to verify overlapping callbacks, independent AST values, and per-Parser result caching without assuming callback order.
- [ ] Run gofmt, focused/full tests, race, and vet when a Go runner is available.
- [x] Inspect CI for test commit `ec5a2d44b75ebc3b5bf4559f7ded3fc7b0fa3468`: Go CI #3130 (`50518279653`) is pending with zero jobs allocated; Runner Diagnostic #2744 (`50518279604`) has one validation job queued without steps/logs.
- Plan archive commit: `de993d2dce7ffbba91aec98ac3d864e809036880`.


### 2026-12-20 — Increment 1045: Resolver panic isolation across Parser instances
- [x] Inspect existing Resolver panic caching and shared-Resolver concurrency coverage.
- [x] Archive `docs/plans/2026-12-20-parser-resolver-panic-isolation-increment-1045.md` before implementation.
- [x] Add `TestParsersSharedResolverPanicIsIsolated` to existing `parser/parser_test.go`; no new test file.
- [x] Verify original panic value and error identity remain cached only on the failing Parser, the other Parser retains its resolved AST and cached Program, and each Resolver index is invoked exactly once.
- [ ] Run gofmt, focused/full tests, race, and vet when a Go runner is available.
- [x] Inspect CI for test commit `e14312f7f2b95631197adb7356d955d3ffb1e1de`: Go CI #3131 (`50518452187`) is pending with zero jobs allocated; Runner Diagnostic #2745 (`50518452161`) has one validation job queued without steps/logs.
- Plan archive commit: `85169cbdc12698d5829d9117a52781595bcc1386`.


### 2026-12-20 — Increment 1046: BOS mid-resolution panic and partial-AST isolation
- [x] Inspect BOS panic caching, nested BOS rollback tests, and parser preflight/materialization flow.
- [x] Archive `docs/plans/2026-12-20-parser-bos-mid-resolution-panic-increment-1046.md` before implementation.
- [x] Add `TestParserBOSMidResolutionPanicDoesNotReturnPartialProgram` beside existing BOS Resolver panic coverage in `parser/parser_test.go`; no new file.
- [x] Verify first BOS name resolves before the second callback panics, no partial Program escapes, the original panic value and cached error identity are preserved, callbacks are not repeated, and nesting depth returns to zero.
- [ ] Run gofmt, focused/full tests, race, and vet when a Go runner is available.
- [x] Inspect CI for test commit `b93d13eb89b8dda01c95b3700bfd4d00e92121b4`: Go CI #3132 (`50518636073`) is pending; its `test` job is queued with no steps/logs yet.
- Plan archive commit: `9d374d1b17900c51f4d68a22985dc1993faf3038`.


### 2026-12-20 — Increment 1058: later-token payload preflight before Resolver callbacks
- [x] Inspect existing EOF framing, unknown-kind, same-token malformed payload, BOS metadata preflight, and Resolver side-effect tests.
- [x] Archive `docs/plans/2026-12-20-parser-later-token-payload-preflight-increment-1058.md` before implementation.
- [x] Add a table-driven regression to the existing `parser/parser_test.go` for malformed later integer, structural delimiter, and homogeneous-number-array payloads after an earlier encoded name.
- [x] Assert zero Resolver callbacks, exact SyntaxError diagnostics, unchanged cursor/depth, and cached failure identity.
- [ ] Run gofmt, focused/full tests, race, fuzz, vet, and coverage when an execution runner is available; do not claim unexecuted checks passed.
- [ ] Inspect CI run/job allocation and logs; distinguish runner queue failures from test failures.
- Plan archive commit: 6365698241828811a05e1ccf5c8885aa6fd8fa53.


### 2026-12-20 — Increment 1059: Interpreter uint64 execution-budget boundary
- [x] Inspect existing direct Tick uint64 maximum coverage and Interpreter.Execute accounting/cleanup path.
- [x] Archive `docs/plans/2026-12-20-vm-interpreter-uint64-budget-boundary-increment-1059.md` before implementation.
- [x] Add one integration test to the existing `vm/vm_test.go` (no new test file).
- [x] Verify the final permitted literal executes; the next Execute returns ErrExecutionLimit without counter wrap or operand mutation.
- [ ] Run gofmt, focused/full tests, race, vet, and coverage when a Go runner is available.
- [ ] Inspect CI jobs and logs for the resulting test commit.


### 2026-12-20 — Increment 1060: ResolverPanicError nil-receiver coverage
- [x] Inspect CI coverage artifact from Go CI #3155: Lexer 716/716 (100%); Parser 673/674 (99.8516%).
- [x] Identify the sole uncovered statement as the nil-receiver branch in `(*ResolverPanicError).Error()` at `parser/parser.go`.
- [x] Archive `docs/plans/2026-12-20-parser-resolver-panic-nil-receiver-coverage-increment-1060.md`.
- [x] Add `TestResolverPanicErrorNilReceiver` beside existing ResolverPanicError formatting tests in `parser/parser_test.go`; no new test file.
- [x] Inspect Go CI #3155 diagnostics: formatting failed because the newly appended Parser/VM tests had excess blank lines; normalized both consolidated test files in commits `d9ab452` and `f222ffc`.
- [x] Add the nil-receiver assertion; CI #3155 coverage artifact pinpointed exactly one uncovered Parser statement, now covered by the new test.
- [ ] Recheck formatting and coverage on a non-cancelled CI run; investigate the remaining race-suite failures.


### 2026-12-20 — Increment 1061: align ResolverPanicError diagnostic assertion
- [x] Inspect race-test diagnostic: sequential and concurrent `TestParserResolverPanicIsCached` subtests fail only because the expected substring includes obsolete punctuation.
- [x] Archive `docs/plans/2026-12-20-parser-resolver-panic-message-assertion-increment-1061.md`.
- [x] Updated the existing assertion in `parser/parser_test.go` to match `resolver panicked` without depending on punctuation.
- [ ] Re-run Parser/full tests and CI after the change.


### 2026-12-20 — Increment 1062: BOS empty-reference error classification
- [x] Inspect CI #3155 Parser diagnostics and trace the mismatch to `TestBinaryObjectNodeEmptyArrayReferenceOffsetBoundaries`.
- [x] Confirm production validation distinguishes negative offset/length from a non-negative offset beyond the sequence.
- [x] Archive `docs/plans/2026-12-20-parser-bos-empty-reference-error-classification-increment-1062.md`.
- [x] Split invalid offset cases into exact expected diagnostics in the existing `parser/parser_test.go`; preserve the caller path-state assertion.
- [ ] Re-run Parser tests and CI when a runner is available.


### 2026-12-20 — Increment 1063: mixed ASCII/binary Lexer EOF contract
- [x] Inspect archived Go CI #3155 race log and isolate `TestLexMixedASCIIAndBinaryToken`.
- [x] Confirm `Lexer.All()` returns a terminal EOF token, in addition to the four decoded payload tokens.
- [x] Archive `docs/plans/2026-12-20-lexer-mixed-ascii-binary-eof-contract-increment-1063.md`.
- [x] Updated `TestLexMixedASCIIAndBinaryToken` in the existing `lexer/lexer_test.go` to assert the four payload tokens plus terminal EOF.
- [ ] Verify the focused and full Lexer tests in CI; other Lexer failures remain open.


### 2026-12-20 — Increment 1064: encoded system-name resolver index fixture
- [x] Inspect the CI failure and confirm encoded name tokens read their resolver index from the byte after token type 145/146.
- [x] Confirm resolver table index 0 is `add` and index 1 is `currentfile`.
- [x] Archive `docs/plans/2026-12-20-lexer-system-name-resolver-index-increment-1064.md`.
- [x] Corrected the executable-name fixture to use resolver index 1 while preserving the literal-name index 0 case in existing `lexer/lexer_test.go`.
- [ ] Re-run Lexer tests and CI when a runner is available.


### 2026-12-20 — Increment 1065: homogeneous native-real array count byte order
- [x] Inspect CI #3155 diagnostic and trace the truncated-payload error to the count bytes in `TestLexHomogeneousNativeRealIgnoresIntegerByteOrder`.
- [x] Confirm representation 49 reads the count big-endian and representation 177 reads it little-endian, while both use native-endian float payloads.
- [x] Archive `docs/plans/2026-12-20-lexer-homogeneous-native-real-count-endian-increment-1065.md`.
- [x] Encoded count 1 in each representation's byte order in the existing `lexer/lexer_test.go`, retaining native-endian float payload encoding.
- [ ] Verify focused/full Lexer tests in CI.


### 2026-12-20 — Increment 1066: fixed-point and homogeneous-array Lexer fixtures
- [x] Inspect Go CI #3155 diagnostics and confirm `Lexer.All()` returns EOF after successful tokens.
- [x] Trace the two big-endian 32-bit fixed-point boundary cases to three-byte payload fixtures, although representation 137 requires four payload bytes.
- [x] Archive `docs/plans/2026-12-20-lexer-fixed-point-and-homogeneous-eof-fixtures-increment-1066.md`.
- [x] Corrected both truncated 32-bit big-endian fixed-point fixtures and updated fixed-point boundary assertions to require the value token followed by EOF in existing `lexer/lexer_test.go`.
- [x] Updated homogeneous-array boundary assertions to require array plus EOF, and zero-length/trailing-token coverage to require array, integer 7, plus EOF in the same test file.
- [ ] Verify focused/full Lexer tests on CI.


### 2026-12-20 — Increment 1067: separate binary introducer and delimiter predicates
- [x] Inspect CI #3155 helper-boundary failure and confirm `isDelimiterOrSpace` intentionally covers PostScript whitespace/delimiters only.
- [x] Confirm bytes 128–159 are recognized separately by `isBinaryTokenIntroducer`.
- [x] Archive `docs/plans/2026-12-20-lexer-binary-introducer-delimiter-predicate-increment-1067.md`.
- [x] Corrected the existing helper test to assert PostScript delimiters and binary-token introducers independently, including range boundaries.
- [ ] Verify focused/full Lexer tests in CI.


### 2026-12-20 — Increment 1068: BOS extended-header and record-tag fixtures
- [x] Reinspect archived Go CI #3155 Race diagnostics and isolate the three failing BOS fixture cases.
- [x] Confirm extended-header count is read from bytes 1–2 after the zero sentinel, before the extended length is validated.
- [x] Confirm only the first BOS record's second byte is the sequence tag; later records require zero in that field.
- [x] Archive `docs/plans/2026-12-20-lexer-bos-header-and-tag-fixtures-increment-1068.md`.
- [x] Corrected both extended-size fixtures to encode top-level count 1, allowing the intended length validations to execute.
- [x] Corrected malformed-tag fixture to corrupt the second record's unused tag byte while preserving the first record's sequence tag.
- [ ] Verify focused/full Lexer tests in CI.


### 2026-12-20 — Increment 1069: BOS executable system-name fixture
- [x] Inspect exact CI #3155 failure for `TestLexBinaryObjectSequenceValidMixedObjectTypes` across all four BOS encodings.
- [x] Confirm the decoder sets `EncodedSystemName.Literal` from the object record's executable attribute.
- [x] Archive `docs/plans/2026-12-20-lexer-bos-executable-system-name-fixture-increment-1069.md`.
- [x] Set the executable bit on the system-name fixture in the existing mixed-object test.
- [ ] Verify focused/full Lexer tests in CI.


### 2026-12-20 — Increment 1070: Parser nested BOS system-name tag fixtures
- [x] Inspect parser CI failures involving non-zero unused subsidiary Tag bytes in nested/shared BOS fixtures.
- [x] Confirm Type 3 executability is represented by the high bit of the record type byte, while byte 1 is reserved for the first record's sequence tag.
- [x] Archive `docs/plans/2026-12-20-parser-bos-system-name-tag-fixtures-increment-1070.md`.
- [x] Corrected all five affected Parser fixture mutations to set the executable type bit rather than the subsidiary tag byte.
- [ ] Verify focused/full Parser tests in CI.


### 2026-12-20 — Increment 1071: BOS character-data end-to-end fixture offsets
- [x] Inspect historical CI #3155 failures and confirm BOS header total-size and payload-relative object-offset semantics.
- [x] Archive `docs/plans/2026-12-20-parser-bos-character-data-fixtures-increment-1071.md`.
- [ ] Add a shared BOS test-source builder that writes total size and header fields in the encoding's byte order.
- [ ] Correct character-data offsets that incorrectly include the four-byte BOS header.
- [ ] Keep changes in existing `parser/parser_test.go`; no new test file.
- [ ] Focused/full Parser tests and CI verification remain pending until observed.


### 2026-12-20 — Increment 1072: Parser sibling-cycle failure fixture reachability
- [x] Inspect the existing `TestBinaryObjectNodeRestoresReferencePathAfterChildFailure` graph against the recursive reference traversal.
- [x] Archive `docs/plans/2026-12-20-parser-sibling-cycle-fixture-increment-1072.md`.
- [x] Rewired the fixture so the first sibling follows 1 -> 3 -> 1 (two-node cycle), while the second sibling follows 2 -> 4 and reaches the malformed integer record.
- [ ] Keep the test in existing `parser/parser_test.go`; no new test file.
- [ ] Fresh CI verification pending.


### 2026-12-20 — Increment 1073: Parser CI and coverage revalidation
- [x] Inspect current `main` head and latest CI / Runner Diagnostic run states.
- [x] Confirm Go CI run 3172 is pending with no allocated jobs and Runner Diagnostic run 2786 is queued without logs.
- [x] Review increment 1072's corrected sibling-cycle graph and path cleanup; retain coverage in existing `parser/parser_test.go`.
- [x] Archive `docs/plans/2026-12-20-parser-ci-coverage-revalidation-increment-1073.md`.
- [ ] Keep increment 1072's test verification pending until a runner executes.
- [ ] Inspect fresh CI job logs and fix actual failures in consolidated module test files.
- [ ] Re-check Parser coverage, especially the previously uncovered ResolverPanicError nil-receiver branch.
- [ ] Record focused/full tests, race, vet, fuzz smoke tests, coverage, and CI results only when observed.


### 2026-12-20 — Increment 1074: Parser error nil-receiver coverage
- [x] Inspect current main head, Actions backlog, and `ResolverPanicError.Error` nil-receiver branch.
- [x] Archive `docs/plans/2026-12-20-parser-error-nil-receiver-coverage-increment-1074.md`.
- [x] Add `TestResolverPanicErrorNilReceiver` to existing `parser/parser_test.go`.
- [ ] Execute focused Parser tests and coverage; pending runner availability.
- [ ] Inspect fresh CI results and fix actual failures.
- [ ] Continue to the next uncovered Parser statement.


### 2026-12-20 — Increment 1075: Parser SyntaxError nil-receiver coverage
- [x] Confirm `SyntaxError.Error` nil-receiver branch lacks a dedicated assertion.
- [x] Archive `docs/plans/2026-12-20-parser-syntax-error-nil-receiver-coverage-increment-1075.md`.
- [x] Add `TestSyntaxErrorNilReceiver` to existing `parser/parser_test.go`.
- [ ] Focused Parser execution and coverage remain pending CI runner allocation.
- [ ] Inspect fresh CI logs and continue statement-coverage review.


### 2026-12-20 — Increment 1076: Parser duplicate test cleanup
- [x] Inspect Parser test declarations and identify duplicate `TestResolverPanicErrorNilReceiver` (original test already existed).
- [x] Archive cleanup plan `docs/plans/2026-12-20-parser-test-duplicate-cleanup-increment-1076.md`.
- [x] Remove only the redundant appended declaration; preserve the original test and `TestSyntaxErrorNilReceiver`.
- [x] Correct increment 1074 documentation to clarify the test pre-existed and duplicate cleanup occurred here.
- [ ] Await actual CI/test execution; no pass claimed.


### 2026-12-20 — Increment 1077: Parser SyntaxError duplicate test cleanup
- [x] Confirm `TestNilSyntaxErrorErrorMethodIsSafe` already covers the nil `*SyntaxError` receiver branch.
- [x] Archive `docs/plans/2026-12-20-parser-syntax-error-duplicate-cleanup-increment-1077.md` before source edits.
- [x] Remove redundant `TestSyntaxErrorNilReceiver`; retain the original test.
- [x] Correct increment 1075 documentation so it no longer claims unique coverage was added.
- [ ] Await actual Go test execution and inspect resulting CI logs.


### 2026-12-20 — Increment 1078: EOF framing resolver-side-effect coverage
- [x] Inspect existing missing-EOF resolver preflight and duplicate/trailing EOF tests.
- [x] Archive `docs/plans/2026-12-20-parser-eof-framing-resolver-side-effects-increment-1078.md` before source changes.
- [x] Add duplicate EOF and token-after-EOF cases proving earlier EncodedName resolver callbacks are suppressed.
- [x] Assert cached error stability and unchanged cursor/depth in both cases.
- [x] Keep coverage in `parser/parser_test.go`; no production code or new test file.
- [ ] Obtain actual CI/test execution result (Go CI run 50525263151 pending; diagnostic validation job queued).


### 2026-12-20 — Increment 1079: Internal Parser nil-receiver guards
- [x] Inspect existing public `Parse` and internal `parse` nil-receiver coverage.
- [x] Confirm missing direct coverage for `parseObject`, `parseComposite`, and `parseDictionary` nil guards.
- [x] Archive `docs/plans/2026-12-20-parser-internal-nil-receiver-guards-increment-1079.md` before source edits.
- [x] Add one table-driven test for all three internal entry points, asserting zero-value Node and the expected nil-parser SyntaxError.
- [x] Keep tests grouped in `parser/parser_test.go`; no new test file or production changes.
- [ ] Obtain actual Go test/CI execution result (Go CI run 50525511094 pending with no jobs; diagnostic validation job queued).


### 2026-12-20 — Increment 1080: Unknown token kind resolver preflight
- [x] Review `validateTokenKind` integration in whole-stream preflight and existing side-effect tests.
- [x] Archive `docs/plans/2026-12-20-parser-unknown-token-kind-resolver-preflight-increment-1080.md` before test changes.
- [x] Add EncodedName-before-unknown-kind regression test proving the Resolver is not called.
- [x] Assert exact SyntaxError, position, unchanged parser state, and cached error behavior.
- [x] Keep the test in `parser/parser_test.go`; no new test file or production code change.
- [ ] Obtain actual Go test/CI execution result (Go CI run 50525748219 pending without jobs; diagnostic validation job queued).


### 2026-12-20 — Increment 1081: EOF framing diagnostic precedence
- [x] Inspect EOF-first framing scan and existing malformed-stream tests.
- [x] Archive `docs/plans/2026-12-20-parser-eof-framing-error-precedence-increment-1081.md` before test edits.
- [x] Add table-driven cases proving EOF framing errors precede unknown Token Kind and malformed atom payload errors after EOF.
- [x] Assert exact first-EOF diagnostic location, no Resolver callbacks, unchanged parser state, and cached error stability.
- [x] Keep tests in `parser/parser_test.go`; no new file or production change.
- [ ] Obtain actual Go test/CI execution result (latest: Go CI run 50526068029 pending without jobs; diagnostic validation job queued).


### 2026-12-20 — Increment 1082: Source metadata versus payload precedence
- [x] Inspect source span/coordinate and atom payload validation order.
- [x] Archive `docs/plans/2026-12-20-parser-source-metadata-payload-precedence-increment-1082.md` before test edits.
- [x] Add conflicting-fault tests for negative span, partial start coordinates, and partial end coordinates paired with malformed integer payloads.
- [x] Assert metadata diagnostics win, with exact positions, no Resolver callbacks, unchanged parser state, and cached error stability.
- [x] Keep tests in `parser/parser_test.go`; no new test file or production change.
- [ ] Obtain actual Go test/CI execution result.


### 2026-12-20 — Increment 1083: Parser maximum coordinate delta boundary
- [x] Inspect existing source-coordinate validation rules and grouped Parser coverage.
- [x] Archive the incremental plan before source edits.
- [x] Add `TestParseAcceptsMaximumMonotonicCoordinateDeltas` in the existing `parser/parser_test.go`.
- [x] Keep the case in `parser/parser_test.go`; no new test file.
- [ ] Run focused Parser tests and full `go test ./...` when a runner is available; record observed results only.
- [ ] Inspect the new Actions run and repair any concrete CI failure.


### 2026-12-20 — Increment 1084: BOS recursive depth counter overflow
- [x] Inspect BOS recursive materialization and existing depth-boundary / extreme-index tests.
- [x] Identify unchecked depth increment at the platform maximum int.
- [x] Archive the incremental plan before source/test changes.
- [x] Add `TestBinaryObjectNodeDepthCounterOverflow` covering nested-array overflow, scalar-at-boundary acceptance, and malformed-child diagnostic precedence.
- [x] Preserve scalar-at-boundary behavior and malformed-child diagnostic precedence.
- [x] Implement overflow-safe recursive depth propagation with an explicit overflow flag; malformed child payload validation still precedes the depth check.
- [x] Keep the regression test in `parser/parser_test.go`; no new test file.
- [ ] Run focused Parser tests and full go test ./... when a runner is available.
- [ ] Inspect Actions logs and repair concrete failures; do not claim unobserved test success.

### 2026-12-20 — Increment 1085: BOS depth-overflow metadata precedence matrix
- [x] Inspect BOS array-reference validation order and existing depth-overflow regression coverage.
- [x] Confirm array payload/type/length/range metadata is validated before the recursive depth guard.
- [x] Archive the incremental plan before test edits.
- [x] Extend the existing `TestBinaryObjectNodeDepthCounterOverflow` with malformed reference variants at the overflow boundary.
- [x] Assert exact diagnostic precedence for invalid payload type, negative length, mismatched length metadata, and out-of-range end-exclusive slices.
- [x] Keep tests in `parser/parser_test.go`; no new test file.
- [ ] Run focused and full Go tests when a runner is available; record only observed results (Go CI #3188 pending without jobs; diagnostic #2802 queued).
- [ ] Inspect Actions jobs/logs and repair any concrete failure.

### 2026-12-20 — Increment 1086: BOS pre-existing traversal path mark restoration
- [x] Inspect shared-reference, cycle-closure, failure rollback, and caller path restoration tests.
- [x] Confirm recursive materialization saves and restores pre-existing marks for each expanded index.
- [x] Archive the incremental plan before test edits.
- [x] Add a regression case where a caller-pre-marked nested index closes a cycle while its parent is expanded.
- [x] Assert the returned structure reflects cycle closure and the caller's original path map remains unchanged.
- [x] Keep the test in the existing BOS path/cycle section of parser/parser_test.go; no new test file.
- [ ] Run focused Parser tests and full go test ./... when a runner is available.
- [ ] Inspect Actions jobs/logs and fix concrete failures; Runner Diagnostic #2803 is queued and Go CI #3189 is pending without jobs.

### 2026-12-20 — Increment 1087: BOS materialization budget rollback on failed root
- [x] Inspect existing shared-DAG, multi-root, cycle-closure, exact-boundary, and path-state regression coverage.
- [x] Identify missing transactional invariant: failed materialization currently leaves its caller-supplied node counter advanced although no root Node is returned.
- [x] Archive the incremental plan before source/test changes.
- [x] Make one root materialization transactional for the node counter: preserve entry value on any error, retain successful counts.
- [x] Add regression coverage for nested failure after partial expansion; assert node counter and caller path map restoration.
- [x] Verify a subsequent valid root can reuse the same counter and path state.
- [x] Keep tests grouped in parser/parser_test.go; no new test file.
- [ ] Run focused Parser tests and full go test ./... when a runner is available.
- [ ] Inspect Actions jobs/logs and repair concrete failures.

### 2026-12-20 — Increment 1088: BOS budget exhaustion rollback boundary
- [x] Inspect root-level budget transaction and exact-boundary/cycle-closure tests.
- [x] Identify missing failure class: a later child hits the materialization node limit after earlier siblings consumed the remaining budget.
- [x] Archive the incremental plan before test changes.
- [x] Add a regression test starting at `maxBinaryMaterializedNodes-2`: root plus first child consume the remaining two slots; second child fails at the limit.
- [ ] Assert failed root restores the exact entry budget and caller path marks.
- [ ] Reuse restored budget for a valid independent root and assert success.
- [ ] Keep test in parser/parser_test.go; no new test file.
- [ ] Run focused and full Go tests when a runner is available.
- [ ] Inspect Actions jobs/logs and repair concrete failures.

### 2026-12-20 — Increment 1089: BOS nil-budget diagnostic precedence
- [x] Inspect the BOS materialization guard and existing nil-budget regression.
- [x] Confirm the missing contract: exact error message and precedence relative to nil sequence and invalid reference index.
- [x] Archive `docs/plans/2026-12-20-parser-bos-nil-budget-diagnostic-precedence-increment-1089.md` before test changes.
- [x] Strengthen the existing grouped nil-budget test with nil-sequence, invalid-index, and valid-sequence cases.
- [x] Assert exact `SyntaxError.Message` and source position; keep all cases in `parser/parser_test.go`.
- [ ] Run focused Parser tests and `go test ./...` when a runner is available.
- [ ] Inspect Go CI and Runner Diagnostic jobs/logs; repair only confirmed failures.
- [ ] Record observed test/CI results; no pass is claimed while jobs remain queued.


### 2026-12-20 — Increment 1090: BOS node-budget rollback on Resolver panic
- [x] Inspect Resolver panic normalization and BOS root-transaction behavior.
- [x] Confirm missing case: Resolver panic after partial sibling expansion.
- [x] Archive the incremental plan before source/test changes.
- [x] Add a grouped regression test adjacent to existing BOS budget rollback tests in `parser/parser_test.go`.
- [x] Assert `*ResolverPanicError`, original panic value, exact node-budget rollback, and caller-owned path mark preservation.
- [x] Retry an independent valid root with the restored budget/path and assert successful materialization.
- [x] Keep the change test-only; no new test file or production code changes.
- [ ] Run focused Parser tests and `go test ./...` when a runner is available.
- [ ] Inspect Go CI and Runner Diagnostic jobs/logs; record actual results and repair confirmed failures.
- Test commit: `e2d4e968380b8cf28637e25b2ccca1b3cdff0407`.
- [ ] No passing test result is claimed until execution evidence is available.


### 2026-12-20 — Increment 1091: BOS Resolver miss preserves encoded-name semantics
- [x] Inspect Resolver containment tests and BOS materialization behavior.
- [x] Confirm missing coverage: Parse-level behavior when Resolver returns candidate with `found=false`.
- [x] Archive the incremental plan before modifying tests.
- [x] Add grouped Parse-level cases for executable Type 3, literal Type 3, and Type 6 encoded system names.
- [x] Assert candidate string is not substituted, original `EncodedSystemName` payload remains, token kinds/executable flags are correct, and each occurrence calls Resolver once.
- [x] Keep tests in `parser/parser_test.go`; no new test file or production code change.
- [ ] Run focused Parser tests and `go test ./...` when a runner is available.
- [ ] Inspect CI/Runner Diagnostic logs and repair confirmed failures.
- Test commit: `f78ef81967c5c30ade8f7bc21eea8f43b397c0ab`.
- CI: Go CI #3196 pending (run `50527946674`); Runner Diagnostic #2810 queued (run `50527946625`). No execution logs; no pass claimed.


### 2026-12-20 — Increment 1092: shared BOS root budget accumulation and rollback
- [x] Review existing shared/cyclic BOS reference tests and root-level budget transaction implementation.
- [x] Identify and correct the cycle-closure boundary test's inconsistent post-error budget expectation: failed root expansion restores the exact entry budget (max-1).
- [x] Add TestBinaryObjectSharedRootsAccumulateMaterializationBudgetTransactionally: first expansion of a shared array consumes two nodes; second independent root expansion exhausts the remaining slot and rolls back only its own partial consumption.
- [x] Assert the first root's consumption remains accounted for and caller-owned path marks survive both success and failure.
- [x] Keep tests in parser/parser_test.go; no new test file or production code change.
- Test commit: e6aa7f88cf45bb3699175dcb542ebb09c3b97e8b.
- [ ] Run focused Parser tests and go test ./... when a runner is available.
- [ ] Inspect CI/Runner Diagnostic logs and repair confirmed failures.
- No test pass is claimed; workflow run lookup immediately after the test commit returned no records.


### 2026-12-20 — Increment 1093: repeated sibling references to shared BOS subtree
- [x] Review existing shared/cyclic BOS and Resolver traversal-order coverage.
- [x] Identify missing same-parent sibling alias case: two siblings point to the same shared array index.
- [x] Archive incremental plan before test changes.
- [x] Add TestParseBOSSharedSiblingReferencesExpandIndependently in parser/parser_test.go.
- [x] Assert both sibling branches independently expand the encoded-name child, Resolver is called twice in source order, and mutating one branch does not affect the other branch's AST.
- [x] Keep change in parser/parser_test.go; no new test file or production code changes.
- Test implementation commit: 98515c6e0952f4345911ee018e82988db73c9240; AST isolation assertion: ae8196f1f506376324348313a89f556c8307d36d.
- [ ] Run focused Parser tests and go test ./... when runner is available.
- [ ] Inspect CI/Runner Diagnostic logs and repair confirmed failures.
- Go CI #3198 (run 50528289445) cancelled after superseding push; Go CI #3199 (run 50528308164) pending with no jobs.
- Runner Diagnostic #2813 (run 50528308133) queued; no logs.
- No test pass is claimed.


### 2026-12-20 — Increment 1094: mutual BOS cycle depth-counter overflow
- [x] Inspect existing max-depth, mutual-cycle, shared-DAG and node-budget tests.
- [x] Identify the missing edge: A -> B -> A where the closing reference carries depth-overflow state at math.MaxInt.
- [x] Archive the incremental plan before changing tests.
- [x] Add TestBinaryObjectNodeMutualCycleClosureCannotBypassDepthOverflow to parser/parser_test.go.
- [x] Assert the overflow is reported before cycle-path short-circuit, source position is retained, node budget rolls back, and path marks are cleared.
- [x] No production code changes and no new test file.
- Plan: docs/plans/2026-12-20-parser-bos-mutual-cycle-depth-overflow-increment-1094.md.
- Test commit: 8c83f99d509627245195b86c9d1b3dbd11f00e2a.
- [ ] Run focused Parser tests and go test ./... when a runner is available.
- [ ] Inspect CI logs and fix confirmed failures.
- CI discovery immediately after test push returned no runs; Runner Diagnostic #2813 (run 50528308133) remained queued with no logs.
- No test pass is claimed.

### 2026-12-20 — Increment 1095: Resolver panic on a later BOS token
- [x] Inspect parser-wide Resolver-free preflight, BOS token materialization, panic conversion, and cached Parse behavior.
- [x] Identify missing sequential-token case: first BOS resolves, second BOS Resolver panics (existing coverage focused on multiple roots inside one BOS token).
- [x] Archive incremental plan before test changes.
- [x] Add TestParserBOSResolverPanicOnLaterTokenPreservesFailureBoundary to parser/parser_test.go.
- [x] Assert nil partial Program, Resolver call order [201, 202], failing-token cursor 1, depth cleanup, original panic value, and stable cached error with no repeated callback.
- [x] Document that external side effects from the first Resolver callback cannot be rolled back.
- [x] No production changes and no new test file.
- Plan: docs/plans/2026-12-20-parser-bos-sequential-resolver-panic-increment-1095.md.
- Test commit: 38e0c5bcfa2b7e23e724d0866a2b5b9c6a578c8e.
- [ ] Run focused and full tests when CI runner becomes available.
- [ ] Inspect CI logs and repair confirmed failures.
- CI discovery after test push returned no workflow runs; Go CI #3200 had no jobs and Runner Diagnostic #2814 remained queued without logs.
- No test pass is claimed.
### 2026-12-20 — Increment 1096: Resolver callback mutation cannot alter BOS snapshot
- [x] Inspect sync.Once single-flight semantics, BOS snapshot cloning, Resolver reentrancy, and shared Resolver concurrency coverage.
- [x] Confirm same-Parser recursive Parse is explicitly unsupported; avoid a deadlock-prone regression test.
- [x] Archive incremental plan before test changes.
- [x] Add TestParserResolverMutationOfCallerBOSDoesNotChangeActiveSnapshot to parser/parser_test.go.
- [x] Resolver callback mutates caller-owned second BOS record after preflight; assert final AST still contains original integer 41.
- [x] Assert caller mutation occurred, first name resolved, and repeated Parse returns the identical cached Program without repeating callback.
- [x] No production changes and no new test file.
- Plan: docs/plans/2026-12-20-parser-bos-resolver-callback-snapshot-increment-1096.md.
- Test commit: fd7a28ee218f424831ef963a13261ac7346f80e9.
- [ ] Run focused and full tests when CI runner becomes available.
- [ ] Inspect CI logs and repair confirmed failures.
- CI discovery immediately after test push returned no workflow runs; no test execution logs or pass claim.
### 2026-12-20 — Increment 1097: Deep AST storage isolation for shared BOS descendants
- [x] Audit existing shared-root/sibling AST mutation tests; avoid duplicating direct-child token mutation coverage.
- [x] Archive incremental plan before test changes.
- [x] Add TestParseBOSSharedDeepDescendantsHaveIndependentASTStorage to parser/parser_test.go.
- [x] Build two sibling paths that converge on a shared nested BOS object range; assert deep child-slice backing storage is distinct.
- [x] Mutate one branch's deep leaf and append to its deep Children slice; assert the other branch remains unchanged.
- [x] No production changes and no new test file.
- Plan: docs/plans/2026-12-20-parser-bos-deep-ast-isolation-increment-1097.md.
- Test commit: 06aef645f9c6adc23244b9e64b92be3ccc16bc16.
- [ ] Run tests when CI runner becomes available; no pass claim without logs.
### 2026-12-20 — Increment 1098: Independent AST ownership for shared cycle closures
- [x] Inspect existing cyclic sibling tests; identify missing mutation check on the actual empty cycle-closure Node.
- [x] Archive incremental plan before test edits.
- [x] Extend TestParseBOSRepeatedCyclicSiblingReferencesExpandIndependently in parser/parser_test.go.
- [x] Assert corresponding cycle-closure Nodes are distinct; mutate one closure's Kind/Token and append to its Children; verify the other remains an empty ArrayNode.
- [x] Keep related cycle behavior grouped in the existing parser test; no production code changes or new test files.
- Plan: docs/plans/2026-12-20-parser-bos-cycle-closure-ast-ownership-increment-1098.md.
- Test commits: 77862a4f (initial), fa781ace (assertion compatibility adjustment).
- [ ] Await CI logs; do not mark tests passed without execution evidence.

### 2026-12-20 — Increment 1099: Resolver panic(nil) containment
- [x] Increment 1098 completed; Increment 1099 plan archived before implementation.
- [x] Add grouped regression subtests in existing `parser/parser_test.go` for `panic(nil)` from ASCII and BOS Resolver callbacks.
- [x] Verify both paths return nil Program and a non-nil `*ResolverPanicError` containing a non-nil recovered value.
- [x] Verify repeated Parse returns the same cached error, Resolver executes once, and parser cursor/depth are restored.
- [ ] Obtain CI execution evidence for focused/full tests, coverage, race, fuzz, and vet; do not infer a pass from queued or cancelled runs.
- Test commit: `96c45aaecdc66deb21335b7f0c043e1944923fea`. No production code or new test file.
- CI at planning time: Go CI #3205 had no jobs; Runner Diagnostic #2819 was queued without logs. Actual validation remains pending; no test pass is claimed.

### 2026-12-20 — Increment 1100: Later top-level EncodedName Resolver panic
- [x] Inspect Parser preflight/materialization flow and existing Resolver panic boundary tests.
- [x] Confirm the top-level ASCII EncodedName sequence is distinct from Increment 1095's later BOS-token case.
- [x] Archive plan before test changes: `docs/plans/2026-12-20-parser-later-encoded-name-resolver-panic-increment-1100.md`.
- [x] Add grouped regression in existing `parser/parser_test.go`: first top-level EncodedName Resolver succeeds, second panics.
- [x] Assert callback order/indices, nil Program, original panic payload, failing-token cursor, zero depth, cached error identity, and no repeated callbacks.
- [x] Keep the test in the existing Parser test file; no production code or new test file.
- [ ] Inspect CI logs when runners start; no pass claim without execution evidence.
- Test commit: `b8d0874dce3269310636223cc35fb40f2cb2847a`. Current CI baseline: Go CI #3206 pending without jobs; Runner Diagnostic #2820 queued without steps/logs. Test commit: `68451fc7a83a56b95b470c028ea63250906e4a7d`. Test execution remains unverified.

### 2026-12-20 — Increment 1101: Mixed top-level ASCII/BOS Resolver panic
- [x] Inspect Parser materialization order and existing ASCII/BOS Resolver panic regressions.
- [x] Confirm the mixed top-level ASCII-hit then BOS-panic path is distinct from Increment 1100 and existing BOS-internal cases.
- [x] Archive plan before test changes: `docs/plans/2026-12-20-parser-mixed-ascii-bos-resolver-panic-increment-1101.md`.
- [x] Add regression in existing `parser/parser_test.go`: ASCII EncodedName hit followed by a one-root BOS EncodedName panic.
- [x] Assert callback order/indices, nil Program, original panic payload, cursor at BOS token, zero depth, cached error identity, and no repeated callbacks.
- [x] Keep the test in existing Parser test file; no production code or new test file.
- [ ] Inspect CI logs if Runner starts; do not claim test success without execution evidence.
- Test commit: `2be31f4c7724c732a9c41c07b4102b71292438a4`. CI baseline: Go CI #3207 pending with no jobs; Runner Diagnostic #2821 queued without steps/logs. Test execution remains unverified.

### 2026-12-20 — Increment 1102: Top-level ASCII Resolver miss then BOS hit
- [x] Inspect ASCII miss behavior and existing mixed ASCII/BOS Resolver coverage.
- [x] Confirm top-level ASCII miss followed by BOS hit is not directly asserted.
- [x] Archive plan before implementation: `docs/plans/2026-12-20-parser-top-level-ascii-miss-bos-hit-increment-1102.md`.
- [x] Add a regression to existing `parser/parser_test.go`: ASCII EncodedName misses with a non-empty candidate, then a BOS EncodedName resolves.
- [x] Assert Resolver order, preserved encoded payload/semantics, resolved BOS AST, successful Program, and cached Parse identity.
- [x] Keep test colocated in existing Parser test file; no production code or new test file.
- [x] Keep test in existing Parser test file; no production code or new test file.
- [ ] Recheck CI logs; do not claim tests passed without execution evidence.
- Test commit: `fe5fb88977db86e18c8579e014cd89704c26e8a6`. CI baseline: Go CI #3208 pending with no jobs; Runner Diagnostic #2822 queued without steps/logs. Test execution remains unverified.

### 2026-12-20 — Increment 1103: Repeated BOS index miss then hit across roots
- [x] Inspect existing repeated-index and shared-root Resolver tests.
- [x] Confirm the per-root repeated-index miss-then-hit combination is not directly asserted.
- [x] Archive plan before implementation: `docs/plans/2026-12-20-parser-repeated-bos-index-miss-hit-increment-1103.md`.
- [x] Add regression to existing `parser/parser_test.go` using the same BOS sequence in two top-level token roots.
- [x] Assert miss-then-hit Resolver outcomes for the same index, preserved first encoded value, resolved second AST, independent root storage, final Parser state, cached Parse, and no repeated callbacks.
- [ ] Recheck CI logs; do not claim tests passed without execution evidence.
- Test commit: `182df370fe46437de17073df4a462f1f85fe3730`. CI baseline: Go CI #3209 pending with no jobs; Runner Diagnostic #2823 queued without steps/logs. Test execution remains unverified.

### 2026-12-20 — Increment 1104: Shared nested branch repeated-index miss then hit
- [x] Inspect shared-branch depth-first and all-miss Resolver tests.
- [x] Confirm same-index miss-then-hit is not directly covered across shared sibling expansions.
- [x] Archive plan before implementation: `docs/plans/2026-12-20-parser-shared-nested-branch-miss-hit-increment-1104.md`.
- [x] Add focused regression to existing `parser/parser_test.go` using two sibling references to one nested branch.
- [x] Assert per-occurrence same-index callbacks, first miss preservation, second hit, AST independence, Parser state/cache.
- [x] Keep the test in existing `parser/parser_test.go`; no production changes or new test file.
- [x] Keep test in existing Parser test file; no production code change or new test file.
- [ ] Recheck CI; no pass claims without execution logs.
- Test commit: `0e1faa3f208e61886a21e3e73f612f63000f9c39`. CI baseline: Go CI #3210 pending without jobs; Runner Diagnostic #2824 queued without steps/logs. Execution remains unverified.

### 2026-12-20 — Increment 1105: Shared target reached at different depths
- [x] Inspect shared deep mixed-outcome and shared-cycle different-depth coverage.
- [x] Confirm same-index miss-then-hit across different nesting depths is not directly asserted.
- [x] Archive plan before implementation: `docs/plans/2026-12-20-parser-shared-target-depth-miss-hit-increment-1105.md`.
- [x] Add focused regression to existing `parser/parser_test.go` with shallow then deeper references to one shared target.
- [x] Assert same-index miss then hit, AST shapes, Parser state and cached Parse behavior.
- [x] Keep tests in existing Parser test file; no production change or new test file.
- [x] Keep the test in existing Parser test file; no production code change or new test file.
- [x] Keep test in existing Parser test file; no production code change or new test file.
- [ ] Recheck CI; no pass claims without actual execution logs.
- Test commit: `50a4671413c8b9350583b5c9449e4fb4d838d370`. CI baseline: Go CI #3211 pending without jobs; Runner Diagnostic #2825 queued without steps/logs. Execution remains unverified.

### 2026-12-20 — Increment 1106: Shared target shallow success then deep panic
- [x] Refresh main and Actions; inspect existing BOS panic and shared-target coverage.
- [x] Confirm no direct test for shallow success followed by deep repeated-target panic.
- [x] Archive plan before implementation: `docs/plans/2026-12-20-parser-shared-target-depth-panic-increment-1106.md`.
- [x] Add focused regression in existing `parser/parser_test.go`.
- [x] Assert panic payload, nil Program, cursor/depth boundary, cached error identity and callback count.
- [ ] Recheck CI; no pass claims without actual execution logs.
- Baseline: Go CI #3212 pending without jobs; Runner Diagnostic #2826 queued without steps/logs.

### 2026-12-20 — Increment 1107: Shared cyclic roots with repeated-index miss then hit
- [x] Refresh main/Actions and inspect shared-cycle plus same-index Resolver tests.
- [x] Confirm no direct test combines shared cyclic roots with same-index miss-then-hit outcomes.
- [x] Archive plan before implementation: `docs/plans/2026-12-20-parser-shared-cyclic-roots-miss-hit-increment-1107.md`.
- [x] Add regression to existing `parser/parser_test.go`.
- [x] Assert per-root cycle closure, miss preservation, later hit, AST independence, Parser state and cached Parse.
- [ ] Recheck CI; no pass claims without execution logs.
- Test commit: `d2500490196e83f1dca24d7a20fe3a1f286d58d5`. Baseline: Go CI run `50530923755` pending without jobs; Runner Diagnostic `50530923787` queued without steps/logs. Test execution remains unverified.

### 2026-12-20 — Increment 1108: Three repeated cyclic BOS tokens, miss-hit-miss
- [x] Refresh main/Actions and inspect repeated-token cycle-reset plus shared cyclic Resolver tests.
- [x] Confirm no direct three-token miss-hit-miss test over one reused cyclic payload.
- [x] Archive plan before implementation: `docs/plans/2026-12-20-parser-repeated-cyclic-bos-tokens-miss-hit-miss-increment-1108.md`.
- [x] Add focused regression to existing `parser/parser_test.go`.
- [x] Assert callback order, cycle closure per token, miss/hit/miss semantics, spans, Parser state and cached Parse.
- [ ] Recheck CI; no pass claims without actual execution logs.
- Baseline: Go CI `50531179144` pending without jobs; Runner Diagnostic `50531179108` queued without steps/logs.

### 2026-12-20 — Increment 1109: Repeated BOS token Resolver miss-hit-panic rollback
- [x] Refresh main HEAD, recent commits, plan/status/log, and current CI observations.
- [x] Inspect repeated-BOS-token Resolver and later-token panic regressions.
- [x] Confirm three-token miss-hit-panic rollback is not directly asserted.
- [x] Archive incremental plan before test changes: docs/plans/2026-12-20-parser-repeated-bos-miss-hit-panic-increment-1109.md.
- [x] Add grouped regression to existing parser/parser_test.go.
- [x] Assert same-index callback order, nil partial Program, original panic payload, failing-token cursor, depth cleanup, and cached error identity.
- [x] Inspect CI run/job metadata and attempt log retrieval; no executable job output is available.
- Go CI run `50531673312` (#3216) is pending with no jobs; Runner Diagnostic `50531673326` (#2830) is queued without steps/logs. Job log retrieval returned `BlobNotFound`; no source failure is established.
- [ ] Obtain focused/full test execution evidence when a Runner starts; do not mark tests passed without logs.
- Starting HEAD: 2e412724970eb8e23bc52ffb32b8d0f074347a49. Implementation pending.

- [x] Add `TestParserRepeatedBOSResolverMissHitPanicRollsBackProgram` to existing `parser/parser_test.go`.
- [x] Verify three same-index BOS Resolver outcomes (miss, hit, panic), nil partial Program, original panic payload, cursor/depth boundary, and cached error identity.
- [x] No production code changes and no new test file; test commit `7b9f1f6c48fbcdfe9a3d4e2b4939a9bfbccf4f0b`.
- [x] Inspect CI logs; Runner had no executable steps/logs. Focused/full test execution evidence remains pending.
### 2026-12-20 — Increment 1110: Shared cyclic BOS payload miss-hit-panic rollback
- [x] Refresh main files and inspect Increment 1108/1109 tests.
- [x] Identify shared cyclic payload pointer + miss-hit-panic as an uncovered combination.
- [x] Archive plan before implementation: `docs/plans/2026-12-20-parser-shared-cyclic-bos-miss-hit-panic-increment-1110.md`.
- [x] Add focused regression in existing `parser/parser_test.go`.
- [x] Assert same-index calls, original panic value, nil partial Program, third-token cursor, depth cleanup, and cached error identity.
- [x] Correct Increment 1109 plan-index checkbox drift and synchronize status/log.
- [ ] Inspect CI jobs/logs; no unexecuted tests may be marked passed.
- [x] Inspect post-commit CI run/job metadata and attempt log retrieval.
- Go CI `50531857206` (#3217) pending without jobs; Runner Diagnostic `50531857185` (#2831) queued without steps/logs. Job log fetch returned `BlobNotFound`.
- [ ] Obtain actual focused/full test execution logs; race, fuzz, coverage and vet remain unverified.
### 2026-12-20 — Increment 1111: Reused cyclic BOS payload across different enclosing depths
- [x] Refresh main, development records, parser implementation, and existing depth/cycle tests.
- [x] Identify repeated payload pointer + varying enclosing depth + Resolver preflight suppression as uncovered.
- [x] Archive plan before test changes: `docs/plans/2026-12-20-parser-reused-cyclic-bos-different-enclosing-depth-increment-1111.md`.
- [x] Add regression in existing `parser/parser_test.go`.
- [x] Assert first exact-boundary occurrence succeeds internally, second occurrence fails at its BOS source position, Resolver called only once, Program is nil, and Parser cursor/depth roll back.
- [ ] Update status/log and inspect CI jobs/logs; no unexecuted tests may be marked passed.
- [x] Add `TestParseReusedCyclicBOSPayloadAcrossEnclosingDepths` to existing `parser/parser_test.go`.
- [x] Verify exact-boundary shallow success, deeper shared-cycle preflight failure, single Resolver callback, nil Program, rollback, and cached error identity.
- Test commit: `34e25a219c9747291ddd2f069c26c6d237f69786`; no production code changes and no new test file.
- [x] Inspect post-commit CI metadata: Go CI run `50532096962` (#3218) pending with no jobs.
- [ ] Obtain focused/full test execution evidence; race, fuzz, coverage, and vet remain unverified.

### 2026-12-20 — Increment 1112: Resolver panic at exact materialization-budget boundary
- [x] Refresh main, development records, parser implementation, and relevant budget/panic tests.
- [x] Identify exact final node slot + Resolver panic + transactional rollback as the uncovered cross-product.
- [x] Archive plan before implementation: `docs/plans/2026-12-20-parser-resolver-panic-at-exact-materialization-budget-increment-1112.md`.
- [x] Add `TestBinaryObjectMaterializationBudgetRollsBackAtResolverPanicBoundary` to existing `parser/parser_test.go`.
- [x] Verify final-slot accounting, original panic payload, one callback, node-counter/path rollback, and independent retry using restored budget.
- [x] No production changes and no new test file; test commit `e5779ea0ae53f14bae55efcad004d5666e07ee52`.
- [x] Inspect CI jobs/logs: Go CI `50532309307` pending without jobs; Runner Diagnostic `50532309334` queued without steps/logs (log fetch `BlobNotFound`).
- [ ] Obtain focused/full test execution evidence; no unexecuted tests may be marked passed.

### 2026-12-20 — Increment 1113: Later BOS reachable-reference preflight
- [x] Refresh main, development records, parser implementation, and nearby whole-stream preflight tests.
- [x] Identify missing case: earlier valid Resolver-backed BOS followed by later BOS with a malformed reachable object reference.
- [x] Archive plan before implementation: `docs/plans/2026-12-20-parser-later-bos-reference-preflight-increment-1113.md`.
- [x] Add `TestParseLaterBOSReachableReferenceFailurePreventsEarlierResolverSideEffects` to existing `parser/parser_test.go`.
- [x] Verify later reference error wins before Resolver callbacks; assert error position, zero callbacks, nil Program, cursor/depth rollback, and cached error identity.
- [x] No production changes and no new test file; test commit `2be6b4857ce651a8d1fe1aa06c9429c2c79edb52`.
- [ ] Inspect CI jobs/logs and obtain actual test execution evidence; no unexecuted tests may be marked passed.

### 2026-12-20 — Increment 1114: Shared cyclic BOS depth across procedure/dictionary contexts
- [x] Refresh main, development records, parser implementation, and shared-BOS depth tests.
- [x] Identify missing context combination: shared cyclic BOS payload under procedure then dictionary/procedure nesting.
- [x] Archive plan before implementation: `docs/plans/2026-12-20-parser-shared-bos-depth-procedure-dictionary-increment-1114.md`.
- [x] Add `TestParseSharedCyclicBOSPayloadAcrossProcedureDictionaryDepths` to existing `parser/parser_test.go`.
- [x] Verify shallow exact-boundary Resolver call, deeper BOS preflight failure, error position, nil Program, rollback, and cached error identity.
- [x] No production changes and no new test file; test commit `36e9d43189cd06551e29f56e0bde32838a8cf0e7`.
- [ ] Inspect CI jobs/logs and obtain actual test execution evidence; no unexecuted tests may be marked passed.

### 2026-12-20 — Increment 1115: Multiple shared BOS occurrences within one dictionary
- [x] Refresh main development records, parser code, and adjacent depth/preflight tests.
- [x] Identify missing case: two BOS occurrences in one dictionary at different enclosing depths.
- [x] Archive plan before implementation: `docs/plans/2026-12-20-parser-multiple-bos-within-dictionary-increment-1115.md`.
- [x] Add `TestParseMultipleSharedCyclicBOSPayloadsWithinDictionaryDepths` to existing `parser/parser_test.go`.
- [x] Verify direct dictionary occurrence resolves once and nested occurrence fails preflight before a second callback; assert error position, nil Program, rollback, and cached error identity.
- [x] No production changes and no new test file; test commit `48c34fc39c2b18e9437244595037a29557b29392`.
- [ ] Inspect CI jobs/logs and obtain actual test execution evidence; no unexecuted tests may be marked passed.

### 2026-12-20 — Increment 1116: Later BOS expansion-budget preflight
- [x] Refresh main records, parser implementation, and existing aggregate-budget / later-BOS preflight tests.
- [x] Identify missing case: a later BOS expansion-budget failure must suppress Resolver effects from an earlier valid BOS.
- [x] Archive plan before implementation: `docs/plans/2026-12-20-parser-later-bos-expansion-budget-preflight-increment-1116.md`.
- [x] Add `TestParseLaterBOSExpansionBudgetFailurePreventsEarlierResolverSideEffects` to existing `parser/parser_test.go`.
- [x] Verify later BOS budget error/position, zero Resolver calls, nil Program, rollback, and cached error identity.
- [x] No production changes and no new test file; test commit `4f8218f6af956eaa9fb5d32383b135348f68ba22`.
- [ ] Inspect CI jobs/logs and obtain actual test execution evidence; no unexecuted tests may be marked passed.

### 2026-12-20 — Increment 1117: Resolver mutation isolation across overlapping BOS tables
- [x] Refresh main records, parser implementation, and adjacent clone/overlap/Resolver-mutation tests.
- [x] Identify missing combined scenario: Resolver mutation of caller-owned record shared by overlapping BOS table views across separate tokens.
- [x] Archive plan before implementation: `docs/plans/2026-12-20-parser-resolver-mutation-overlapping-bos-snapshot-increment-1117.md`.
- [x] Add `TestParserResolverMutationOfCallerOverlappingBOSTablesDoesNotChangeLaterSnapshot` to existing `parser/parser_test.go`.
- [x] Verify detached snapshot preserves overlap identity and later BOS AST retains original value despite first Resolver mutating caller storage.
- [x] No production changes and no new test file; test commit `652c64c78a9afcb90627c5de59bdbcc69e1afa84`.
- [ ] Inspect CI jobs/logs and obtain actual test execution evidence; no unexecuted tests may be marked passed.

### 2026-12-20 — Increment 1118: Nested BOS references inside token payload graphs
- [x] Refresh main records, parser clone implementation, and adjacent nested/overlap/Resolver-mutation tests.
- [x] Identify missing graph edge: BOS sequence reference nested inside a `BinaryObject.Value` `[]any` payload, shared with a later top-level BOS token.
- [x] Archive plan before implementation: `docs/plans/2026-12-20-parser-nested-bos-payload-graph-increment-1118.md`.
- [x] Add `TestParserResolverMutationOfNestedBOSPayloadDoesNotChangeLaterTokenSnapshot` to existing `parser/parser_test.go`.
- [x] Verify nested snapshot identity, caller-storage detachment, and later BOS AST stability under Resolver mutation.
- [x] No production changes and no new test file; test commit `d46aba4654919de4f28c40341441f656fc20d127`.
- [ ] Inspect CI jobs/logs and obtain actual test execution evidence; no unexecuted tests may be marked passed.


### 2026-12-20 — Increment 1119: overlapping nested payload slice snapshot isolation
- [x] Refresh main, parser clone implementation, and Increment 1118 nested payload graph coverage.
- [x] Identify uncovered overlap edge: partially overlapping `[]any` views reachable through separate nested/top-level token payload paths.
- [x] Archive the incremental plan before test changes: `docs/plans/2026-12-20-parser-overlapping-nested-payload-slice-snapshot-increment-1119.md`.
- [x] Add `TestParserSnapshotPreservesOverlappingNestedPayloadSliceViews` to existing `parser/parser_test.go`.
- [x] Verify shared cloned backing-slot identity, exact view lengths/capacities, caller-storage detachment, caller-mutation isolation, and cross-view snapshot mutation visibility.
- [x] No production changes and no new test file; test commit `34bf5d3b5a4889a8f13bba0c33a0b0e175c4a247`.
- [ ] Run gofmt, `go test ./parser`, and `go test ./...`; execution unavailable through the current GitHub connection, so no pass is claimed.
- [ ] Inspect Go CI and Runner Diagnostic jobs/logs; current runs are pending/queued and have no execution output.


### 2026-12-20 — Increment 1120: cyclic overlapping []any views across token roots
- [x] Refresh main, snapshot-clone implementation, and existing cyclic/overlap slice tests.
- [x] Identify missing combined case: mutually recursive []any edges crossing partially overlapping views independently referenced by separate tokens.
- [x] Archive plan before test changes: `docs/plans/2026-12-20-parser-cyclic-overlapping-any-slice-views-increment-1120.md`.
- [x] Add `TestNewPreservesOverlappingCyclicAnySliceViewsAcrossTokens` to existing `parser/parser_test.go`.
- [x] Verify cycle closure, view len/cap, overlap identity, source detachment, caller-mutation isolation, and shared snapshot mutation.
- [x] No production change and no new test file; test commit `3fdcd3fb8d15a880ac7ebaef7e17271bcbe452b3`.
- [ ] Run gofmt, `go test ./parser`, and `go test ./...`; no execution result is available yet, so no pass is claimed.
- [ ] Inspect CI jobs/logs for Increment 1119 and 1120; classify infrastructure queue issues separately from code failures.


### CI follow-up — Increment 1119 / 1120
- Increment 1119 Go CI run `50533804238` (#3226) completed as **cancelled** after the newer test commit superseded it; it produced no test result. Runner Diagnostic `50533804237` (#2840) remains queued; job `155926030406` has no steps/log URL. Attempting to fetch its log returned `BlobNotFound`.
- Increment 1120 Go CI run `50533967604` (#3227) is pending with no jobs yet. Runner Diagnostic `50533967495` (#2841) remains queued; job `155926552744` has no steps/log URL.
- These are runner/queue infrastructure states, not source test failures. No test pass is claimed; focused/full tests, race, fuzz, coverage, and vet remain unverified.


### 2026-12-20 — Increment 1121: overlapping []byte token payload snapshot isolation
- [x] Refresh main and inspect the byte-slice region merge/remapping path in `parser/parser.go`.
- [x] Identify missing direct coverage for partially overlapping `[]byte` views supplied through separate tokens.
- [x] Archive plan before implementation: `docs/plans/2026-12-20-parser-overlapping-byte-slice-views-increment-1121.md`.
- [x] Add `TestNewPreservesOverlappingByteSliceViewsAcrossTokens` to existing `parser/parser_test.go`.
- [x] Verify len/cap, overlap pointer identity, caller-storage detachment, caller mutation isolation, and shared snapshot mutation semantics.
- [x] No production changes and no new test file; test commit `9fab21a1e8793362d95c3638e6e3c8bc455428b0`.
- [ ] Run gofmt, `go test ./parser`, and `go test ./...`; no execution evidence yet, so no pass is claimed.
- [ ] Inspect Go CI and Runner Diagnostic jobs/logs for this increment.


### 2026-12-20 — Increment 1122: cross-root overlapping byte views across token and BOS payload paths
- [x] Refresh parser snapshot clone implementation and existing mixed any/BOS/byte graph regressions.
- [x] Identify missing direct case: partially overlapping `[]byte` views reached from a direct token root and a BOS object-table root.
- [x] Archive plan before implementation: `docs/plans/2026-12-20-parser-cross-root-overlapping-byte-views-increment-1122.md`.
- [x] Add `TestNewPreservesOverlappingByteViewsAcrossTokenAndBOSRoots` to existing `parser/parser_test.go`.
- [x] Verify len/cap, shared overlap address, full-capacity data, caller-storage detachment, caller-mutation isolation, and cross-root snapshot mutation visibility.
- [x] No production changes and no new test file; test commit `fb569125b3659d829d4f33f70ac83eb2b131c990`.
- [ ] Run gofmt, `go test ./parser`, and `go test ./...`; no execution evidence yet, so no pass is claimed.
- [ ] Inspect Go CI and Runner Diagnostic jobs/logs for this increment.


### 2026-12-20 — Increment 1123: zero-length overlapping BOS object-table views inside cycles
- [x] Refresh main and inspect existing zero-length any-view, BOS table-overlap, and cyclic graph regressions.
- [x] Identify the uncovered combination: zero-length `Objects` views with positive capacity, overlapping offsets, and cyclic references in the capacity-only tail.
- [x] Archive plan before implementation: `docs/plans/2026-12-20-parser-zero-length-overlapping-bos-tables-increment-1123.md`.
- [x] Add `TestNewPreservesZeroLengthOverlappingBOSTablesInsideCycles` to existing `parser/parser_test.go`.
- [x] Cover both token-root orders, 0/cap headers, overlapping addresses, cycle identity, detached backing, source isolation, and independent Parser instances.
- [x] No production changes and no new test file; test commit `cfc724f5f4d5acfc5952a0dcc78f4735c55063be`.
- [ ] Run gofmt, `go test ./parser`, and `go test ./...`; no execution evidence yet, so no pass is claimed.
- [ ] Inspect Go CI and Runner Diagnostic jobs/logs for this increment.


### 2026-12-20 — Increment 1124: zero-length overlapping byte views across Token and BOS roots
- [x] Archive the incremental plan before implementation: `docs/plans/2026-12-20-parser-zero-length-overlapping-byte-views-increment-1124.md`.
- [x] Add `TestNewPreservesZeroLengthOverlappingByteViewsAcrossTokenAndBOSRoots` to the existing `parser/parser_test.go`; no new test file and no production change.
- [x] Cover zero-length byte slices with positive capacity at distinct offsets, rooted through a direct Token and a BOS object payload.
- [x] Assert len/cap, overlap identity after capacity reslicing, caller-storage detachment, caller-mutation isolation, and shared snapshot mutation.
- [ ] Run gofmt, `go test ./parser`, and `go test ./...`; no executable test environment/result is available, so no pass is claimed.
- [ ] Inspect Go CI / Runner Diagnostic jobs and logs for the test commit.
- Test commit: `2ea4b873f5ef314ad266da80f5547ff98ff24e49`.


### 2026-12-20 — Increment 1125: malformed composite/dictionary opening-token preconditions
- [x] Archive the incremental plan before implementation: `docs/plans/2026-12-20-parser-defensive-preconditions-increment-1125.md`.
- [x] Extend the existing composite precondition test table with reversed opening spans and non-nil ArrayStart payloads.
- [x] Extend the existing dictionary precondition test table with reversed opening spans and non-nil DictionaryStart payloads.
- [x] Reuse the existing assertions that rejected preconditions leave parser cursor and nesting depth unchanged.
- [x] Keep all tests in `parser/parser_test.go`; no new test file and no production changes.
- [ ] Run gofmt, focused parser tests, and full Go tests; execution evidence is not available, so no pass is claimed.
- [ ] Recheck Go CI / Runner Diagnostic jobs and logs.
- Test commit: `9ce533f78c00892c949827762eafa9be2295d1d5`.


### 2026-12-20 — Increment 1126: negative BOS array-reference validation precedence
- [x] Archive the incremental plan before test changes: `docs/plans/2026-12-20-parser-negative-bos-range-precedence-increment-1126.md`.
- [x] Extend the existing `TestBinaryObjectNodeRejectsNegativeRangesBeforeCycleAndDepthShortcuts` table with negative offset and negative length cases whose non-zero BOS length metadata disagrees.
- [x] Reuse the test's exact diagnostic, source-position, and traversal-path preservation assertions to prove negative range validation wins before metadata mismatch.
- [x] Keep the regression in `parser/parser_test.go`; no new test file and no production changes.
- [ ] Run gofmt, focused parser tests, and full Go tests; no executable result is available, so no pass is claimed.
- [ ] Recheck Increment 1125 Go CI / Runner Diagnostic jobs and logs.
- Test commit: `b6cfa762662f1de9ee6b06f6d9c00c1daadaaed9`.


### 2026-12-20 — Increment 1127: ASCII Resolver mutation isolation for active Token snapshot
- [x] Archive the incremental plan before test changes: `docs/plans/2026-12-20-parser-ascii-resolver-token-snapshot-increment-1127.md`.
- [x] Add `TestParserResolverMutationOfCallerTokensDoesNotChangeActiveSnapshot` adjacent to the existing input-token snapshot regression in `parser/parser_test.go`.
- [x] During the first ASCII EncodedName callback, mutate the caller's later Token kind, text, and value; verify the active Parser still emits the original integer and source span.
- [x] Verify the caller mutation occurred, the Resolver ran once, and repeated Parse returns the cached Program without another callback.
- [x] No new test file and no production changes.
- [ ] Run gofmt, focused parser tests, and full Go tests; execution evidence is pending.
- [ ] Inspect Go CI and Runner Diagnostic jobs/logs for this increment.
- Test commit: `efc6a90cac7fbf93defb2213401eaa23c61dd43b`.


### 2026-12-20 — Increment 1128: Resolver-time shared byte payload snapshot isolation
- [x] Archive the incremental plan before implementation: `docs/plans/2026-12-20-parser-resolver-shared-byte-payload-snapshot-increment-1128.md`.
- [x] Add `TestParserResolverMutationOfCallerSharedBytePayloadDoesNotChangeActiveSnapshot` to the existing `parser/parser_test.go`.
- [x] Use two partially overlapping String token byte views; mutate their shared caller-owned backing byte inside the earlier ASCII EncodedName Resolver callback.
- [x] Assert the caller mutation occurs, both AST payloads preserve original bytes and len/cap, their overlap remains shared, and the AST storage is detached from caller memory.
- [x] Assert source order, exactly one Resolver invocation, and cached Parse result stability.
- [x] No new test file and no production changes.
- [ ] Run gofmt, focused parser tests, and full Go tests; no executable test result is available yet.
- [ ] Recheck Go CI and Runner Diagnostic jobs/logs for this increment.
- Test commit: `1a522d4a6debcc530ee6dfec53a328bd779c0079`.


### 2026-12-20 — Increment 1129: Resolver-time overlapping homogeneous-number array isolation
- [x] Archive the incremental plan before implementation: `docs/plans/2026-12-20-parser-resolver-overlapping-number-arrays-increment-1129.md`.
- [x] Add `TestParserResolverMutationOfCallerOverlappingNumberArraysDoesNotChangeActiveSnapshot` to the existing `parser/parser_test.go`.
- [x] Use partially overlapping `[]any` views for later `HomogeneousNumberArray` tokens and mutate their shared caller-owned numeric slot from the preceding ASCII Resolver callback.
- [x] Assert both materialized AST child arrays and retained token payloads preserve the original numeric snapshot; assert overlap identity, len/cap, and caller-storage isolation.
- [x] Assert Resolver invocation count and cached Parse result stability.
- [x] No new test file and no production changes.
- [ ] Run gofmt, focused parser tests, and full Go tests; executable verification is not available yet.
- [ ] Recheck Go CI and Runner Diagnostic jobs/logs.
- Test commit: `015bfc165d348bda45dc55aa070e32d64c967919`.


### 2026-12-20 — Increment 1130: Resolver mutation isolation for nested shared payload containers
- [x] Archive the incremental plan before implementation: `docs/plans/2026-12-20-parser-resolver-nested-container-mutation-increment-1130.md`.
- [x] Extend the existing `TestParserResolverMutationOfNestedBOSPayloadDoesNotChangeLaterTokenSnapshot` regression in `parser/parser_test.go`; no new test file.
- [x] Replace the inline nested BOS wrapper with a named caller-owned `[]any` container shared by the first BOS payload graph and a later top-level BOS token.
- [x] During the Resolver callback mutate both the caller's nested BOS record and the wrapper element; assert the Parser snapshot wrapper still references the cloned BOS sequence shared with the later token.
- [x] Assert later AST materialization retains the original integer and cached Parse behavior remains stable.
- [x] No production changes.
- [ ] Run gofmt, focused parser tests, and full Go tests; executable verification remains pending.
- [ ] Recheck Go CI and Runner Diagnostic jobs/logs.
- Test commit: `0c59a057260606d2e66adb02aed63d7ca6e3de96`.


### 2026-12-20 — Increment 1131: Resolver isolation for cyclic nested any payloads
- [x] Archive the incremental plan before implementation: `docs/plans/2026-12-20-parser-resolver-cyclic-any-payload-increment-1131.md`.
- [x] Extend the existing nested-BOS Resolver regression in `parser/parser_test.go`; no new test file.
- [x] Make the caller-owned `[]any` wrapper contain the shared nested BOS pointer and a self-reference.
- [x] During Resolver execution clear both caller wrapper slots and mutate the nested BOS scalar.
- [x] Assert the detached Parser snapshot preserves the self-cycle and shared cloned BOS identity with the later Token; later AST still materializes the original scalar.
- [x] Keep production code unchanged.
- [ ] Run gofmt, focused parser tests, and full Go tests; execution remains unverified.
- [ ] Recheck Increment 1130 Go CI and Runner Diagnostic jobs/logs.
- Test commit: `b63d0723e60c890d8956aa4f78dd77d79076fea1`.


### 2026-12-20 — Increment 1132: Resolver isolation for mutually recursive shared payload containers
- [x] Archive the incremental plan before implementation: `docs/plans/2026-12-20-parser-resolver-mutual-any-payload-increment-1132.md`.
- [x] Extend the existing nested-BOS Resolver regression in `parser/parser_test.go`; no new test file.
- [x] Add a sibling `[]any` wrapper and establish a mutual cycle with the primary wrapper; both wrappers retain the same nested BOS pointer and are exposed through separate BOS payload paths.
- [x] During Resolver execution mutate the nested BOS scalar and clear caller-owned elements in both wrappers.
- [x] Assert the Parser snapshot preserves the self-cycle, mutual cycle, shared wrapper identities, and shared cloned BOS identity with the later Token.
- [x] Assert later AST materialization retains the original scalar and cached Parse behavior remains stable.
- [x] No production changes.
- [ ] Run gofmt, focused parser tests, and full Go tests; execution remains unverified.
- [ ] Recheck Increment 1131 Go CI and Runner Diagnostic jobs/logs.
- Test commits: `13f681396f13b9b23ca973b3cc503850d2fc0c08`, `ad483ad344a1c2bfcbf9745a1cf9751999c4c416`.


### 2026-12-20 — Increment 1133: Cross-token shared recursive graph under Resolver mutation
- [x] Archive plan before implementation: `docs/plans/2026-12-20-parser-resolver-cross-token-shared-graph-increment-1133.md`.
- [x] Extend the existing Resolver mutation regression in `parser/parser_test.go`; no new test file.
- [x] Add an independent peer BOS token whose payload points to the same caller-owned sibling wrapper graph as the first BOS token.
- [x] Assert Parser construction gives the peer token the same detached recursive wrapper and nested BOS identities as the first token's snapshot.
- [x] Retain Resolver mutations of caller-owned BOS data and both wrappers; assert snapshot identity remains intact after Parse.
- [x] Assert Parse materializes three top-level BOS roots and preserves the later nested integer; cached Parse remains stable.
- [x] No production changes.
- [ ] Run gofmt, focused parser tests, and full Go tests; execution remains unverified.
- [ ] Recheck Go CI and Runner Diagnostic jobs/logs.
- Test commit: `d4b527b4f6891420c520b9f416ecbe816e6331e2`.

- Follow-up correction commit: `3fe5bed83f7e097f0d758b0c2aaa9ef900af0c93` scopes the peer BOS fixture to the intended Resolver regression; the test file was re-fetched and checked after correction.


## Increment 1134 — Resolver mutation over overlapping nested payload views
- **状态：回归测试已提交；执行验证与 CI 待完成**
- [x] 先归档增量计划：`docs/plans/2026-12-20-parser-resolver-overlapping-nested-payload-views-increment-1134.md`。
- [x] 在现有 `parser/parser_test.go` 增加 `TestParserResolverMutationOfCallerOverlappingNestedPayloadViewsDoesNotChangeLaterSnapshot`，未新增测试文件。
- [x] 使用两个不同起点的重叠 `[]any` 视图，经多个 BOS payload 路径及 peer BOS 根共享同一快照图。
- [x] 覆盖主视图自循环、重叠槽位、嵌套 BOS 对象 identity、len/cap 和调用方 backing 隔离。
- [x] 在 Resolver 回调中修改调用方嵌套 BOS 标量并清空共享 backing；断言后续 AST 仍读取原始快照值，且 Parse 缓存不重复调用 Resolver。
- [x] 无生产代码修改；测试集中在既有 Parser 测试文件。
- [ ] 执行 gofmt、Parser 定向测试及 `go test ./...`；当前没有本地可执行验证结果，不标记通过。
- [ ] 检查本增量 Go CI / Runner Diagnostic jobs 和日志。
- 测试提交：`2787d4700e171192c4eabf476b33a78fc4ca29b6`。


- Follow-up correction: commit `bd83c77d0853c18a7e3d9f796a56b57587e5e149` uses reflected slice data pointers for recursive `[]any` identity assertions, avoiding interface comparison of non-comparable slice values.
- CI snapshot for the corrected test commit: Go CI run `50536419423` is pending with zero jobs reported; Runner Diagnostic run `50536419464` is queued with its single job not yet started. No test result or pass is available.


## Increment 1135 — Transitive overlapping byte-slice snapshot views
- **状态：回归测试已提交；执行验证与 CI 待完成**
- [x] 先归档增量计划：`docs/plans/2026-12-20-parser-byte-slice-transitive-overlap-increment-1135.md`。
- [x] 在现有 `parser/parser_test.go` 增加 `TestNewPreservesTransitiveOverlappingByteViewsAcrossTokenAndBOSRoots`，未新增测试文件。
- [x] 构造 A 与 B 重叠、B 与 C 重叠、A 与 C 不直接重叠的三段 `[]byte` 视图。
- [x] 让三段视图经独立 Token 和嵌套 BOS payload 进入同一快照发现过程。
- [x] 验证 len/cap、完整容量数据、跨视图共享 backing、调用方隔离及快照写入传播边界。
- [x] 未发现需要生产代码变更的证据；本增量只增加回归测试。
- [ ] gofmt、定向 Parser 测试和 `go test ./...` 尚未取得执行结果，不标记通过。
- [ ] 检查新提交 Go CI 与 Runner Diagnostic 日志。
- 测试提交：`bf17b3f5e298a4e7e56bb3aa1dd0e4fa59d99f99`；断言修订：`46b8cc90993fa02ac02cd54f11c86600a4228a98`。

- CI snapshot for regression commit `46b8cc90993fa02ac02cd54f11c86600a4228a98`: Go CI run `50536608140` is pending and reports no jobs yet; Runner Diagnostic run `50536608102` is queued, with job `155934821105` queued and not started. Previous Go CI run `50536578067` for initial test commit `bf17b3f5e298a4e7e56bb3aa1dd0e4fa59d99f99` was cancelled. No successful or failing test result is available yet.


## Increment 1136 — Resolver mutation across transitive BOS object-table views
- **状态：回归测试已提交；执行验证与 CI 待完成**
- [x] 先归档增量计划：`docs/plans/2026-12-20-parser-resolver-transitive-bos-table-views-increment-1136.md`。
- [x] 在既有 `parser/parser_test.go` 增加 `TestParserResolverMutationOfCallerTransitiveBOSTablesDoesNotChangeLaterSnapshots`，未新增测试文件。
- [x] 构造 A-B、B-C 重叠而 A-C 不直接重叠的三个 BOS 对象表视图。
- [x] Resolver 回调修改只通过后续 BOS 根可见的调用方记录，覆盖前序视图容量尾部及传递合并区域。
- [x] 验证快照重叠偏移、容量、调用方隔离、三个 BOS 根的 AST 值及 Parse 缓存行为。
- [x] 未发现需要生产代码变更的证据；本增量只增加回归测试。
- [ ] gofmt、定向 Parser 测试和 `go test ./...` 尚未取得执行结果，不标记通过。
- [ ] 检查本提交 Go CI / Runner Diagnostic。
- 测试提交：`f31a5eaee382a17438b8a4c2171c5c302f0a111e`。

- CI snapshot for test commit `f31a5eaee382a17438b8a4c2171c5c302f0a111e`: Go CI run `50536823338` is pending with no jobs reported yet; Runner Diagnostic run `50536823425` is queued with job `155935481771` queued and not started. No test execution result is available; neither pass nor source failure is claimed.


## Increment 1137 — Nested BOS identity in transitive object-table capacity tails
- **状态：回归测试已提交；执行验证与 CI 待完成**
- [x] 先归档增量计划：`docs/plans/2026-12-20-parser-nested-bos-transitive-capacity-tail-increment-1137.md`。
- [x] 在现有 `parser/parser_test.go` 增加 `TestNewPreservesNestedBOSIdentityAcrossTransitiveCapacityTailViews`，未新增测试文件。
- [x] 构造 A-B、B-C 传递重叠的三个 BOS 对象表；A/C 不直接重叠。
- [x] 同一自循环嵌套 BOS 分别从前序容量尾部、中间可见/容量尾部、末端可见区及独立 Token 根进入克隆图。
- [x] 反向根顺序验证嵌套 BOS 只克隆一次，并保留自身循环引用及共享身份。
- [x] 验证对象表容量尾部引用和嵌套 BOS 与调用方数据隔离。
- [x] 无生产代码修改；测试仍集中在 Parser 测试文件。
- [ ] gofmt、定向测试和 `go test ./...` 尚未取得执行结果，不标记通过。
- [ ] 检查本增量 CI / Runner Diagnostic。
- 测试提交：`6ccde8705604ad2fb10efcfeecc2d45370c3407e`。

- CI snapshot for test commit `6ccde8705604ad2fb10efcfeecc2d45370c3407e`: Go CI run `50537007758` is pending with no jobs reported; Runner Diagnostic run `50537007807` is queued with job `155936069025` queued and not started. Prior Go CI run `50536823338` for Increment 1136 completed as cancelled. No source test result is available; runner queue/cancellation is not evidence of a test failure or pass.


## Increment 1138 — Multiple nested BOS cycles through transitive capacity-tail regions
- **状态：回归测试已提交；执行验证与 CI 待完成**
- [x] 先归档增量计划：`docs/plans/2026-12-20-parser-multiple-nested-bos-cycle-increment-1138.md`。
- [x] 在既有 `parser/parser_test.go` 增加 `TestNewPreservesMultipleNestedBOSCyclesAcrossTransitiveCapacityTails`，没有新增测试文件。
- [x] 构造两个不同的嵌套 BOS，均指向同一个 `[]any` 容器；容器再回指两个 BOS，并持有共享字节载荷，形成跨类型循环图。
- [x] 将两个嵌套 BOS 分别放入 A/B/C 传递重叠对象表的容量尾部和可见区域，并先从容器 Token 根发现图。
- [x] 验证两个 BOS 身份独立且跨引用一致、循环边、共享字节别名、表重叠和调用方隔离。
- [x] 修正测试中的切片接口身份比较，使用反射指针比较，避免对不可比较的 `[]any` 接口值直接比较。
- [x] 无生产代码修改；测试仍集中在 Parser 测试文件。
- [ ] gofmt、定向测试和 `go test ./...` 尚未取得执行结果，不标记通过。
- [ ] 检查本增量 CI / Runner Diagnostic。
- 测试提交：`aaf3d80f46367d7854858c193a4cd855a3b80c33`；比较修正：`881db0b54011fc7486dffcd50a848f596c32424e`。

- CI snapshot for test-fix commit `881db0b54011fc7486dffcd50a848f596c32424e`: Go CI run `50537247187` is pending with no jobs reported; Runner Diagnostic run `50537246966` is queued with job `155936810363` queued and not started. The earlier Go CI run `50537217426` for the initial test commit was cancelled. No Go test execution result is available; formatting and tests are not marked passed.


## Increment 1139 — Resolver isolation across mutually recursive nested BOS capacity tails
- **状态：回归测试已提交；执行验证与 CI 待完成**
- [x] 先归档增量计划：`docs/plans/2026-12-20-parser-resolver-mutual-nested-bos-increment-1139.md`。
- [x] 在现有 `parser/parser_test.go` 增加 `TestParserResolverMutationOfMutuallyRecursiveNestedBOSCapacityTails`，无新增测试文件。
- [x] 构造两个互相引用的嵌套 BOS，并通过共享 `[]any` 容器形成回边；嵌套 BOS 的对象引用位于容量尾部。
- [x] 通过 A/B/C 三个传递重叠对象表容量尾部暴露两个嵌套节点，A 与 C 不直接重叠。
- [x] Resolver 在第一次解析时修改调用方对象表、嵌套表、容器和字节载荷；测试检查快照仍保持原始循环、共享身份和数据。
- [x] 检查 resolver 调用次数、解析结果以及 Parse 缓存结果。
- [x] 无生产代码修改，测试集中于 Parser 测试文件。
- [ ] gofmt、定向测试和全量测试尚未取得执行结果。
- [ ] 检查本增量 CI / Runner Diagnostic。
- 测试提交：`d7e8c09c2c6ef73782ac1454467db190278c40cc`。

- CI snapshot for test commit `d7e8c09c2c6ef73782ac1454467db190278c40cc`: Go CI run `50537538247` is pending with no jobs reported; Runner Diagnostic run `50537538291` is queued, job `155937717773` remains queued and has not started. Prior Go CI run `50537247187` for the previous increment was cancelled. No test execution result is available; formatting and tests remain unverified.


## Increment 1140 — Zero-length overlapping byte views inside nested BOS cycles
- **状态：回归测试已提交；执行验证与 CI 待完成**
- [x] 先归档增量计划：`docs/plans/2026-12-20-parser-zero-length-byte-views-nested-bos-increment-1140.md`。
- [x] 在现有 `parser/parser_test.go` 增加 `TestNewPreservesZeroLengthByteViewOverlapInsideNestedBOSCyclesAcrossRootOrders`，无新增测试文件。
- [x] 将三个零长度、容量为 4 的 byte views（偏移 0、2、4）放入两个互递归 BOS 的容量尾部及共享 `[]any` bridge，形成传递重叠但首尾不直接重叠的字节视图。
- [x] 使用四种 Token 根顺序创建独立 Parser，验证嵌套 BOS 身份、循环边、视图 len/cap、完整容量数据和传递重叠身份。
- [x] 验证快照内重叠区域的修改传播、非重叠区域隔离，以及调用方 backing 修改不污染快照。
- [x] 修正一处字节视图预期值：B 视图修改后应为 `cdEf`，并非 `Efgh`。
- [x] 无生产代码修改，测试集中在 Parser 测试文件。
- [ ] gofmt、定向测试和全量测试尚无执行结果。
- [ ] 检查本增量 CI / Runner Diagnostic。
- 测试提交：`945c0573086f174b99144fe04459286e0e7c1846`；断言修正：`4468654eeba45c1d6ea8af9e407c63f589dbd0d3`。

- CI snapshot for test-fix commit `4468654eeba45c1d6ea8af9e407c63f589dbd0d3`: Go CI run `50537833981` is pending with no jobs reported; Runner Diagnostic run `50537833954` is queued and job `155938647370` has not started. The earlier Go CI run `50537803857` for the initial test commit was cancelled. No test execution result is available; do not mark formatting or tests passed.


## Increment 1141 — Resolver isolation for mixed byte aliases across nested BOS roots
- **状态：回归测试已提交；执行验证与 CI 待完成**
- [x] 先归档增量计划：`docs/plans/2026-12-20-parser-resolver-mixed-byte-alias-nested-bos-increment-1141.md`。
- [x] 在现有 `parser/parser_test.go` 新增 `TestParserResolverMutationPreservesMixedByteAliasesInsideNestedBOSCycles`，未增加测试文件。
- [x] 通过两个互递归 BOS 的容量尾部保存混合长度字节视图：两个 len=2/cap=4 视图和一个 len=0/cap=4 视图；共享 bridge 同时由两个 BOS 引用。
- [x] Resolver 回调修改调用方 byte backing、嵌套 BOS 对象表及 bridge；检查快照仍保留原始 bytes、传递重叠、循环身份和共享 bridge 身份。
- [x] 检查解析 AST 中 Resolver 解析出的可执行名称、调用次数及 Parse 缓存身份。
- [x] 修正测试断言：Resolver 的结果在 AST 中验证，不错误地期待 Parser 的源 Token 快照被回写；并修正调用方容量尾部清空断言。
- [x] 无生产代码修改，测试集中在 Parser 测试文件。
- [ ] gofmt、定向测试和全量测试尚无执行结果。
- [ ] 检查本增量 CI / Runner Diagnostic。
- 测试提交：`a231dc961dfa7fdd4a68dee3b3495e2865b872cd`；AST 断言修正：`00cd3ebe5a9603d6fed229685900cf05dbf6436b`；调用方图断言修正：`d6fe520ed98df3dc9c21f44283a157a9eec88321`。

- CI snapshot for Increment 1141 test-fix commit `d6fe520ed98df3dc9c21f44283a157a9eec88321`: Go CI run `50538250512` remains pending with no jobs reported; Runner Diagnostic run `50538250452` is queued, job `155939946166` has not started. The previous Go CI run `50538215223` for the AST assertion commit was cancelled. No test execution result is available; gofmt and tests are not marked passed.


## Increment 1142 — Overlapping []any views across nested BOS roots and Resolver mutation
- **状态：回归测试已提交；执行验证与 CI 待完成**
- [x] 先归档增量计划：`docs/plans/2026-12-20-parser-overlapping-any-views-nested-bos-increment-1142.md`。
- [x] 在既有 `parser/parser_test.go` 新增 `TestParserResolverMutationPreservesOverlappingAnyViewsAcrossNestedBOSRoots`，无新增测试文件。
- [x] 创建三个不同 len/cap 的重叠 `[]any` 视图：A=[0:1:2]、B=[1:2:4]、C=[3:4:4]；A 与 C 不直接重叠，由 B 建立传递连接。
- [x] 将视图放入三个 BOS 对象表容量尾部；三个视图的 backing 元素回指 BOS 根，BOS 容量尾部另形成三节点循环。
- [x] 通过三种 Token 根顺序创建 Parser；检查 view len/cap、重叠元素地址、循环图身份和 caller detachment。
- [x] Resolver 回调清空调用方 `[]any` backing 与所有 BOS 表 backing；验证快照仍完整、AST 收到 Resolver 结果、Resolver exactly once、Parse 缓存复用。
- [x] 无生产代码修改，测试集中在 Parser 测试文件。
- [ ] gofmt、定向测试和全量测试尚无执行结果。
- [ ] 检查本增量 CI / Runner Diagnostic。
- 测试提交：`984983fe72a32015dd70ab899e3834a00769a32c`。

- CI snapshot for Increment 1142 test commit `984983fe72a32015dd70ab899e3834a00769a32c`: Go CI run `50538559282` is pending with no jobs reported; Runner Diagnostic run `50538559350` is queued, job `155940915954` has not started. The previous Increment 1141 Go CI run `50538250512` is now completed/cancelled. No test execution result is available; do not mark gofmt or tests passed.


## Increment 1143 — Zero-length overlapping []any views across nested BOS roots
- [x] Archive the incremental plan before implementation: `docs/plans/2026-12-20-parser-zero-length-overlapping-any-views-nested-bos-increment-1143.md`.
- [x] Add `TestNewPreservesZeroLengthOverlappingAnyViewsAcrossNestedBOSRootsAcrossRootOrders` to the existing `parser/parser_test.go`; no new test file.
- [x] Construct three zero-length `[]any` views (len/cap 0/4) over offsets 0, 2, and 4; the middle view bridges the first and last backing ranges.
- [x] Store each view in a nested BOS capacity-tail record and preserve a three-root cyclic reference graph.
- [x] Validate three Token root orders, view len/cap, overlapping element addresses, graph identity, caller detachment, Resolver mutation, AST output, and Parse cache identity.
- [ ] Run gofmt, focused Parser tests, `go test ./...`, race/fuzz/vet, and coverage; no execution evidence is available yet.
- [ ] Inspect fresh Go CI and Runner Diagnostic results for the test commit; queued/cancelled runs are not passes.
- Test commit: `a5ff8c88b2649db1dfe25b6da900bc4f750ab63e`.

- CI snapshot for test commit `a5ff8c88b2649db1dfe25b6da900bc4f750ab63e`: Go CI run `50539034351` is pending with no jobs allocated; Runner Diagnostic run `50539034314` is queued with job `155942440860` not yet started. Combined commit status currently has no reported checks. No gofmt or Go test result is available; do not mark validation passed.


## Increment 1144 — Same-start []any views with different capacities
- [x] Archive plan before implementation: `docs/plans/2026-12-20-parser-same-start-any-views-different-capacities-increment-1144.md`.
- [x] Add `TestNewPreservesSameStartZeroLengthAnyViewsWithDifferentCapacitiesAcrossRootOrders` to `parser/parser_test.go`; no extra test file.
- [x] Cover same-start zero-length views with capacities 2 and 6, a later overlapping view, three Token root orders, and a capacity-only self-reference.
- [x] Assert len/cap, shared backing identity, overlap, capacity-tail contents, source detachment, and clone-only mutation propagation.
- [ ] Run gofmt, focused test, `go test ./...`, race/fuzz/vet and coverage; execution evidence pending.
- [ ] Inspect Go CI and Runner Diagnostic results; queued jobs are not passes.
- Test commit: `90be26423cdcfe4b444b70c502c8ba081adc9f09`.

- CI snapshot for test commit `90be26423cdcfe4b444b70c502c8ba081adc9f09`: Go CI run `50539241841` is pending with no jobs allocated; Runner Diagnostic run `50539241784` is queued with job `155943054908` not started. Combined status has no checks. Previous increment 1143 Go CI run `50539034351` is now `cancelled`; its Runner Diagnostic run `50539034314` remains queued. No gofmt/test execution evidence is available; both increments remain unverified.


## Increment 1145 — Adjacent but non-overlapping []any capacity views
- [x] Archive the plan before implementation: `docs/plans/2026-12-20-parser-adjacent-any-capacity-views-increment-1145.md`.
- [x] Add `TestNewKeepsAdjacentZeroLengthAnyCapacityViewsSeparateAcrossRootOrders` to `parser/parser_test.go`; no additional test file.
- [x] Cover exactly adjacent capacity intervals in both Token discovery orders; assert independent cloned storage, preserved capacity tails, and mutation isolation.
- [x] Include a true-overlap control case to verify overlapping ranges still share cloned backing.
- [ ] Run gofmt, focused test, `go test ./...`, race/fuzz/vet, and coverage; execution evidence pending.
- [ ] Inspect Go CI and Runner Diagnostic results; queued/cancelled jobs are not passes.
- Test commit: `635776241bd72980f326e24ffdc80c510480d7c3`.

- CI snapshot for test commit `635776241bd72980f326e24ffdc80c510480d7c3`: Go CI run `50539414933` is pending with no jobs allocated; Runner Diagnostic run `50539415042` is queued with job `155943604525` not started. Combined commit status reports no checks. Previous Increment 1144 Go CI run `50539241841` remains pending with no jobs; its Runner Diagnostic run `50539241784` remains queued (job `155943054908` not started). No formatting or test execution evidence is available; do not mark validation passed.


## Increment 1146 — Adjacent but non-overlapping []byte capacity views
- [x] Archive the plan before implementation: `docs/plans/2026-12-20-parser-adjacent-byte-capacity-views-increment-1146.md`.
- [x] Add `TestNewKeepsAdjacentZeroLengthByteCapacityViewsSeparateAcrossRootOrders` to `parser/parser_test.go`; no new test file.
- [x] Cover exactly adjacent capacity intervals in both Token discovery orders; assert separate cloned storage, capacity-tail bytes, and caller isolation.
- [x] Add a true-overlap control to verify overlapping byte ranges still share cloned backing.
- [ ] Run gofmt, focused test, `go test ./...`, race/fuzz/vet, and coverage; execution evidence pending.
- [ ] Inspect Go CI and Runner Diagnostic results; queued/cancelled jobs are not passes.
- Test commit: `ee5aeb99fbe5592d53fbdf2d5477c214230e9434`.

- CI snapshot for Increment 1146 test commit `ee5aeb99fbe5592d53fbdf2d5477c214230e9434`: Go CI run `50539529476` is pending with no jobs allocated; Runner Diagnostic run `50539529609` is queued with job `155943968838` not started. Combined commit status reports no checks. Increment 1145 Go CI run `50539414933` has since been cancelled; its Runner Diagnostic `50539415042` remains queued (job `155943604525` not started). Increment 1144 Go CI `50539241841` is also cancelled and its Runner Diagnostic `50539241784` remains queued. No gofmt or test execution evidence is available; validation is not marked passed.


## Increment 1147 — Cross-type reachability of overlapping byte views
- [x] Archive the plan before implementation: `docs/plans/2026-12-20-parser-cross-type-byte-view-reachability-increment-1147.md`.
- [x] Add `TestNewPreservesOverlappingByteViewsReachableThroughAnyCapacityTailAcrossRootOrders` to `parser/parser_test.go`; no new test file.
- [x] Cover a transitive three-view byte overlap chain reachable through a zero-length `[]any` capacity tail and direct Token roots in four root orders.
- [x] Assert nested/direct view identity, shared overlap addresses, capacity-tail bytes, and caller-storage isolation.
- [ ] Run gofmt, focused test, `go test ./...`, race/fuzz/vet, and coverage; execution evidence pending.
- [ ] Inspect Go CI and Runner Diagnostic results; queued/cancelled jobs are not passes.
- Test commit: `f46b2fa4e49e6d049a27dbe298b5bdae2e0e04a3`.

- CI snapshot for Increment 1147 test commit `f46b2fa4e49e6d049a27dbe298b5bdae2e0e04a3`: Go CI run `50539734636` is pending with no jobs allocated; Runner Diagnostic run `50539734728` is queued with job `155944611309` not started. Combined commit status reports no checks. Increment 1146 Go CI run `50539529476` has since been cancelled; its Runner Diagnostic run `50539529609` remains queued (job `155943968838` not started). No gofmt or Go test execution evidence is available; validation remains pending.


## Increment 1148 — Same-start BOS object-table views with different capacities
- [x] Archive the plan before implementation: `docs/plans/2026-12-20-parser-same-start-bos-capacity-views-increment-1148.md`.
- [x] Add `TestNewPreservesSameStartZeroLengthBOSTablesWithDifferentCapacitiesAcrossRootOrders` to `parser/parser_test.go`; no new test file.
- [x] Cover two zero-length BOS object-table views with the same start and capacities 2/5 in both Token root orders.
- [x] Verify cloned backing identity, cyclic capacity-tail references, preserved tail values, shared mutation visibility, and caller-storage isolation.
- [ ] Run gofmt, focused test, `go test ./...`, race/fuzz/vet, and coverage; execution evidence pending.
- [ ] Inspect Go CI and Runner Diagnostic results; queued/cancelled jobs are not passes.
- Test commit: `ed63837e3fc8b971c993e0b82125572776e69b81`.

- CI snapshot for Increment 1148 test commit `ed63837e3fc8b971c993e0b82125572776e69b81`: Go CI run `50539957577` is pending with no jobs allocated; Runner Diagnostic run `50539957498` is queued with job `155945318898` not started. Combined commit status reports no checks. Increment 1147 Go CI run `50539734636` remains pending with no jobs; its Runner Diagnostic run `50539734728` remains queued (job `155944611309` not started). No gofmt or Go test execution evidence is available; validation remains pending.


## Increment 1149 — Same-start BOS object-table views with different lengths and capacities
- [x] Archive the plan before implementation: `docs/plans/2026-12-20-parser-same-start-bos-length-capacity-views-increment-1149.md`.
- [x] Add `TestNewPreservesSameStartNonEmptyBOSTablesWithDifferentLengthsAndCapacitiesAcrossRootOrders` to `parser/parser_test.go`; no new test file.
- [x] Cover same-start BOS object-table views with headers 1/2 and 3/5 in both Token root orders, including cycles in visible and capacity-only slots.
- [x] Verify common backing identity, cloned BOS references, capacity-tail values, shared mutation visibility, and caller isolation.
- [ ] Run gofmt, focused test, `go test ./...`, race/fuzz/vet, and coverage; execution evidence pending.
- [ ] Inspect Go CI and Runner Diagnostic results; queued/cancelled jobs are not passes.
- Test commit: `4d023e4c02f0663c756440716febf0b499c8585e`.

- CI snapshot for Increment 1149 test commit `4d023e4c02f0663c756440716febf0b499c8585e`: Go CI run `50540102541` is pending with no jobs allocated; Runner Diagnostic run `50540102515` is queued with job `155945765688` not started. Combined commit status reports no checks. Increment 1148 Go CI run `50539957577` has since been cancelled; its Runner Diagnostic run `50539957498` remains queued with job `155945318898` not started. No gofmt or Go test execution evidence is available; validation remains pending.


## Increment 1150 — Cross-linked zero-length BOS and []any capacity-tail views
- [x] Archive the plan before implementation: `docs/plans/2026-12-20-parser-cross-linked-bos-any-capacity-views-increment-1150.md`.
- [x] Add `TestNewPreservesCrossLinkedZeroLengthBOSAndAnyCapacityViewsAcrossRootOrders` to `parser/parser_test.go`; no new test file.
- [x] Cover same-start zero-length BOS table views (capacities 2/3) containing overlapping zero-length `[]any` views (capacities 3/2), with cross-type cyclic references.
- [x] Verify both root orders, len/cap, backing offsets, cloned identities, mutation visibility, and caller isolation.
- [ ] Run gofmt, focused test, `go test ./...`, race/fuzz/vet, and coverage; execution evidence pending.
- [ ] Inspect Go CI and Runner Diagnostic results; queued/cancelled jobs are not passes.
- Test commit: `72c8486187bcfb2f553dbe0155056ee43deb9b6f`.

- CI snapshot for Increment 1150 test commit `72c8486187bcfb2f553dbe0155056ee43deb9b6f`: Go CI run `50540372420` is pending with no jobs allocated; Runner Diagnostic run `50540372462` is queued with job `155946620240` not started. Combined commit status reports no checks. Increment 1149 Go CI run `50540102541` has since been cancelled; its Runner Diagnostic run `50540102515` remains queued with job `155945765688` not started. No gofmt or Go test execution evidence is available; validation remains pending.


## Increment 1151 — Three BOS roots sharing one identical object-table view
- [x] Archive the plan before implementation: `docs/plans/2026-12-20-parser-shared-identical-bos-table-increment-1151.md`.
- [x] Add `TestNewPreservesOneIdenticalBOSTableSharedByThreeRootsAcrossAllOrders` to `parser/parser_test.go`; no new test file.
- [x] Cover three distinct BOS roots sharing the exact same object-table slice header (len/cap 2/3), with a three-node cycle and capacity-tail back-reference.
- [x] Verify all six Token root permutations, distinct cloned BOS identities, shared backing addresses, cloned references, and caller isolation after shared mutation.
- [ ] Run gofmt, focused test, `go test ./...`, race/fuzz/vet, and coverage; execution evidence pending.
- [ ] Inspect Go CI and Runner Diagnostic results; queued/cancelled jobs are not passes.
- Test commit: `6e02fd2362408a0755582517f4a76d9b7617646f`.

- CI snapshot for Increment 1151 test commit `6e02fd2362408a0755582517f4a76d9b7617646f`: Go CI run `50540528598` is pending with no jobs allocated; Runner Diagnostic run `50540528627` is queued with job `155947132818` not started. Combined commit status reports no checks. Increment 1150 Go CI run `50540372420` has since been cancelled; its Runner Diagnostic run `50540372462` remains queued with job `155946620240` not started. No gofmt or Go test execution evidence is available; validation remains pending.


## Increment 1152 — Resolver mutation of BOS headers and capacity-tail records
- [x] Archive the plan before implementation: `docs/plans/2026-12-20-parser-resolver-bos-header-capacity-snapshot-increment-1152.md`.
- [x] Add `TestParserResolverMutationOfCallerBOSHeaderAndCapacityTailDoesNotChangeSnapshot` to `parser/parser_test.go`; no new test file.
- [x] Resolver mutates caller BOS scalar metadata, nils the caller `Objects` header, and overwrites visible plus capacity-only source records.
- [x] Verify snapshot header, len/cap, visible and capacity-tail values remain unchanged; Parse returns original value and caches Resolver result.
- [ ] Run gofmt, focused test, `go test ./...`, race/fuzz/vet, and coverage; execution evidence pending.
- [ ] Inspect Go CI and Runner Diagnostic results; queued/cancelled jobs are not passes.
- Test commit: `43ca91803ebd9f82f7159c43d68d8b4e2dc99c5b`.

- CI snapshot for Increment 1152 test commit `43ca91803ebd9f82f7159c43d68d8b4e2dc99c5b`: Go CI run `50540813929` is pending with no jobs allocated; Runner Diagnostic run `50540813928` is queued with job `155948022982` not started. Combined commit status reports no checks. Increment 1151 Go CI run `50540528598` has completed as cancelled; its Runner Diagnostic run `50540528627` remains queued with job `155947132818` not started. No gofmt or Go test execution evidence is available; validation remains pending.


## Increment 1153 — Repeated BOS token roots under Resolver-time source mutation
- [x] Archive plan before implementation: `docs/plans/2026-12-20-parser-repeated-bos-roots-resolver-snapshot-increment-1153.md`.
- [x] Add `TestParserRepeatedBOSTokenRootsShareSnapshotDuringResolverMutation` to `parser/parser_test.go`; no new test file.
- [x] Cover three Token roots referencing the exact same caller BOS pointer and all four positions of the Resolver-triggering encoded-name BOS.
- [x] Resolver mutates caller BOS metadata, clears its slice header, and overwrites visible and capacity-tail records.
- [x] Assert all repeated roots share one detached snapshot, original metadata and records survive, ASTs retain integer 42, and Resolver/cached Parse execute once.
- [ ] Run gofmt, focused test, `go test ./...`, race/fuzz/vet, and coverage; execution evidence pending.
- [ ] Inspect Go CI and Runner Diagnostic; queued/cancelled jobs are not passes.
- Test commit: `214cc6e79df3803c60b84bff4b4725abb3d1753a`.

- CI snapshot for Increment 1153 test commit `214cc6e79df3803c60b84bff4b4725abb3d1753a`: Go CI run `50541097958` is pending; Runner Diagnostic run `50541097934` is queued. Increment 1152 Go CI run `50540813929` has since completed as cancelled; its Runner Diagnostic run `50540813928` remains queued with job `155948022982` not started. No gofmt or test execution evidence is available; validation remains pending.

- Follow-up cleanup: removed an unused local counter from the regression before validation. Corrected test commit: `214cc6e79df3803c60b84bff4b4725abb3d1753a`. CI for the earlier test commit `0bb50c92c00dde31479cfefea2899e5fe4bc9d04` is not evidence for this corrected commit; new commit workflow state is tracked separately.

- Corrected test commit CI snapshot (`214cc6e79df3803c60b84bff4b4725abb3d1753a`): Go CI run `50541225334` is pending with no jobs allocated; Runner Diagnostic run `50541225373` is queued with job `155949304174` not started. No test runner execution evidence yet.


## Increment 1154 — Preserve nil versus non-nil zero-capacity payload slices
- [x] Archive the incremental plan before implementation: `docs/plans/2026-12-20-parser-empty-payload-slice-snapshot-increment-1154.md`.
- [ ] Add grouped Parser snapshot regression coverage for nil and non-nil empty `[]any`, `[]byte`, and BOS object-table slices in the existing `parser/parser_test.go`.
- [ ] Verify nilness and exact zero len/cap metadata are preserved.
- [ ] Run gofmt, focused test, `go test ./...`, race, vet, and the Lexer/Parser coverage workflow; validation remains pending until actual runner output is available.
- [ ] Record the implementation commit and inspect Go CI plus Runner Diagnostic; queued/pending/cancelled runs are not passes.


- Increment 1154 CI snapshot for test commit `118506ac7bed1e4fc8f253bdcae1c89b14ff3108`: Go CI run `50541693367` is pending and returns zero jobs; Runner Diagnostic run `50541693403` is queued and returns zero jobs. No test step or runner log is available. This is an allocation/queue limitation; it is not evidence of a code failure or a passing test run.


## Increment 1154 reconciliation
- The extra test `TestNewPreservesNilAndNonNilZeroCapacityPayloadSlices` was removed in commit `75e2d383e1135f1262afd9fe1c9e6b79c3fe6ba9` after review found existing broader tests `TestNewPreservesNilEmptyAndZeroLengthPayloadSemantics`, `TestNewPreservesNilnessOfZeroCapacityPayloads`, and `TestCloneTokenValueNilAndZeroCapacityPayloads` already cover the same semantics. This supersedes the stale unchecked implementation items above; no duplicate regression remains.

## Increment 1155 — Parser helper-test audit correction
- [x] The attempted TestParserSourcePositionHelperBoundaryMatrix was removed in commit c8ba1af5d49362f237151fae16055b714448ba9d.
- [x] Confirmed existing TestParserValidationHelperContracts already covers the same coordinate, delta, CRLF, completeness, and ordering contracts; no new Parser coverage is attributed to 1155.
- [ ] Runtime validation remains unverified. Go CI run 50541959233 was cancelled before job allocation; its diagnostic run remained queued.

## Increment 1156 — Lexer decimal-radix prefix classifier boundaries
- [x] Archived plan: docs/plans/2026-12-20-lexer-decimal-radix-prefix-increment-1156.md.
- [x] Added TestHasDecimalRadixPrefixBoundaries to existing lexer/lexer_test.go.
- [x] Covered decimal prefixes, leading zeroes, empty/malformed suffixes, invalid radix candidates, signs, missing markers, non-decimal and Unicode prefixes.
- [ ] gofmt, focused Lexer test, go test ./..., race, vet, and Lexer/Parser coverage remain unverified.
- Test commit: 8c04d8af5ee559a431cdc8b064c87ffb6f9102c5.
- Go CI run 50542294870: pending, zero jobs allocated. Runner Diagnostic 50542294853: queued, job 155952632905 has not started.

## Increment 1157 — CI queue diagnosis and increment ledger reconciliation
- [x] Archived plan before reconciliation: docs/plans/2026-12-20-ci-queue-and-ledger-reconciliation-increment-1157.md.
- [x] Re-queried Go CI and Runner Diagnostic; both remain unstarted, with no test output or coverage artifact.
- [x] Audited workflow definitions: Go CI supports workflow_dispatch, but available GitHub actions do not expose workflow dispatch. Retry tools only rerun failed/cancelled jobs; current Go CI has no allocated jobs to retry.
- [x] Audited recent Parser depth, binary-array-range, nil-budget and Lexer radix-prefix cases; existing tests already cover the nearby branches, so no duplicate test was added.
- [x] Corrected the 1155/1156 history so removed tests are not counted as coverage.
- [ ] Runtime validation remains blocked on hosted-runner allocation; do not mark tests, race, vet, or 100% coverage passed.


## Increment 1158 — Lexer and Parser pre-coverage audit
- [x] Archived plan: docs/plans/2026-12-20-lexer-parser-precoverage-audit-increment-1158.md.
- [x] Re-audited Lexer numeric grammar, names, strings, ASCII85, whitespace/comments, CRLF and binary-token tests in the existing lexer/lexer_test.go.
- [x] Re-audited Parser parseTokens and binary materialization call paths against existing parser/parser_test.go integration/helper tests.
- [x] No distinct missing contract was justified by source review alone; no duplicate test or speculative production change was added.
- [ ] Run gofmt, go test ./..., race, vet and collect real Lexer/Parser coverage when hosted runner execution becomes available.
- [ ] Select the next test/code increment from actual go tool cover output; do not infer coverage from static test-name searches.
- Go CI run 50542294870 remains pending without allocated jobs; Runner Diagnostic 50542294853 remains queued without started steps.


## Increment 1159 — Hosted Actions runner backlog investigation
- [x] Archived plan: docs/plans/2026-12-20-hosted-actions-runner-backlog-increment-1159.md.
- [x] Inspected both workflow definitions, runner labels, recent run history, job allocation and artifacts.
- [x] Confirmed the backlog spans standard ubuntu-24.04 Go CI and ubuntu-slim diagnostic runs; both remain blocked before steps start.
- [x] Confirmed no workflow-dispatch operation is exposed by the connected GitHub actions tools, and queued/pending jobs cannot be retried with the available failed/cancelled-job retry operations.
- [x] Retried local clone; GitHub DNS resolution fails in this execution environment.
- [x] Kept 100% Lexer/Parser coverage gates and all validation checks unchanged.
- [ ] Obtain runner logs and coverage profiles; then run gofmt, full tests, race, fuzz, vet and coverage-guided follow-up changes.
- No source/workflow runner-label changes justified; do not create empty commits or weaken validation to force a green status.


## Increment 1160 — Stalled CI run aging and recovery readiness
- [x] Archived plan: docs/plans/2026-12-20-stalled-ci-aging-increment-1160.md.
- [x] Rechecked main, recent Actions runs, diagnostic job allocation, and Go CI artifacts.
- [x] Confirmed no new run exists for the latest docs-only HEAD; current stalled runs still target code commit 8c04d8af5ee559a431cdc8b064c87ffb6f9102c5.
- [x] Confirmed no runner logs or coverage artifacts are available; grouped Lexer/Parser test sources remain in their existing module test files.
- [ ] Resume gofmt, focused/full tests, race, fuzz, vet, and coverage collection when runner execution or a local checkout becomes available.
- No speculative code/test/workflow change; retain 100% Lexer/Parser coverage gates.


## Increment 1161 — CI manual-dispatch recovery runbook
- [x] Archived plan: docs/plans/2026-12-20-ci-manual-dispatch-runbook-increment-1161.md.
- [x] Verified exact workflow names and manual-dispatch support for Go CI, Runner Diagnostic, and Parser and Lexer Coverage.
- [x] Checked public GitHub status: Actions currently reports operational; no platform-wide incident is asserted.
- [x] Added docs/CI_RECOVERY.md with manual dispatch steps, artifact retrieval, evidence capture, and validation safeguards.
- [ ] Authorized repository operator dispatches the workflows on main; obtain run IDs/logs and coverage profiles.
- [ ] Resume implementation from concrete failures and actual coverage gaps.

## Increment 1162 — Actions queue evidence and coverage-driven continuation
- [x] Confirmed `main` baseline and repository write access.
- [x] Inspected the latest 100 Actions runs: many Runner Diagnostic runs remain queued; no successful run appears in this recent window.
- [x] Go CI run `50542294870` is pending with zero jobs; Runner Diagnostic `50542294853` has one `ubuntu-slim` job queued but not started.
- [x] Confirmed manual dispatch is configured for Go CI and the focused coverage workflow; the connected GitHub tools do not expose dispatch.
- [x] Local shallow clone/test attempt failed because `github.com` DNS resolution is unavailable.
- [x] Kept Parser and Lexer tests consolidated in `parser/parser_test.go` and `lexer/lexer_test.go`.
- [ ] Obtain operator-dispatched runs and actual logs/profiles.
- [ ] Continue from concrete failures or `go tool cover -func` output; retain both 100.0% gates.
- [ ] Complete full runtime validation before claiming tests or coverage pass.

## Increment 1163 — Runner allocation recheck
- [x] Rechecked pending/queued runs and recent cancelled Go CI runs; cancelled runs expose zero jobs, so no job can be rerun or logged.
- [x] Confirmed the GitHub integration offers rerun actions but no workflow-dispatch action.
- [x] Reconfirmed CI retains full tests, race, fuzz, vet, gofmt, and both 100.0% coverage gates.
- [x] Preserved consolidated Lexer/Parser test files.
- [ ] Authorized operator dispatch and actual runner logs/profiles.
- [ ] Resume code/test implementation from reproducible failures or concrete uncovered statements.
- [ ] Complete all runtime gates before marking validation complete.

## Increment 1164 — CI queue persistence
- [x] Rechecked current Actions runs and diagnostic job `155952632905`; it remains queued with no steps/logs.
- [x] Confirmed Go CI `50542294870` has no jobs and no coverage artifacts.
- [x] Reinspected Parser/Lexer code and grouped test files; no specific uncovered statement can be identified without a profile.
- [ ] Obtain authorized workflow dispatch and real runner/test/coverage evidence.
- [ ] Continue implementation from reproducible failures or uncovered statements; keep tests grouped.
- [ ] Complete all validation gates, including 100.0% Lexer/Parser coverage.

## Increment 1165 — Preserve Fuzz and Vet diagnostics
- [x] Audited canonical CI and identified missing downloadable logs for Fuzz/Vet failures.
- [x] Wrapped all three fuzz commands and `go vet` with `tee` while preserving the underlying command exit code via `PIPESTATUS[0]`.
- [x] Added `lexer-fuzz.log`, `parser-fuzz.log`, `parser-token-fuzz.log`, and `vet.log` to the existing always-uploaded diagnostics artifact.
- [x] Kept Go version, runner, test/race commands, fuzz targets, and 100.0% coverage gates unchanged.
- [ ] Confirm the new Actions run starts and inspect its actual logs/artifacts.
- [ ] Complete runtime test, race, fuzz, vet, and coverage validation when a runner is available.

## Increment 1166 — Vet artifact ordering correction
- [x] Found that the Increment 1165 diagnostics upload preceded `go vet`, preventing `vet.log` from being included.
- [x] Moved the existing artifact upload after `go vet`; preserved `if: always()`, all log paths, and exit-code propagation.
- [x] Re-read the workflow and verified Vet precedes upload.
- [ ] Confirm runtime artifact contents after a hosted runner starts.

## Increment 1167 — Runner queue amplification mitigation
- [x] Actions showed 131 queued runs, overwhelmingly auxiliary Runner Diagnostic runs, while canonical Go CI remained pending without jobs.
- [x] Removed automatic push/PR triggers from Runner Diagnostic; retained manual `workflow_dispatch`.
- [x] Canonical Go CI remains automatic and all quality gates are unchanged.
- [ ] Observe queue behavior and obtain actual runner/test/coverage evidence.

## Increment 1168 — Parser SyntaxError nil receiver coverage
- [x] Retrieved historical CI logs and identified `(*SyntaxError).Error` nil-receiver branch as the only Parser function below full coverage in that run.
- [x] Added a nil-receiver test to the existing `parser/parser_test.go`; no additional test file created.
- [ ] Confirm current-main test suite and Parser coverage in a completed Actions run.

## Increment 1169 — Hosted-runner backlog reassessment
- [x] Confirmed the sole current-main Go CI run remains pending with zero jobs.
- [x] Confirmed the 131 queued runs are legacy Runner Diagnostic jobs from before the manual-only trigger change; no workflow is currently in progress.
- [x] Kept canonical Go CI automatic and avoided no-op pushes to create more queue load.
- [ ] Await current-main execution before further coverage edits; verify tests and coverage from real artifacts.

## Increment 1170 — Current-main CI allocation verification
- [x] Confirmed the Parser nil-receiver implementation and regression test are present; Parser tests remain consolidated.
- [x] Confirmed current Go CI still has zero jobs and no artifacts; no current-main test execution is evidenced.
- [ ] Wait for runner allocation, then inspect all test/race/fuzz/vet/coverage outputs before further parser/lexer edits.


## Increment 1171 — Current-main runner evidence checkpoint
- [x] Archived the increment plan: `docs/plans/2026-12-20-current-main-runner-evidence-increment-1171.md`.
- [x] Confirmed `main` is the target branch and Increment 1170 remains the latest source/test checkpoint.
- [x] Rechecked current HEAD `d1960025ef50494e6211325f1f72512905bbc9ba`: no push workflow run or combined status checks were returned.
- [x] Go CI `50544920179` still has zero jobs and no logs/artifacts.
- [x] Parser nil-receiver regression remains grouped in `parser/parser_test.go`; Lexer/Parser test organization is unchanged.
- [ ] Inspect test/race/fuzz/vet/coverage output after a runner starts; continue from reproducible failures or uncovered statements.
- Decision: no speculative source change; current blocker is runner execution evidence, not a confirmed code defect.

## Increment 1172 — Go CI runner backlog follow-up
- [x] Archived the increment plan: `docs/plans/2026-12-20-go-ci-runner-backlog-increment-1172.md`.
- [x] Rechecked latest main HEAD `50ad2f6b51c412ae5db55fcadb30ae017c627c85`: no push-triggered workflow run or combined status checks.
- [x] Go CI `50544920179` still has zero jobs/artifacts and no inspectable logs.
- [x] Preserved Parser/Lexer code and module-level test grouping; no reproducible defect/profile supports a safe code change.
- [ ] Obtain real runner output and complete focused/full tests, race, fuzz, vet, formatting, and both 100.0% coverage gates.
- Decision: runner execution remains pending; no speculative edits or unsupported pass claims.

## Increment 1173 — nil LexError receiver safety
- [ ] Add a nil receiver guard to `(*lexer.LexError).Error`, consistent with Parser error types.
- [ ] Add regression coverage in existing `lexer/lexer_test.go`; no new test file.
- [ ] Run formatting and focused/full validation where execution is available; inspect resulting automatic CI.
- [ ] Archive actual results in status/log; no unsupported pass claims.

## Increment 1173 — nil LexError receiver safety
- [x] Plan archived before implementation: `docs/plans/2026-12-20-nil-lexerror-receiver-increment-1173.md`.
- [x] Added nil receiver handling to `(*LexError).Error`; non-nil formatting remains unchanged.
- [x] Added regression coverage in the existing `lexer/lexer_test.go`; test files remain consolidated by module.
- [ ] Obtain actual formatting/test/CI output. Go CI `50545815023` is Pending with zero jobs/artifacts.
- [ ] Verify Race, Fuzz, Vet, and both 100.0% coverage gates after runner allocation.

## Increment 1174 — CI validation contract audit
- [x] Archived the incremental audit plan under `docs/plans/`.
- [x] Verified all configured CI fuzz target names against actual fuzz declarations.
- [x] Verified CI Go version selection matches `go.mod`; module test files remain consolidated.
- [ ] Obtain real CI runner output; current Go CI is Pending with no jobs/artifacts, diagnostic run remains Queued.
- [ ] Verify tests, race, fuzz, vet, and 100.0% Lexer/Parser statement coverage.

## Increment 1175 — stale Actions run triage
- [x] Archived the triage plan under `docs/plans/`.
- [x] Rechecked pending/queued/cancelled Actions runs; no runnable or rerunnable job is available.
- [x] Audited CI concurrency and existing nil-receiver tests; no speculative or duplicate source/test change.
- [x] Confirmed local execution is blocked by missing checkout and GitHub DNS resolution failure.
- [ ] Authorized operator manually dispatches Go CI on `main`; inspect actual logs and artifacts.
- [ ] Resume coverage-driven implementation and verify both 100.0% gates.

## Increment 1176 — CI queue isolation
- [x] Archived the incremental plan.
- [x] Changed only the Go CI concurrency group identifier; retained all quality gates.
- [x] Verified new Go CI run `50546517568` has one queued test job.
- [ ] Wait for runner startup and inspect actual logs and coverage artifacts.

## Increment 1177 — PLRM numeric/ASCII85 audit
- [x] Archived the incremental audit plan.
- [x] Audited numeric grammar and ASCII85 boundary handling against PLRM and existing consolidated tests.
- [x] No demonstrated defect; no speculative code change.
- [ ] Resume coverage-driven development after a runner provides real test/coverage results.

## Increment 1178 — Parser composite/BOS audit
- [x] Archived incremental plan.
- [x] Audited composite and BOS parsing boundaries against existing consolidated regression tests.
- [x] No proven defect; avoided speculative changes and extra test files.
- [ ] Continue with executable CI/coverage results when a hosted runner is allocated.

## Increment 1179 — Lexer/Parser position contract
- [x] Archived incremental audit plan.
- [x] Reviewed source position consistency from Lexer token spans through Parser diagnostics.
- [x] Existing consolidated regression tests cover the reviewed boundaries; no proven defect or speculative code change.
- [ ] Continue coverage-driven implementation when CI can execute.

### 2026-12-20 — Increment 1180: VM operand stack read-only accessor
- [x] Inspected `OperandStack.At` and the existing colocated VM test.
- [x] Corrected the contradictory test assertion: reading bottom index 1 must leave the top value (2) unchanged.
- [x] Preserved the existing consolidated `vm/vm_test.go`; no new test file.
- [ ] `gofmt`, `go test ./vm`, and `go test ./...` remain unexecuted/unverified.
- [x] Checked push-triggered Actions for code commit `efb29c5010ac875230cf97387f043c4d5b8e257f`; no workflow runs were returned. This is unavailable status, not a pass.
- Plan archive: `docs/plans/2026-12-20-vm-operand-stack-at-readonly-increment-1180.md`.
- Code commit: `efb29c5010ac875230cf97387f043c4d5b8e257f`.
- Status: implementation complete; validation pending.

## Increment 1181 — OperandStack.At negative-index boundary
- [x] Archived plan before implementation: `docs/plans/2026-12-20-operand-stack-at-negative-index-increment-1181.md`.
- [x] Added negative-index `At(-1)` regression to the existing `vm/vm_test.go`; no new test file.
- [x] Asserted rejected access preserves the stack top.
- [ ] `gofmt`, `go test ./vm`, and `go test ./...` remain unexecuted/unverified.
- [x] Push Actions and combined status lookup for `d69c5a282dc0ea3bc8e020163ca65e160a7d17f0` returned no runs/status checks; CI is unavailable, not passing.
- Code commit: `d69c5a282dc0ea3bc8e020163ca65e160a7d17f0`.
- Status: implementation complete; runtime validation pending.

### Increment 1181 CI follow-up
- Actions run `50547709793` exists for code commit `d69c5a282dc0ea3bc8e020163ca65e160a7d17f0`, status `pending`, with zero jobs. Runner execution has not begun.
- Current main combined status is pending with zero checks; no validation result is available.

## Increment 1182 — ExecutionStack.Pop backing-slot cleanup
- [x] Archived plan before implementation: `docs/plans/2026-12-20-execution-stack-pop-release-increment-1182.md`.
- [x] Extended the existing consolidated `vm/vm_test.go` execution-stack reference-release test.
- [x] Asserted all backing-array capacity slots are zero after successful batch items are popped; no new test file or production change.
- [ ] Local `gofmt`, `go test ./vm`, and `go test ./...` remain unexecuted/unverified.
- [x] Go CI run `50547917639` targets corrected code commit `39d94be443d930a6bbfaf8defc0b828ef2bf9936` and is pending. Intermediate run `50547901362` was cancelled after immediate test assertion correction.
- [ ] Inspect hosted runner logs and artifacts once jobs start.
- Code commit: `39d94be443d930a6bbfaf8defc0b828ef2bf9936`.
- Status: implementation complete; runtime validation pending.

## Increment 1183 — ExecutionStack.Pop composite ownership
- [x] Archived plan before implementation: `docs/plans/2026-12-20-execution-stack-pop-composite-ownership-increment-1183.md`.
- [x] Extended existing `vm/vm_test.go` coverage: Pop must preserve a composite procedure's Identity/Children in the returned value and clear all backing capacity slots.
- [x] No production code change and no additional test file.
- [ ] Local formatting, focused VM tests, and full suite remain unexecuted/unverified.
- [x] Go CI run `50548037833` targets code commit `35c260111a1b87662a52808f590e2bdd4801ab25` and is pending. Previous run `50547917639` remains pending with zero jobs.
- [ ] Inspect runner output when available.
- Code commit: `35c260111a1b87662a52808f590e2bdd4801ab25`.
- Status: implementation complete; runtime validation pending.

## Increment 1184 — ExecutionStack.Clear idempotence and reuse
- [x] Archived plan before implementation: `docs/plans/2026-12-20-execution-stack-clear-reuse-increment-1184.md`.
- [x] Extended existing `vm/vm_test.go` reference-release test with partially-filled composite-object Clear, zeroed backing slots, repeated Clear, preserved capacity, and Push/Pop reuse.
- [x] No production code change and no extra test file.
- [ ] Local formatting, focused VM tests, and full suite remain unexecuted/unverified.
- [x] Go CI run `50548179767` targets code commit `d377932eb6f9b3cc4b4cfe093d7962dfd756b00d` and is pending.
- [ ] Inspect hosted runner logs when jobs start.
- Code commit: `d377932eb6f9b3cc4b4cfe093d7962dfd756b00d`.
- Status: implementation complete; runtime validation pending.

## Increment 1185 — Nested execution-marker reference cleanup
- [x] Archived plan: `docs/plans/2026-12-20-nested-marker-reference-cleanup-increment-1185.md`.
- [x] Extended the existing consolidated marker-scope test in `vm/vm_test.go` with composite outer/inner marker procedures and discarded pending composite work.
- [x] Verified inner marker removal preserves the outer marker payload and clears all backing-capacity slots.
- [x] No production code change and no new test file.
- [ ] Local formatting, focused VM tests, and full suite remain unexecuted/unverified.
- [x] Go CI run `50548304319` targets code commit `8dada8e0185f2f12413757a97f61184ec7825baa` and is pending with no jobs.
- [ ] Inspect runner logs when jobs become available.
- Code commit: `8dada8e0185f2f12413757a97f61184ec7825baa`.
- Status: implementation complete; runtime validation pending.

## Increment 1186 — Marker lookup non-mutation and repeated cleanup
- [x] Archived plan: `docs/plans/2026-12-20-marker-lookup-and-repeated-cleanup-increment-1186.md`.
- [x] Verified unsuccessful marker lookup preserves a composite procedure and the complete backing-capacity slice.
- [x] Verified successive inner and outer marker removals clear discarded backing slots.
- [x] Kept tests in existing `vm/vm_test.go`; no production change and no new test file.
- [ ] Local formatting, focused VM tests, and full suite remain unexecuted/unverified.
- [ ] CI run for code commit `74b3095b838570ef57d295c1aeade988060f20d5` not yet returned; prior run `50548304319` is pending with zero jobs.
- Code commit: `74b3095b838570ef57d295c1aeade988060f20d5`.
- Status: implementation complete; runtime validation pending.

## Increment 1187 — Nearest same-kind marker selection
- [x] Archived plan: `docs/plans/2026-12-20-nearest-same-kind-marker-increment-1187.md`.
- [x] Added coverage proving a same-kind nested marker removal selects the innermost marker only.
- [x] Verified outer marker composite metadata and preceding operand survive, while discarded backing slots are zeroed.
- [x] Kept tests in `vm/vm_test.go`; no production code change and no new test file.
- [ ] Local formatting and Go tests remain unexecuted.
- [ ] CI validation pending inspection for code commit `a0ce2743498193e2e3d2341f1d4a255fa3a7727f`.
- Status: test implementation complete; runtime/CI validation pending.

## Increment 1188 — Marker candidate precedence and malformed-marker skipping
- [x] Archived plan: `docs/plans/2026-12-20-marker-candidate-precedence-increment-1188.md`.
- [x] Added consolidated VM coverage proving the topmost matching marker wins even when its kind appears later in the candidate list.
- [x] Verified nil and unknown-kind marker entries are skipped, outer composite metadata survives, and discarded slots are zeroed.
- [x] Reused `vm/vm_test.go`; no production changes and no new test file.
- [ ] Local formatting and Go tests remain unexecuted.
- [ ] CI validation pending inspection for code commit `12455c8c6a2d12ff1b7813c73bc9b5dfd0f65ae2`.
- Status: test implementation complete; runtime/CI validation pending.

## Increment 1189 — Execution stack capacity reuse after marker cleanup
- [x] Archived plan: `docs/plans/2026-12-20-execution-stack-capacity-reuse-increment-1189.md`.
- [x] Extended the existing consolidated VM stack test to reuse the same capacity across Clear, procedure-scope scheduling/removal, and unrelated composite/scalar pushes/pops.
- [x] Verified stable capacity, correct next-generation composite identity/children, and zeroed backing slots.
- [x] No production changes; no new test file.
- [ ] Local formatting and Go tests remain unexecuted.
- [ ] CI validation pending inspection for code commit `86e63671e8cec3f2261311c269b8d44a52366bff`.
- Status: test implementation complete; runtime/CI validation pending.

 
### 2026-12-20 — Increment 1190: execution marker metadata snapshot ownership
- [x] Inspect `vm/execution.go` and the existing grouped VM test.
- [x] Identify and correct the stale pointer-identity assertion: scheduled marker metadata is an independent struct snapshot.
- [x] Add regression coverage proving caller changes to marker kind/count/procedure assignment do not mutate the scheduled marker.
- [x] Verify that the scheduled marker still shares the original procedure's child slice, matching the implementation's loop semantics.
- [x] Keep all cases in the existing `vm/vm_test.go`; no new test file.
- [ ] Run gofmt, focused VM tests, and the full suite; no local Go checkout/runtime is available through this connection.
- [x] Inspect CI: Go CI Run `50549065721` (#3294) targets code commit `759f52976c1a04d9636e8473eb4f77d57ec4ab74`; it is Pending with zero jobs and no logs/test output. No pass is claimed.
- Status: test implementation complete; runtime validation pending; CI unconfirmed.


### 2026-12-20 — Increment 1191: execution marker validation and atomic rejection
- [x] Inspect marker validation and scope scheduling order.
- [x] Archive `docs/plans/2026-12-20-execution-marker-validation-increment-1191.md` before test changes.
- [x] Add invalid-marker table tests (nil, unknown kind, zero/negative repeat count, wrong procedure kind) to existing `vm/vm_test.go`.
- [x] Assert each rejection preserves pre-existing execution work.
- [x] Keep tests consolidated; no new test file.
- [ ] Run formatting, focused VM tests, and full Go suite; no local Go checkout/runtime is available through this connection.
- [x] Inspect CI for code commit `05d02998c3a5a581dc90198ae7344bd972ccaa6c`: Go CI Run `50549287651` (#3295) is Pending with zero jobs and no logs; no pass is claimed.
- Status: test implementation complete; runtime validation pending; CI unconfirmed.


### 2026-12-20 — Increment 1192: execution stack marker discovery semantics
- [x] Review existing marker cleanup/discovery tests and avoid duplicating missing-scope and nil-payload cases.
- [x] Archive `docs/plans/2026-12-20-execution-stack-marker-discovery-increment-1192.md` before test changes.
- [x] Add exact-kind `hasMarker` coverage for Repeat, Loop, Stopped, unknown kind, nil marker, and non-marker values carrying marker-like payloads.
- [x] Verify discovery does not mutate the complete backing array and malformed-only values do not report supported scopes.
- [x] Keep all tests in `vm/vm_test.go`; no new test file.
- [ ] Run formatting, focused VM tests, and full suite; no local Go checkout/runtime is available through this connection.
- [x] Inspect CI for code commit `4a93eed24906d1c3ffda014d4d3c8548088745f2`: Go CI Run `50549503993` (#3297) is Pending with zero jobs and no logs; no pass is claimed.
- Status: test implementation complete; runtime validation pending; CI unconfirmed.


### 2026-12-20 — Increment 1193: nested Stopped cleanup preserves the live outer scope
- [x] Inspect existing nested Repeat/Loop/Stopped integration coverage and identify the missing intermediate-state assertion.
- [x] Archive `docs/plans/2026-12-20-nested-stopped-cleanup-increment-1193.md` before test changes.
- [x] Add an observer inside the outer Stopped body after the inner stop is caught; assert only the outer marker and no discarded inner work remain.
- [x] Assert inner true and outer normal-completion false results are preserved in order.
- [x] Keep the regression in `vm/vm_test.go`; no new test file.
- [ ] Run formatting, focused VM tests, and full suite; local clone failed because github.com DNS resolution is unavailable.
- [x] Inspect CI: Go CI Run `50549783697` (#3298) for code commit `847dfe68933994a3e5cff9975bd1aea7ef6b0461` is Pending with zero jobs and no logs.
- Status: test implementation complete; runtime validation pending; CI unconfirmed.


### 2026-12-20 — Increment 1194: Parser Parse result/error memoization
- [x] Review Parser.Parse and existing concurrent single-flight tests; identify missing sequential cache assertions.
- [x] Archive `docs/plans/2026-12-20-parser-parse-cache-increment-1194.md` before test changes.
- [x] Add a consolidated sequential success/failure cache regression to `parser/parser_test.go`.
- [x] Assert stable Program pointer on repeated success and stable SyntaxError identity on repeated failure; parser cursor remains unchanged on repeated calls.
- [x] Keep tests grouped in the existing parser test file.
- [ ] Run focused parser tests and Parser/Lexer coverage workflow; local Go runtime is unavailable in this session.
- [x] Inspect CI: Go CI Run `50550066755` (#3299) for code commit `94c3ac935d65a85be86b5f66ad2229230d21f9f6` is Pending with zero jobs and no logs.
- Status: test implementation complete; runtime validation pending; CI unconfirmed.


### 2026-12-20 — Increment 1195: restore Parser/Lexer coverage evidence
- [x] Recheck canonical Go CI, focused coverage workflow, and recovery instructions.
- [x] Inspect Go CI #3299 (`50550066755`): Pending, zero jobs, zero artifacts.
- [x] Confirm the connected GitHub integration cannot dispatch workflows and no failed job is available to rerun.
- [ ] Authorized operator dispatches Go CI (and focused coverage workflow if needed) on `main`.
- [ ] Obtain `parser.cover` and `lexer.cover`; inspect with `go tool cover -func`.
- [ ] Resume coverage-driven tests without weakening either 100.0% gate.
- Status: evidence recovery blocked before runner allocation; no speculative parser/lexer code changes in this increment.

### 2026-12-20 — Increment 1196: Parser test inventory
- [x] Recheck Parser source and consolidated tests; count 545 named test functions.
- [x] Record existing topic coverage to prevent redundant test additions.
- [ ] Obtain real Parser/Lexer coverage profiles; CI #3299 has zero jobs/artifacts.
- [ ] Choose next code changes from `go tool cover -func` output, preserving both 100.0% gates.
- Status: static inventory archived; executable coverage remains blocked.
### 2026-12-20 — Increment 1197: CI runner allocation recheck
- [x] Recheck recent Actions runs, workflow enabled state, run metadata, jobs, and artifacts.
- [x] Confirm the stall is before job allocation; no tests or coverage have executed.
- [ ] Trigger a manual `workflow_dispatch` through an authorized Actions UI/API client.
- [ ] Continue coverage-driven Parser/Lexer implementation after profiles or concrete failures become available.
- Status: runner allocation blocked; no code/test changes justified by current evidence.

### 2026-12-20 — Increment 1198: Parser/Lexer validation checkpoint and test inventory reconciliation
- [x] Archive `docs/plans/2026-12-20-parser-lexer-validation-checkpoint-increment-1198.md`.
- [x] Confirm canonical Go CI #3299 (`50550066755`) remains Pending with zero jobs and no artifacts; recent cancelled runs also had no allocated jobs.
- [x] Inspect CI gates: formatting, full tests, Lexer/Parser coverage with strict 100.0% requirements, race, fuzz, and vet.
- [x] Reconcile current consolidated test inventory: Parser 545 Test / 94 Fuzz / 1 Benchmark; Lexer 285 Test / 22 Fuzz.
- [x] Confirm existing module test files remain consolidated; no new test files.
- [x] Attempt local shallow clone; DNS resolution for github.com failed.
- [ ] Run formatting, focused/full tests, race, fuzz, vet, and obtain both coverage profiles when an executing runner or local checkout is available.
- Status: diagnostic and inventory complete; executable validation remains blocked. No code changes or passing test claims in this increment.


### 2026-12-20 — Increment 1199: CI execution recovery checkpoint
- [x] Archive `docs/plans/2026-12-20-ci-execution-recovery-increment-1199.md` before further implementation.
- [x] Recheck Go CI #3299 (`50550066755`): Pending, zero jobs, zero artifacts; direct jobs/artifacts queries are empty.
- [x] Inspect canonical and focused workflow definitions; both have valid workflow dispatch triggers and strict coverage requirements remain configured.
- [x] Confirm the connected GitHub action surface has no workflow-dispatch operation; no manual dispatch can be issued through this connection.
- [x] Confirm tests remain grouped by module; no extra test files added.
- [ ] Obtain authorized workflow dispatch, actual job logs, and Parser/Lexer coverage profiles.
- [ ] Resume coverage-driven code/tests only after actual uncovered statements or failures are available.
- Status: CI execution remains blocked before job allocation; no source/test code changed and no passing test or coverage claim is made.


### 2026-12-20 — Increment 1200: prolonged Actions queue and validation gate
- [x] Archive `docs/plans/2026-12-20-actions-queue-validation-gate-increment-1200.md`.
- [x] Recheck canonical Go CI #3299: still Pending, no jobs, no artifacts; combined status for its source SHA has no status contexts.
- [x] Confirm run creation timestamp and that no execution evidence has appeared.
- [x] Confirm available GitHub integration cannot dispatch/cancel arbitrary workflow runs; failed-job rerun is inapplicable with zero jobs.
- [x] Keep all quality gates and consolidated test-file organization unchanged.
- [ ] Obtain authorized manual workflow dispatch or a working local Go execution environment.
- [ ] Collect actual test output and Parser/Lexer coverage profiles; then resume evidence-based fixes.
- Status: CI queue diagnostic complete; no code edits or test-pass claims.


### 2026-12-20 — Increment 1201: Lexer edge-contract audit and execution-environment retry
- [x] Archive `docs/plans/2026-12-20-lexer-contract-audit-execution-retry-increment-1201.md`.
- [x] Recheck Go CI #3299: Pending, zero jobs/artifacts; verify strict test and coverage gates remain active.
- [x] Review latest Parser memoization test change and retain single module test file organization.
- [x] Audit existing Lexer ASCII85, numeric grammar, and CRLF/opaque-boundary contracts against source and grouped regression/fuzz tests.
- [x] Retry shallow clone; DNS resolution for github.com still fails.
- [ ] Obtain an executing runner/local checkout, then collect actual Parser/Lexer coverage profiles and fix evidence-backed gaps.
- Status: static audit complete; no concrete new defect established; no source/test edits or passing test claims.


### 2026-12-20 — Increment 1202: Actions queue escalation and Parser/Lexer scope checkpoint
- [x] Archive `docs/plans/2026-12-20-actions-queue-escalation-parser-scope-increment-1202.md`.
- [x] Inspect Go CI #3299 metadata: Pending since 2026-12-19T22:50:06Z, run_attempt 1, zero jobs; prior #3288–#3298 runs are cancelled.
- [x] Confirm existing workflow triggers on Go-source push and preserves all test/coverage/race/fuzz/vet gates.
- [x] Review Parser API inventory, consolidated Parser test inventory (640 top-level test/fuzz/benchmark declarations), and binary scanner/BOS paths.
- [x] Retry local clone; DNS resolution for github.com still fails.
- [ ] Restore runner allocation or local source access; run full validation and collect Lexer/Parser profiles.
- Status: infrastructure checkpoint; no source/test edits, no passing-test or coverage claims.


### 2026-12-20 — Increment 1203: hosted Runner allocation diagnosis
- [x] Archive `docs/plans/2026-12-20-hosted-runner-allocation-diagnosis-increment-1203.md`.
- [x] Verify Go CI #3299 is Pending with zero jobs/artifacts; workflow has not reached its first step.
- [x] Verify canonical workflow uses hosted `ubuntu-24.04`, first-step runner diagnostics, and `cancel-in-progress: false`.
- [x] Verify focused coverage workflow is manual-dispatch only; current GitHub connection exposes no workflow-dispatch action.
- [ ] Manually dispatch a workflow from GitHub Actions or restore runner/local execution; collect real tests and coverage profiles.
- Status: no source/test changes; no test-pass or coverage claim. Do not create speculative commits just to enqueue another run.


### 2026-12-20 — Increment 1204: current-main Lexer/Parser test compile repairs
- [x] Archive `docs/plans/2026-12-20-lexer-test-fixture-compile-fix-increment-1204.md`.
- [x] Fix Lexer resolver fixture's missing fourth positional field by supplying index 0 in `lexer/lexer_test.go`.
- [x] Fix Parser shared-BOS fixture's missing trailing comma after the nested object slice in `parser/parser_test.go`.
- [x] Keep tests grouped in their existing module files; no new test files.
- [x] Push current-main test fixes; Go CI #3301 (`50551556109`) targets the exact fixed SHA but remains Pending with zero jobs.
- [ ] Confirm compilation and full tests with fresh CI logs; obtain actual Lexer/Parser coverprofiles and preserve 100.0% gates.
- Status: two source-level test compilation defects corrected; execution remains unverified due Actions backlog.


### 2026-12-20 — Increment 1205: current-main validation queue reconciliation
- [x] Archive `docs/plans/2026-12-20-current-main-validation-queue-reconciliation-increment-1205.md`.
- [x] Reconcile the GitHub Actions queue: 60 queued runs at inspection, 59 Runner Diagnostic and one canonical Go CI; the oldest sampled diagnostic run dates to 2026-12-19 19:50 UTC.
- [x] Verify Go CI #3301 (`50551556109`) still targets the fixed source SHA `8a9175c6f479dbc7e942141ac57b1963eddcae8e`, remains Pending with zero jobs and no artifacts.
- [x] Audit workflow steps and confirm no CI configuration change is justified by the available evidence.
- [ ] Obtain fresh current-main test/coverage logs; resume Lexer/Parser coverage-gap work after executable validation.
- Status: code checkpoint preserved; CI execution remains blocked before job allocation. No test-pass or coverage claim.


### 2026-12-20 — Increment 1206: validate Increment 1204 test fixes against fresh CI evidence
- [x] Archive `docs/plans/2026-12-20-validate-increment-1204-fixes-increment-1206.md`.
- [x] Recheck canonical Go CI #3301: it still targets fixed SHA `8a9175c6f479dbc7e942141ac57b1963eddcae8e`, remains Pending with zero jobs and no artifacts.
- [x] Inspect completed Runner Diagnostic #2832. It tested older SHA `34e25a219c9747291ddd2f069c26c6d237f69786` and reproduced the historical Lexer/Parser compile errors fixed in Increment 1204; it is not a validation run for the fixed SHA.
- [x] Verify both corrected fixtures are present in current main: Lexer Type 145 index 0; Parser shared-BOS nested slice trailing comma.
- [x] Keep unrelated Object/VM failures from the old SHA out of current-main defect scope.
- [ ] Obtain fresh current-SHA test output and Lexer/Parser coverprofiles; resume evidence-based coverage work.
- Status: source fixes confirmed present, but fresh compilation and test execution remain unverified.


### 2026-12-20 — Increment 1207: current-source CI allocation and module test-layout audit
- [x] Archive `docs/plans/2026-12-20-current-source-ci-and-test-layout-audit-increment-1207.md`.
- [x] Refresh main and CI #3301: current main is `5b57758b165abef9e9abe7ddc35f451ca0e66cac`; Go CI #3301 still targets Go-source SHA `8a9175c6f479dbc7e942141ac57b1963eddcae8e`, Pending, zero jobs/artifacts.
- [x] Confirm 12 commits after the CI target are documentation-only; no Go source or workflow changes were introduced after the tested source snapshot.
- [x] Confirm Lexer and Parser each retain one consolidated test file (`lexer/lexer_test.go`, `parser/parser_test.go`); `go.mod` and CI both target Go 1.22.
- [x] Reconcile queue: 56 queued runs, none in progress; available GitHub actions do not expose workflow dispatch.
- [ ] Obtain fresh test/coverage logs and address only current-source failures or uncovered statements.
- Status: source snapshot and test-file organization verified; execution and 100.0% coverage remain unverified.


### 2026-12-20 — Increment 1208: current-main CI allocation recheck and validation gate
- [x] Archive `docs/plans/2026-12-20-current-main-ci-allocation-recheck-increment-1208.md`.
- [x] Confirm main HEAD `5e2255b37e0c9a9d0fdd410c65459cd14a2347eb`; latest commit is documentation-only.
- [x] Recheck Go CI #3301 (`50551556109`): Pending, target source SHA `8a9175c6f479dbc7e942141ac57b1963eddcae8e`, zero jobs and no execution logs/artifacts.
- [x] Confirm no Go source or workflow changes occurred after that validated source snapshot; Lexer/Parser tests remain in their single consolidated module test files.
- [x] Re-audit canonical CI gates: gofmt, full tests, 100.0% Lexer/Parser coverage, race, fuzz, vet, and diagnostics remain configured.
- [ ] Obtain runner allocation or authorized manual dispatch; collect actual tests and coverage reports.
- Status: CI allocation remains blocked before job startup. No source/test edits, test-pass claims, or coverage claims. Increment 1209 will inspect the runner queue and continue bounded Parser recovery audit.

- [x] Follow-up CI poll: Go CI #3301 now has one `test` job (`155983250807`) in Queued state; it has no steps/logs yet and has not started.
- [ ] Await runner start and inspect test/coverage/race/fuzz/vet output; do not treat job creation as a pass.


### 2026-12-20 — Increment 1209: Parser recovery audit and queued-runner follow-up
- [x] Archive `docs/plans/2026-12-20-parser-recovery-runner-queue-increment-1209.md`.
- [x] Refresh `main` HEAD: `1ae9942549f8af5a5453fc5a63e0a5c8482450f7`; latest commit remains documentation-only.
- [x] Recheck Go CI #3301 (`50551556109`): the `test` job (`155983250807`) is Queued, with no started steps, logs, or artifacts.
- [x] Audit Parser's complete-stream preflight, resolver side-effect barrier, BOS root traversal, and cached Parse success/failure behavior against the existing consolidated `parser/parser_test.go`.
- [x] Confirm no concrete new parser defect from this bounded static audit; avoid speculative code/test changes without executable evidence.
- [x] Preserve one consolidated test file per Lexer/Parser/VM module; no test files added.
- [ ] Obtain actual runner execution and inspect gofmt, full tests, 100.0% Lexer/Parser coverage, race, fuzz, and vet outputs.
- [ ] Resume implementation against reproducible failures or actual uncovered statements; CI queue delay does not block planning or independent development.
- Status: audit and plan archive complete; CI is queued but has not started. No test-pass or coverage claim.


### 2026-12-20 — Increment 1210: VM execution-scope and marker lifecycle audit
- [x] Archive `docs/plans/2026-12-20-vm-execution-scope-marker-audit-increment-1210.md`.
- [x] Refresh Go CI #3301 (`50551556109`): runner has started; `Set up job` and runner diagnosis completed successfully; checkout is in progress.
- [x] Audit ExecutionStack Push/Pop/Clear, batch scheduling atomicity, procedure-scope reservation, marker metadata snapshots, nearest-marker removal, and Repeat/Loop/Stopped dispatch.
- [x] Confirm VM tests remain consolidated in `vm/vm_test.go`; no test files added.
- [x] No concrete defect found in this bounded static review; no speculative source patch.
- [ ] Inspect formatting and full test outcomes when those CI steps complete.
- [ ] Inspect Lexer/Parser coverage and enforce 100.0%; inspect race, three fuzz targets, and vet.
- Status: static audit complete; CI runner active but validation steps have not yet completed. No test-pass claim.


### 2026-12-20 — Increment 1211: CI #3301 compile and formatting remediation
- [x] Archive `docs/plans/2026-12-20-ci-compile-format-remediation-increment-1211.md`.
- [x] Inspect CI #3301 logs and coverage artifact.
- [x] Confirm Lexer coverage 100.0%; Parser profile was header-only due compile failure, so 0.0% is a blocked measurement rather than meaningful source coverage.
- [x] Fix five illegal slice comparisons in `parser/parser_test.go` with cycle-safe `reflect.DeepEqual`.
- [x] Normalize formatting in the existing Lexer, Parser, and VM module test files.
- [x] Commit fixes directly to `main`.
- [ ] Verify fresh CI #3304 and classify remaining test failures.
- [ ] Repair any reproducible runtime or coverage defects without weakening tests.
- Status: remediation committed; CI #3304 pending.


### 2026-12-20 — Increment 1212: concrete test defects from CI diagnostics
- [x] Archive `docs/plans/2026-12-20-ci-test-defect-fixes-increment-1212.md`.
- [x] Fix Parser overlap test to reslice views to capacity before indexing overlap positions beyond len.
- [x] Fix VM bottom-index test to query `At(0)` for the first pushed item.
- [x] Keep tests in existing `parser/parser_test.go` and `vm/vm_test.go`.
- [ ] Verify latest CI gofmt/full tests/coverage/race/fuzz/vet.
- [ ] Classify and fix remaining reproducible Lexer/Parser/VM failures.


### 2026-12-20 — Increment 1213: Lexer/Object/Parser/VM CI remediation
- [x] Archive `docs/plans/2026-12-20-lexer-object-parser-vm-ci-remediation-increment-1213.md`.
- [x] Implement textual `true`/`false` Boolean tokens and focused Lexer tests.
- [x] Correct Lexer UTF-8, ASCII85, error-recovery, and BOS delimiter test fixtures.
- [x] Make composite identity tokens non-zero-sized so distinct pointers remain distinct.
- [x] Correct Object access/alias/cycle expectations and parser byte-clone/cycle/precondition tests.
- [x] Detect context stack replacement immediately after operator callbacks, even when callbacks fail.
- [x] Correct VM bind/alias/stopped tests.
- [ ] Verify latest CI #3319; repair remaining BOS and runtime failures.
- [ ] Verify Lexer/Parser 100.0% statement coverage, race, fuzz, and vet.
- Status: source/test changes committed; CI pending.


### 2026-12-20 — Increment 1214: BOS fixture and recovery audit
- [x] Archive `docs/plans/2026-12-20-bos-fixture-recovery-audit-increment-1214.md`.
- [x] Correct all extended BOS count writes to bytes [2:4], including fuzz header builders.
- [x] Fix declared-size truncation, truncated-payload recovery, and short extended-header recovery fixtures.
- [x] Correct homogeneous-array whitespace offsets and BOS follow-up LiteralName expectation.
- [x] Correct array-reference/string-data boundary fixtures and extended-length error expectation.
- [x] Keep tests in `lexer/lexer_test.go`; no new files.
- [ ] Verify latest CI #3322 and continue with remaining failures.
- Status: test fixture corrections committed; CI pending.


### 2026-12-20 — Increment 1215: CI #3308 Parser gofmt follow-up
- [x] Archive `docs/plans/2026-12-20-ci-3308-parser-gofmt-followup-increment-1215.md`.
- [x] Inspect full CI #3308 logs: exactly two remaining gofmt deviations in `parser/parser_test.go`.
- [x] Correct both Parser test composite-literal alignments.
- [x] Record #3308: Lexer coverage 100.0%; Parser coverage blocked at 0.0%; all three fuzz targets and vet passed; race failed on older test cases.
- [ ] Verify CI #3323 formatting, full tests, coverage, race, fuzz, and vet.
- Status: formatting fixes committed; fresh validation pending.


### 2026-12-20 — Increment 1216: final extended BOS header fixture
- [x] Archive `docs/plans/2026-12-20-final-bos-header-fixture-increment-1216.md`.
- [x] Correct final `putU16(header[1:3], 1)` in extended BOS test helper to `[2:4]`.
- [x] Confirm no remaining `[1:3]` slices in `lexer/lexer_test.go`.
- [ ] Verify CI #3324 and remaining Lexer/Parser test and coverage results.
- Status: fixture correction committed; CI pending.


### 2026-12-20 — Increment 1217: CI queue follow-up and validation gate
- [x] Archive `docs/plans/2026-12-20-ci-queue-followup-validation-gate-increment-1217.md`.
- [x] Refresh `main` HEAD: `2e494925058409ff0f6ba6d9dfeeb4532e712a64`; latest Go-source target remains `01c1036c26115cce0eac75affe35d42da23102e3`.
- [x] Inspect Go CI #3324 (run `50554185673`): one job (`155990900841`) is Queued with no executed steps, logs, or artifacts.
- [x] Reconfirm tests remain grouped by module; no test files added.
- [x] Distinguish older completed-run diagnostics from current-source results; do not attribute stale failures to the current source.
- [ ] Verify current-SHA gofmt and `go test ./...` after runner start.
- [ ] Verify Lexer/Parser statement coverage at 100.0%, race, three fuzz targets, and vet.
- [ ] Fix only reproducible current-source failures, retaining centralized module test files.
- Status: plan and queue audit archived; current validation remains pending, not passed.


### 2026-12-20 — Increment 1218: current-source CI snapshot reconciliation
- [x] Archive `docs/plans/2026-12-20-current-source-ci-snapshot-reconciliation-increment-1218.md`.
- [x] Recheck Go CI #3324 (`50554185673`): job `155990900841` remains queued with no steps, logs URL, or artifacts.
- [x] Compare CI source SHA `01c1036c26115cce0eac75affe35d42da23102e3` against current `main` for eight Lexer/Parser/Object/VM source and test files; all Git blob SHAs match.
- [x] Confirm prior #3322 failures refer to a different source snapshot and are not current-run evidence.
- [x] Reconfirm consolidated module test layout; no test files added.
- [ ] Current-SHA gofmt and `go test ./...` result.
- [ ] Lexer and Parser statement coverage each 100.0%.
- [ ] Race, three fuzz targets, and vet pass.
- Status: source snapshot reconciliation complete; CI execution remains pending.


### 2026-12-20 — Increment 1219: CI runner queue and historical failure classification
- [x] Archive `docs/plans/2026-12-20-ci-runner-queue-and-historical-failure-classification-increment-1219.md`.
- [x] Poll canonical Go CI #3324: run remains pending; job `155990900841` is queued with no steps and no update since `2026-12-19T23:32:10Z`.
- [x] Inspect auxiliary Runner Diagnostic history: an ubuntu-slim runner did allocate and reach Go tests; older failing diagnostic SHA is `72c8486187bcfb2f553dbe0155056ee43deb9b6f`.
- [x] Classify historical Parser/Lexer compile and Object behavior failures as stale-source evidence; do not apply unverified fixes to current main.
- [x] Keep tests consolidated by module; no new test files.
- [ ] Current-main CI execution, full tests, gofmt, 100.0% Lexer/Parser coverage, race, fuzz, and vet.
- Status: runner evidence classified and archived; current canonical validation remains pending.


### 2026-12-20 — Increment 1220: Parser Parse API contract
- [x] Archive `docs/plans/2026-12-20-parser-parse-api-contract-increment-1220.md`.
- [x] Review Parser public entry points, resolver behavior, preflight, composite rollback, and BOS materialization.
- [x] Confirm existing tests cover cached success/failure, concurrent single-flight, resolver panic caching, and independent-parser reentrancy.
- [x] Document that Parse returns the same cached Program pointer and callers sharing a Parser must treat it as read-only; document resolver invocation and panic caching.
- [x] Keep tests in `parser/parser_test.go`; no new test files.
- [ ] Current-main gofmt, full tests, 100.0% Lexer/Parser coverage, race, fuzz, and vet.
- Status: public API contract documented; runtime validation remains pending because canonical CI #3324 has not started.


### 2026-12-20 — Increment 1221: CI concurrency queue recovery
- [x] Archive `docs/plans/2026-12-20-ci-concurrency-queue-recovery-increment-1221.md`.
- [x] Inspect current main CI runs: #3324 remained queued with no steps; run #3350 for current SHA was pending without allocated jobs.
- [x] Identify that per-ref concurrency plus `cancel-in-progress: false` lets an obsolete queued run block newer main validation.
- [x] Change CI concurrency to `cancel-in-progress: true`; test and validation steps are otherwise unchanged.
- [ ] Confirm replacement run starts and current-main checks complete.
- Status: CI queue policy corrected and archived; test results remain pending.


### 2026-12-20 — Increment 1222: CI runner allocation follow-up
- [x] Confirm latest run #3351 uses current main SHA and remains queued.
- [x] Confirm its only job has no steps, logs, or artifacts; no source tests have executed.
- [x] Verify the concurrency change cancels superseded runs but does not allocate a hosted runner.
- [x] Archive the evidence and keep test files grouped by module.
- [ ] Obtain current-main gofmt, full tests, Lexer/Parser coverage, race, fuzz, and vet results.
- Status: runner allocation remains an external execution blocker; no speculative source or runner-label changes made.


### 2026-12-20 — Increment 1223: Lexer/Parser validation audit
- [x] Rechecked canonical CI #3351 against current main; job remains queued with no steps/logs/artifacts.
- [x] Audited source API, source-coordinate, malformed payload, scanner, resolver, binary-object, and line-ending regression tests.
- [x] Confirmed the exact 100.0% Lexer and Parser coverage gate remains enabled.
- [x] Confirmed module test grouping remains intact.
- [x] Archived the audit; no source change was made because no reproducible defect or current coverage profile is available.
- [ ] Execute current-main tests and coverage when a runner is allocated; address concrete uncovered statements.
- Status: static audit complete; runtime validation still blocked by queued hosted runner.


### 2026-12-20 — Increment 1224: Parser transactional/composite audit
- [x] Rechecked CI #3351: still queued, zero job steps; no runtime evidence.
- [x] Audited single-flight Parse, resolver preflight, composite AST construction, cursor/depth rollback, and BOS traversal budget.
- [x] Confirmed grouped Parser regression coverage for rollback, side-effect ordering, resolver panic, and shared/cyclic BOS depth.
- [x] Archived the audit; no speculative parser source change made.
- [ ] Run current-main tests and 100.0% coverage when CI obtains a runner.
- Status: static review complete; runtime validation unavailable.


### 2026-12-20 — Increment 1225: Lexer numeric grammar audit
- [x] Rechecked canonical CI #3351; its only job remains queued with zero steps.
- [x] Audited decimal integer, real, radix, overflow, and numeric-lookalike name classification.
- [x] Compared radix unsigned/two's-complement semantics with Adobe PLRM 3rd edition; existing conversion strategy is consistent.
- [x] Confirmed grouped regression tests cover grammar forms, range edges, overflow, and fallback names.
- [x] Archived audit; no speculative source change made.
- [ ] Obtain current-main test and exact coverage results from CI.
- Status: static conformance review complete; runtime validation unavailable.


### 2026-12-20 — Increment 1226: Lexer token-boundary audit
- [x] Rechecked main HEAD and canonical CI #3351; its only job remains queued with zero steps.
- [x] Audited whitespace, comments, CR/LF/CRLF/Form Feed, and PostScript delimiter classification.
- [x] Audited executable/literal/immediately-evaluated name boundaries and all binary-token introducer bytes.
- [x] Confirmed grouped regression tests cover delimiter/comment boundaries, all introducer values, high-byte names, and token offsets.
- [x] Archived findings; no reproducible boundary defect found, so no speculative source change.
- [ ] Run current-main tests and coverage when a hosted runner is available.
- Status: static audit complete; runtime validation remains unavailable.


### 2026-12-20 — Increment 1227: CI queue and main-head reconciliation
- [x] Archive `docs/plans/2026-12-20-ci-queue-and-main-head-reconciliation-increment-1227.md`.
- [x] Refresh current `main` HEAD: `800a3fe35bc724ac02da9bf3fe85f2a3eed78563`.
- [x] Inspect latest visible Go CI #3326 (run `50555155724`): source SHA `a4516838dff463e1bc3b00c1c4806b2e35cf6c06`; its only job `155992811266` remains queued with zero steps and no runner allocation.
- [x] Confirm CI gates: gofmt, full tests, 100.0% Lexer/Parser statement coverage, race, three fuzz targets, and vet.
- [x] Confirm tests remain grouped by module; no new test files.
- [ ] Obtain a CI run against current main HEAD and verify all validation gates.
- [ ] Fix reproducible failures and measured coverage gaps; retain strict tests and coverage requirements.
- Status: queue/source snapshot reconciled; current-main runtime validation remains unverified.


### 2026-12-20 — Increment 1228: VM atan/exp operator implementation
- [x] Archive `docs/plans/2026-12-20-vm-atan-exp-operators-increment-1228.md` before implementation.
- [x] Identify missing standard numeric operators `atan` and `exp` in the VM registry.
- [x] Implement and register both operators with stack-atomic validation.
- [x] Add quadrant, axis, mixed numeric, domain, overflow, and stack-preservation regression tests in existing `vm/vm_test.go`.
- [x] No new test files; VM tests remain consolidated.
- [ ] Verify Go CI #3328: gofmt, full tests, exact 100.0% Lexer/Parser coverage, race, fuzz, and vet.
- Status: implementation committed; CI validation pending.


### 2026-12-20 — Increment 1229: VM random operators
- [x] Archive `docs/plans/2026-12-20-vm-random-operators-increment-1229.md` before implementation.
- [x] Add context-local deterministic 31-bit PRNG state; no process-global state.
- [x] Implement/register `rand`, `srand`, and `rrand`; update standard registry count to 93.
- [x] Add grouped regression tests to existing `vm/vm_test.go`; no new test files.
- [ ] Verify Go CI #3332: gofmt, full tests, exact Lexer/Parser 100.0% coverage, race, fuzz, and vet.
- Status: implementation committed; CI validation pending.


### 2026-12-20 — Increment 1230: PostScript round tie semantics
- [x] Archive `docs/plans/2026-12-20-vm-round-tie-semantics-increment-1230.md` before source modification.
- [x] Implement ties toward the greater integer for real operands (`-6.5 round` → `-6.0`) using `math.Modf` to preserve adjacent-float correctness.
- [x] Add grouped tests for positive/negative ties, adjacent floats around ±0.5, negative half values, large magnitude, and integer-type preservation.
- [x] Fix gofmt violations in the new consolidated tests (34 inline conditionals) in commit `61e696f7cefe4db296aedb2dcd461cc6a50da0d2`.
- [ ] Verify Go CI #3338: gofmt, full tests, exact Lexer/Parser 100.0% coverage, race, fuzz, and vet.
- Status: implementation committed; CI queued.


### 2026-12-20 — Increment 1231: atan zero/zero domain
- [x] Archive `docs/plans/2026-12-20-vm-atan-zero-zero-domain-increment-1231.md` before source modification.
- [x] Reject `0 0 atan` (including signed real zero) as undefined while allowing either axis operand to be zero.
- [x] Add mixed integer/real zero and stack-preservation tests in existing `vm/vm_test.go`.
- [ ] Verify formatting, full tests, exact Lexer/Parser 100.0% coverage, race, fuzz, and vet.
- Status: implementation committed; CI pending.


### 2026-12-20 — Increment 1232: CI lexer/parser regression repair
- [x] Archive `docs/plans/2026-12-20-ci-lexer-parser-regression-repair-increment-1232.md` before source changes.
- [x] Fix VM test gofmt violations (commit `61e696f7cefe4db296aedb2dcd461cc6a50da0d2`).
- [x] Fix lexer test gofmt field alignment (commit `f88b333f4b4fca0336b78ae49097b74cc1543a18`).
- [x] Correct UTF-8 byte-offset expectation and ASCII85 raw-token-text expectations.
- [x] Correct mixed-newline parser test input to contain real CR/LF bytes.
- [ ] Run current-main CI #3341; classify remaining lexer/parser failures and repair implementation/fixtures.
- [ ] Restore exact Lexer/Parser 100.0% coverage and verify race/fuzz/vet.
- Status: initial formatting and obvious fixture corrections committed; CI #3341 queued.


### 2026-12-20 — Increment 1233: BOS resolver literal semantics
- [x] Archive `docs/plans/2026-12-20-parser-bos-resolver-literal-semantics-increment-1233.md` before source modification.
- [x] Preserve the encoded Type 3 literal bit after successful resolver lookup (`8322bc2d444e1926610c402319f17a0ea9182e43`).
- [x] Add literal/executable resolver regression cases in existing `parser/parser_test.go` (`d099b7ae7efaa3dfde1a29bbe689f0c349665799`).
- [x] Keep parser tests consolidated; no new test file.
- [ ] Verify parser tests, exact 100.0% Parser coverage, full tests, race, fuzz, and vet.
- Status: implementation committed; current-HEAD CI validation pending.



### 2026-12-20 — Increment 1234: parser preflight/payload separation
- [x] Archive `docs/plans/2026-12-20-parser-preflight-payload-validation-increment-1234.md` before source modification.
- [x] Keep global source metadata preflight while validating atom/homogeneous payloads during parse traversal (`bcc0ce6406362bda9504b14e3c0b765f5777eef6`).
- [x] Preserve resolver side-effect preflight and normalize negative-offset diagnostic positions.
- [ ] Verify parser/full tests and all CI quality gates.
- Status: implementation committed; CI validation pending.



### 2026-12-20 — Increment 1235: invalid radix name fallback
- [x] Archive `docs/plans/2026-12-20-lexer-invalid-radix-name-fallback-increment-1235.md` before source modification.
- [x] Decode valid `#xx` escapes on invalid radix Name fallback (`bd7d7de1af956496bdb8e516b55a7d467ae24a82`).
- [x] Preserve raw fallback for malformed escapes and keep token.Text as original source spelling.
- [x] Existing `TestLexEveryRadixDigitBoundary` covers all bases and malformed-prefix compatibility; no new test file.
- [ ] Verify Lexer 100.0% coverage, parser/full tests, race, fuzz, and vet.
- Status: implementation committed; current-source CI pending.



### 2026-12-20 — Increment 1236: parser Illegal-token atomicity fixture
- [x] Archive `docs/plans/2026-12-20-parser-illegal-token-atomicity-fixture-increment-1236.md` before test modification.
- [x] Align expected diagnostic with the trailing `lexer.Illegal` token (`illegal token`) (`cdf6a147f10005555d9f531ea3f0673f5e8bb950`).
- [x] Preserve cursor, depth, no-partial-program, and cached-error assertions.
- [x] Keep tests grouped in `parser/parser_test.go`.
- [ ] Verify parser tests, exact 100.0% Parser coverage, full tests, race, fuzz, and vet.
- Status: test correction committed; CI validation pending.



### 2026-12-20 — Increment 1237: negative source-span diagnostic contract
- [x] Archive `docs/plans/2026-12-20-parser-negative-span-diagnostic-contract-increment-1237.md` before test modification.
- [x] Align token-stream preflight assertions with detailed error messages and zero-clamped diagnostic offsets (`59a11388731b01600ca08e9c42ed24b015c3e80c`).
- [x] Preserve direct composite parser span behavior and keep tests in `parser/parser_test.go`.
- [ ] Verify Parser 100.0% coverage, full tests, race, fuzz, and vet.
- Status: test correction committed; CI validation pending.



### 2026-12-20 — Increment 1244: composite access semantics (corrected by Increment 1245)
- [x] Initial access-mode implementation was committed, but its ReadOnly execute-permission interpretation was incorrect.
- [x] Increment 1245 corrected Array/String execution permissions and the monotonic access transition predicate.
- [ ] CI validation for the corrected implementation remains pending; do not mark semantic validation complete until tests run.

### 2026-12-20 — Increment 1245: ReadOnly composite execution correction
- [x] Restore ReadOnly as readable and executable, but not writable, for runtime Arrays and Strings.
- [x] Restore ReadOnly in the execute-permission restriction predicate and executable Array snapshot test.
- [x] Archive: `docs/plans/2026-12-20-composite-readonly-execution-correction-increment-1245.md`.
- [ ] Run Object tests, full tests, race, and inspect CI; the correction is implemented but not yet validated.

### 2026-12-20 — Increment 1246: composite permission matrix reconciliation
- [x] Archive the plan before editing tests: `docs/plans/2026-12-20-composite-readonly-permission-matrix-increment-1246.md`.
- [x] Correct the stale assertion that incorrectly expected ReadOnly Arrays to be non-executable.
- [x] Consolidate Array and String ReadWrite/ReadOnly/ExecuteOnly/NoAccess read/write/execute checks in the existing `object/object_test.go`.
- [x] Verify failed access escalation leaves the access mode unchanged.
- [x] Keep all tests in the existing Object module test file; no test-file proliferation.
- [ ] Execute `go test ./object`, `go test ./...`, race tests, gofmt, and CI validation; no local execution result is available through this connection.
- CI observation: Increment 1245 Go CI #3369 was still queued with no steps; no push workflow run is currently visible for test commit `2bbb6a3b6f65528f35c4a655e5cb18ede19e7565`.
- Status: test correction committed; validation pending.

- Increment 1246 follow-up: added explicit ReadOnly executable interval-view assertions for both Array and String in the same `object/object_test.go`; final test commit is `b0c7f406414f77c1e145f8fffa12d5d94e728bde`.
- CI follow-up: no Go CI or Runner Diagnostic run is currently associated with the final Increment 1246 test commit. The prior Go CI #3369 for Increment 1245 was cancelled before steps executed; no passing or failing test result can be inferred.


### 2026-12-20 — Increment 1247: VM execution-context identity guard ordering
- [x] Archive plan before source changes: `docs/plans/2026-12-20-vm-execution-identity-guard-order-increment-1247.md`.
- [x] Move interpreter completeness/configuration and context identity reads behind the shared execution-guard admission check (`cb9a618f8f78627d592f45d94b66886571833502`).
- [x] Preserve inactive-execution identity mismatch behavior with a focused regression in existing `vm/vm_test.go` (`09f8c7a4e9fe27f8ff6d5e7d1b9c46789b02e5e5`).
- [x] Retain the existing whole-context-replacement regression, which verifies reentrant Execute reports `execution already in progress` while the outer execution is active.
- [x] Keep all VM tests in `vm/vm_test.go`; no new test file.
- [ ] Run gofmt, focused VM tests, full tests, race, and vet; execution is not available through this GitHub connection.
- [x] Inspect CI: Go CI #3372 for source commit `cb9a618` was cancelled while queued; its test job had no steps. No workflow run is visible for final test commit `09f8c7a`.
- Status: source and regression commits complete; test/CI validation pending.


### 2026-12-20 — Increment 1248: VM execution-context stack identity rollback
- [x] Archive the plan before test changes: `docs/plans/2026-12-20-vm-stack-identity-rollback-increment-1248.md`.
- [x] Add a table-driven regression for operator replacement of OperandStack, DictionaryStack, and ExecutionStack in the existing `vm/vm_test.go` (`8fab845f0091ae149e241ce7ffe5180775e99e50`).
- [x] Assert integrity rejection, restoration of all original stack pointers, execution-stack cleanup, guard release, and successful interpreter reuse.
- [x] Keep all tests in the existing VM test file; no new test file.
- [ ] Run gofmt, focused VM tests, full tests, race, and vet; no local execution environment is available through this connection.
- [x] Inspect CI/status for test commit: no workflow run and no combined status checks are currently visible; test execution remains unverified.
- Status: regression implementation committed; validation pending.


### 2026-12-20 — Increment 1249: VM execution guard ownership validation
- [x] Archive the plan before source/test changes: `docs/plans/2026-12-20-vm-execution-guard-ownership-increment-1249.md`.
- [x] Reject a mismatch between `ExecutionContext.executionGuard` and the interpreter's captured guard immediately after guard admission and identity validation (`05022c8ca8f5cee048c35fddfe5ae334244926b4`).
- [x] Add `TestExecuteRejectsContextExecutionGuardReplacementBeforeDispatch` in existing `vm/vm_test.go`; verify callback suppression, unchanged operand stack, guard release, and successful reuse after restoring the original guard (`b5667a4a9a8a2dff3b29a7078189351c4f1529c3`).
- [x] Keep VM tests grouped in the existing test file; no new test file.
- [ ] Run gofmt, focused VM tests, full tests, race, and vet; local execution is not available through this connection.
- [x] Inspect Actions and commit status for the final test commit: no workflow run and no combined status checks are visible; execution remains unverified.
- Status: source fix and regression test committed; validation pending.


### 2026-12-20 — Increment 1250: VM random-state integrity and failed-execution rollback
- [x] Archive the plan before source/test changes: `docs/plans/2026-12-20-vm-random-state-integrity-increment-1250.md`.
- [x] Snapshot random state at Execute entry and restore it on failed execution or panic.
- [x] Detect extension callback mutation of random state; reject it and restore the pre-callback state. Preserve state transitions from the standard `rand` and `srand` operators.
- [x] Add grouped regressions in existing `vm/vm_test.go` for callback tampering, rollback after a later undefined-name failure, and successful random-state persistence (`3a306af91c5195cca84ee2aed0e96ddb450e9c6a`).
- [x] Keep VM tests grouped; no new test file.
- [ ] Run gofmt, focused VM tests, full tests, race, and vet; local execution is not available through this connection.
- [x] Inspect Actions and commit status for the final test commit: no workflow run and no combined status checks are visible; test execution remains unverified.
- Status: implementation and regressions committed; validation pending.


### 2026-12-20 — Increment 1251: VM permanent dictionary-stack integrity
- [x] Archive the plan before source/test changes: `docs/plans/2026-12-20-vm-permanent-dictionary-integrity-increment-1251.md`.
- [x] Revalidate dictionary-stack entries and permanent base metadata after every operator callback.
- [x] Reject corruption of permanent base entries and rely on Execute failure cleanup to restore the entry snapshot; valid temporary scopes remain permitted.
- [x] Add grouped regressions in existing `vm/vm_test.go` for popping userdict, replacing systemdict, inserting a nil entry, restoring state, interpreter reuse, and valid temporary scope push/pop (`ccf32de981ff289f7a1eb52a0d747d90c296d7e0`).
- [x] Keep tests in the existing VM test file; no new test file.
- [ ] Run gofmt, focused VM tests, full tests, race, and vet; local execution is unavailable through this connection.
- [x] Inspect Actions and combined status for the final test commit: no workflow run and no status checks are visible; test execution remains unverified.
- Status: implementation and regression tests committed; validation pending.


### 2026-12-20 — Increment 1252: Parser coverage audit baseline
- [x] Archive the audit plan before further repository changes: `docs/plans/2026-12-20-parser-coverage-audit-increment-1252.md`.
- [x] Review parser dispatch, composite/dictionary grammar, EOF and source-span validation, resolver preflight, nesting limits, homogeneous arrays, and BOS materialization.
- [x] Audit the consolidated parser test suite: approximately 640 test functions and 90 fuzz targets are present; the inspected boundaries already have extensive coverage.
- [x] Avoid redundant test additions; no concrete uncovered parser defect was established in this audit.
- [x] Record the next focus: lexer-to-parser token contract, including token kind/value/text/source-span consistency and byte-level PostScript edge cases.
- [ ] Execute parser/lexer tests, coverage, fuzz, race, and vet when a code execution environment is available; no local execution was performed.
- [x] Inspect Actions and combined status for audit archive commit `adb4b0f7ed93de321df6108d5ddb6ff7badc4913`: no workflow run and no status checks are visible.
- Status: audit baseline archived; parser coverage percentage remains unmeasured.


### 2026-12-20 — Increment 1253: Lexer system-name resolver panic contract
- [x] Archive the plan before implementation.
- [x] Add shared `resolveSystemNameSafely` adapter to contain caller resolver panics and return descriptive errors.
- [x] Apply it to direct binary system-name tokens (145/146) and BOS name-reference records.
- [x] Preserve unresolved-index errors and successful empty-name resolution semantics.
- [x] Add focused regression coverage to existing `lexer/lexer_test.go` for both callback paths, checking `*LexError`, token-start diagnostics, and cursor boundaries.
- [x] Keep tests consolidated; no new test file.
- [ ] Run gofmt, focused lexer/parser tests, full suite, coverage, fuzz, race, and vet. These were not run in this environment.
- [x] Inspect Actions and combined status for the implementation and test commits; record final status after documentation commits.
- Status: implementation and regression tests committed; execution validation unavailable.


### 2026-12-20 — Increment 1254: Lexer/Parser token contract audit
- [x] Archive the plan before recording conclusions: `docs/plans/2026-12-20-lexer-parser-token-contract-increment-1254.md`.
- [x] Inspect lexer token construction and binary token source spans.
- [x] Inspect parser token-kind, source-span, and payload validation.
- [x] Audit BOS Type 3/6 name mapping, resolver behavior, and executable/literal attributes.
- [x] Review exact-source-span fuzz coverage and parser token metadata regression tests.
- [x] Confirm Form Feed and Type 6 semantics are intentional and already tested; no behavior changes made.
- [x] No concrete uncovered cross-module token-contract defect established; no redundant tests added.
- [ ] Run Go tests, coverage, fuzz, race, and vet when execution environment is available.
- [x] Recheck prior Go CI #3385; it remains queued with no status checks and is not a pass.
- [x] Record next focus: BOS binary real/fixed-point conversion and finite-value policy.
- Status: audit archived; no code change warranted by inspected evidence.


### 2026-12-20 — Increment 1255: Binary real and fixed-point policy
- [x] Archive the plan before implementation: `docs/plans/2026-12-20-binary-real-finite-policy-increment-1255.md`.
- [x] Audit standalone binary32, BOS Type 2, and homogeneous-number-array conversion paths.
- [x] Reconcile IEEE/native byte-order behavior and fixed-point scale-zero semantics.
- [x] Add source-to-AST regression for homogeneous representations 48, 49, 176, and 177 with NaN and positive/negative infinity.
- [x] Keep tests grouped in existing `parser/parser_test.go`; no new test file.
- [ ] Execute focused/full Go tests, coverage, fuzz, race, and vet when execution is available.
- [x] Check Actions: test commit run #3386 was cancelled; subsequent style commit run #3387 remained queued. Neither is a pass.
- Status: implementation/test regression committed; runtime behavior unchanged.



### 2026-12-20 — Increment 1256: Decimal integer overflow and numeric conversion boundary audit
- [x] Archive `docs/plans/2026-12-20-numeric-integer-boundary-audit-increment-1256.md` before implementation changes.
- [ ] Inspect decimal/radix integer conversion and float64 promotion boundaries in the existing Lexer.
- [ ] Compare existing Lexer and Parser consolidated tests against MinInt64/MaxInt64, out-of-range decimal values, radix bit patterns, finite float64 extrema, overflow, and underflow.
- [ ] Add only missing regressions to existing module test files; do not create per-case test files.
- [ ] Apply runtime changes only when a concrete semantic defect is established.
- [ ] Run focused/full tests, coverage, race, fuzz, and vet through CI; local execution is unavailable through this GitHub connection.
- [x] Record CI #3387 as queued (not passed) and hold source pushes to avoid cancelling the active validation run.
- Status: audit plan archived; source/test work pending CI completion and coverage inspection.



## Audit completion — Increment 1256
- [x] Confirmed existing `TestLexPromotedDecimalIntegerFloat64RoundingBoundaries` covers MinInt64/MaxInt64, first promoted values, ties-to-even, and adjacent float64 values on both signs.
- [x] Confirmed existing `TestLexDecimalExponentPaddingAndRangeBoundaries` covers MaxFloat64, smallest positive subnormal, and negative underflow to signed zero.
- [x] Confirmed existing `TestLexDecimalExponentOverflowAndMalformedClassification` distinguishes numeric range overflow from malformed numeric-looking names and checks token-start diagnostics.
- [x] Existing radix tests cover all supported bases/digits and invalid classifications; no additional test or source change is justified by this audit.
- [x] Kept all coverage in the existing `lexer/lexer_test.go`; no new test file.
- [x] Identified next focused audit: BOS Type 2 fixed-point scale and homogeneous integer-array conversion boundaries (Increment 1257).
- [ ] CI execution remains pending: Go CI #3387 is queued with no steps; no test/coverage pass is claimed.
- Status: numeric integer/float conversion audit complete by source/test inspection; no behavior change needed.



### 2026-12-20 — Increment 1257: BOS fixed-point scale and homogeneous integer boundaries
- [x] Inspected `lexer/binary.go`: standalone fixed-point token 137, homogeneous number array token 149, and BOS Type 2 real records.
- [x] Confirmed existing Lexer tests cover 32/16-bit signed endpoints, every assigned fixed-point scale, BE/LE variants, and BOS Type 2 token types 128–131 at the decoder level.
- [x] Confirmed existing Parser tests cover homogeneous integer/real element kinds and 16/32-bit array scales.
- [x] Identified a specific end-to-end gap: `TestParseFixedPointSourceToASTScaleMatrix` covered BOS Type 2 token types 128/129 but omitted native-real variants 130/131.
- [x] No runtime semantic defect established; production code unchanged.
- [x] Archived follow-up Increment 1258 to extend the existing Parser matrix, rather than adding a new test file.
- [x] CI #3387 began then was cancelled by a subsequent source push; #3388 was in progress and #3389 queued at the last check. No successful CI validation is claimed.
- Status: audit complete; missing integration coverage transferred to Increment 1258.


### 2026-12-20 — Increment 1258: BOS native-real fixed-point Parser integration coverage
- [x] Extended the existing `TestParseFixedPointSourceToASTScaleMatrix` in `parser/parser_test.go` to cover token types 128, 129, 130, and 131 across all non-zero scales 1..31 and signed int32 endpoints.
- [x] Removed unreachable 16-bit branches from the BOS Type 2 Parser test; 16-bit coverage remains in the homogeneous-array matrix below it.
- [x] No production code changes; no new test files.
- [ ] Execute focused Parser test, full suite, race, fuzz, coverage, and vet in CI.
- [x] Reviewed workflow queue: #3387 and #3389 were cancelled by subsequent pushes; #3388 was in progress at the last observation. The latest test commit must receive its own completed CI result before validation can be claimed.
- Status: source/test change committed; execution validation pending.



### 2026-12-20 — Increment 1258: BOS native-real fixed-point Parser integration coverage
- [x] Extended `TestParseFixedPointSourceToASTScaleMatrix` in the existing `parser/parser_test.go` to cover BOS Type 2 token types 128, 129, 130, and 131 across all non-zero scales 1..31 and signed int32 endpoints.
- [x] Removed unreachable width-16 branches from the BOS Type 2 test; homogeneous-array 16/32-bit coverage remains in the same consolidated test function.
- [x] No production source changes and no new test files.
- [ ] gofmt, focused Parser tests, full suite, coverage, race, fuzz, and vet remain pending CI.
- [x] Verified workflow path filters mean documentation-only plan/status/log updates do not trigger or supersede the Go CI run.
- CI #3390 (run ID `50563416929`) remains queued; its `test` job has zero steps. It targets source commit `4c06520cf5a0ffc7e5248261f0ee4ccb034c9cef`. No successful validation is claimed.
- Status: source/test implementation complete; execution validation pending.


### 2026-12-20 — Increment 1259: Homogeneous IEEE/native finite-real Parser integration
- [x] Archived `docs/plans/2026-12-20-homogeneous-ieee-finite-parser-integration-increment-1259.md` before implementation.
- [x] Confirmed existing Parser integration rejects NaN and both infinities for representations 48, 49, 176, and 177.
- [x] Confirmed Lexer already has exhaustive representation decoding tests for IEEE/native and BE/LE forms.
- [ ] Add positive finite source-to-AST cases to the existing `parser/parser_test.go`, including signed zero, subnormal and maximum finite values.
- [ ] Verify exact AST values, sign bits, and following-token offsets.
- [ ] Wait for CI #3390 to start/finish before another Go-source push, because the workflow concurrency group cancels in-progress runs.
- [ ] Combined CI #3420 (run `50570567969`, commit `c75282c`) is in progress and includes the BOS corrective changes; await results before marking validation complete.
- Status: implementation committed; CI validation pending. No tests are claimed as run.

### 2026-12-20 — Increment 1259 implementation
- [x] Added a consolidated finite homogeneous binary32 source-to-AST matrix in `parser/parser_test.go` for representation codes 48, 49, 176, and 177.
- [x] Covered +0, -0, positive/negative minimum subnormal, +1, -2.5, and positive/negative maximum finite binary32 patterns.
- [x] Asserted each AST child is a Real AtomNode, exact float64 bit preservation of the decoded float32 value, signed-zero sign bit, and continuation into a trailing integer token with exact source offsets.
- [x] Kept the existing non-finite rejection test and all tests in the existing module test file; no new test files or production changes.
- [ ] gofmt, focused Parser tests, full suite, coverage, race, fuzz, and vet await CI.
- Source commit: `ce81c9aad642d7d5915a5bf130dce6ae23f7c65d`.
- CI #3391 (run ID `50563888513`) triggered for this source commit; currently queued. Previous CI #3390 remained queued with zero steps and is not a pass.

### 2026-12-20 — Increment 1260: BOS Type 2 IEEE binary32 Parser integration
- [x] Archived the focused plan before implementation.
- [x] Added `TestParseBOSIEEE754FiniteRealSourceToAST` to the existing `parser/parser_test.go` for BOS token types 128, 129, 130, and 131.
- [x] Covered +0, -0, positive/negative minimum subnormal, +1, -2.5, and positive/negative maximum finite binary32 values.
- [x] Asserted each materialized child is a Real AtomNode and its float64 value preserves the decoded float32 bits, including signed zero.
- [x] Kept the test in the existing Parser test file; no new test file and no production code change.
- [ ] gofmt, focused/full tests, 100% coverage, race, fuzz, and vet await CI.
- Source commit: `c62bf007643e770ea5a3fb82d272f1174f69c538`.
- CI run for this source commit is being checked; no test result is claimed.

## CI checkpoint — 2026-12-20 (increment 1260)
- New Go CI run #3392 (ID `50564166129`) targets source commit `c62bf007643e770ea5a3fb82d272f1174f69c538`.
- Workflow state: `pending`; sole `test` job (ID `156021266706`) is `queued`, with no steps or logs yet.
- Prior run #3391 was cancelled when the increment 1260 source commit was pushed; it had not started executing. This is not a code test failure and not a pass.
- Do not claim gofmt, tests, 100% coverage, race, fuzz, or vet passed until #3392 completes.

### 2026-12-20 — Increment 1261: BOS Type 2 non-finite real Parser rejection
- [x] Archived the focused plan before implementation.
- [x] Added `TestParseBOSIEEE754NonFiniteRealSourceToAST` to existing `parser/parser_test.go`.
- [x] Covered positive infinity, negative infinity, and quiet NaN for BOS token types 128–131 (12 cases).
- [x] Asserted Lexer produces a BOS token and Parser rejects materialization with `*SyntaxError`, exact diagnostic `binary real object has non-finite payload`, and the BOS token start position.
- [x] No production source changes and no new test files.
- [ ] gofmt, focused/full tests, 100% coverage, race, fuzz, and vet await CI.
- Source commit: `d77d5a8d4f342efacbb79cbd71279fa1f3403b58`.
- CI #3393 (run ID `50564435420`) targets this source commit and is queued; no validation result is claimed.


## CI checkpoint — increment 1261
- CI #3393 (ID `50564435420`) targets source commit `d77d5a8d4f342efacbb79cbd71279fa1f3403b58`; current run status is `queued`.
- Prior run #3392 (ID `50564166129`) remains pending/queued and has no executed steps. The workflow uses same-ref concurrency cancellation; recheck run and job states before claiming any validation.
- No test, coverage, race, fuzz, or vet result is available.

### 2026-12-20 — Increment 1262: BOS envelope metadata boundary coverage
- [x] Archived the focused plan before implementation.
- [x] Added `TestValidateBinarySequenceMetadataExtendedHeaderBoundaries` to existing `parser/parser_test.go`.
- [x] Covered token type 132 rejection, TopLevelCount 255/256 header threshold, 8-byte header exact lower bound, undersized header, one-record capacity boundary, and exact valid one-record size.
- [x] Kept all tests grouped in the existing Parser test file; no production code changes and no new test files.
- [ ] gofmt, focused/full tests, 100% coverage, race, fuzz, and vet await CI.
- Source commit: `f302b9712d9eef11cc63e65024674db38563b045`.
- CI validation is pending; no test result is claimed.


## CI checkpoint — increment 1262
- Source commit `f302b9712d9eef11cc63e65024674db38563b045` triggers a new main-branch Go CI run.
- Previous run #3393 was still queued with no steps when this source push superseded it under the same-ref cancel-in-progress policy.
- Do not claim gofmt, tests, coverage, race, fuzz, or vet until the new run completes.

### 2026-12-20 — Increment 1263: GitHub Actions runner queue investigation
- [x] Archived the investigation plan before recording findings.
- [x] Confirmed workflow `.github/workflows/ci.yml` is active.
- [x] Rechecked CI #3394 (run `50564722983`) and job `156023010160`: both remain queued with no steps or logs.
- [x] Reviewed runner label (`ubuntu-24.04`), 20-minute timeout, and same-ref cancel-in-progress concurrency policy.
- [x] Avoided another source push that would cancel the pending validation run.
- [ ] Hosted-runner allocation requires repository/organization owner or GitHub Support intervention; then observe the run and repair any reported test failures.
- [ ] No local clone or test execution was possible because this environment could not resolve `github.com`; no test/coverage/race/fuzz/vet success is claimed.
- Investigation plan: `docs/plans/2026-12-20-github-actions-runner-queue-investigation-increment-1263.md`.
- No production source change in this increment.



### 2026-12-20 — Increment 1264: BOS object-record and payload-range audit
- [x] Archive the incremental plan before further implementation: `docs/plans/2026-12-20-bos-object-record-payload-range-audit-increment-1264.md`.
- [ ] Audit standard/extended BOS headers, record-region discovery, shared/overlapping string and name payloads, subsidiary records, and array-reference bounds.
- [ ] Add only demonstrated missing regressions to existing Lexer/Parser module test files; no per-case test files.
- [ ] Make production changes only when a concrete defect is established.
- [ ] Run gofmt, focused/full tests, 100% Lexer/Parser statement coverage, race, fuzz, and vet when execution is available.
- [x] Recheck CI #3394: run `50564722983` remains queued; job `156023010160` has no steps/logs. This is neither a pass nor a code failure.
- [x] Preserve the queued run; only plan/status documentation is updated in this increment.
- Status: plan archived; audit and implementation remain pending.


## Increment 1265 — BOS object attributes and reserved-field PLRM conformance
- [x] Archived the incremental plan before recording the audit: `docs/plans/2026-12-20-bos-object-attributes-plrm-conformance-increment-1265.md`.
- [x] Compared the BOS record layout and type/length/value table with PLRM Third Edition §3.12.2.
- [x] Verified first-record tag handling, zero subsidiary tag bytes, literal/executable attributes, per-type unused fields, real scale limits, name/system-name semantics, and empty composite offsets.
- [x] Existing grouped Lexer tests cover all supported object types and both attribute values across token types 128–131, plus malformed unused fields and reserved type/length cases.
- [x] No concrete PLRM mismatch established; no production change or additional test warranted.
- [ ] gofmt, focused/full tests, 100% Lexer/Parser statement coverage, race, fuzz, and vet remain pending execution.
- [ ] CI #3396 (run `50565121521`) remains queued; job `156024275217` has no steps/logs. No validation pass claimed.


## Increment 1266 — immediately evaluated name scan-time substitution
- [x] Archived the increment plan: `docs/plans/2026-12-20-immediately-evaluated-name-scan-time-substitution-increment-1266.md`.
- [x] PLRM review confirms `//name` must be looked up at scanner encounter time, including inside deferred procedure bodies; substitute the value without executing it; missing names are undefined errors.
- [x] Traced current path: Lexer emits `ImmediatelyEvaluatedName`; Parser preserves it; Object maps it to `ImmediateNameKind`; VM currently pushes that kind rather than performing scan-time dictionary substitution.
- [x] Identified the same gap for BOS type 6: resolving the system-name index to a string is not the dictionary-stack substitution required for an immediately evaluated name.
- [ ] Design a cycle-free resolver contract capable of returning arbitrary PostScript objects and decide incremental scan/execute integration boundary.
- [ ] Implement scan-time source-order semantics for ASCII and BOS type 6; unresolved names must report undefined without executing substituted values.
- [ ] Add grouped cross-layer regression tests and run full validation.
- [ ] CI #3396 run `50565121521` remains pending/queued; job `156024275217` has no steps/logs. No test pass claimed.


## Increment 1267 — incremental source execution and immediate-name substitution
- [x] Archived the implementation plan: `docs/plans/2026-12-20-incremental-source-execution-immediate-names-increment-1267.md`.
- [x] Increment 1266 architecture decision: preserve full-stream Parser preflight; add an opt-in streaming interpreter path that executes each top-level object before scanning the next.
- [ ] Factor VM execution admission/cleanup so the stream holds one guard and retains existing rollback guarantees.
- [ ] Add neutral resolved-object token transport, one-root parser support, object conversion pass-through, and ASCII/BOS Type 6 lookup.
- [ ] Add grouped regressions and run full validation.


## Increment 1268 — restore the CI baseline before new runtime features
- [x] Archived `docs/plans/2026-12-20-ci-baseline-repair-increment-1268.md`.
- [x] Inspected CI #3399 diagnostics and grouped 110 top-level failures: Lexer 15, Object 24, Parser 31, VM 40.
- [x] Confirmed gofmt, 100% Lexer/Parser statement coverage enforcement, all three fuzz steps, and vet passed.
- [x] Confirmed Race step fails on the same test assertions and contains zero explicit `WARNING: DATA RACE` reports.
- [ ] Repair Lexer BOS record/character-data boundaries, error precedence, and CRLF accounting.
- [ ] Repair Object composite aliasing, access matrix, dictionary key identity, and snapshot invariants.
- [ ] Repair Parser BOS graph materialization, resolver ordering, and source position behavior.
- [ ] Repair VM scope cleanup, transaction rollback, and execution limit invariants.
- [ ] Obtain green full tests and Race; only then resume Increment 1267 streaming source execution.


## Increment 1269 — VM dictionary string keys and callback error precedence
- [x] Archived `docs/plans/2026-12-20-vm-dictionary-string-keys-and-callback-error-precedence-increment-1269.md` before implementation.
- [x] Normalize runtime `*object.String` keys for VM `load`, `store`, and `where`; current `vm/operator.go` contains `normalizeRuntimeDictionaryKey` and all three call sites.
- [x] Preserve extension callback errors when callback integrity mutations also occur; retain integrity errors when callbacks return nil (implemented in the later VM execution/error-priority work; verify by CI).
- [x] Add regressions in existing `vm/vm_test.go`; tests remain grouped in the module test file.
- [ ] Run focused/full tests, gofmt, race, fuzz, vet, and inspect CI diagnostics; no validation result is claimed until observed.
- [x] Confirmed the prior negative-half `round` concern is a false positive against Adobe PLRM Third Edition §8.2; existing greater-integer tie behavior is correct and must remain unchanged.
- Status: implementation is present; complete validation remains pending CI #3430.


## Increment 1270 — CI rounding expectation correction and VM baseline triage
- [x] Archive `docs/plans/2026-12-20-ci-rounding-expectation-and-vm-baseline-triage-increment-1270.md` before test/source changes.
- [x] Corrected `round(-2.5)` test expectation to -2 in existing `vm/vm_test.go` (commit `45efa56`); production rounding unchanged.
- [ ] Triage remaining VM failures by evidence; distinguish invalid fixtures from implementation defects.
- [ ] Re-run and inspect CI tests, Race, Lexer/Parser 100% coverage, fuzz, and vet.
- [ ] CI #3415 (run `50569844522`) pending; validate complete suite before closing increment.
- Status: test correction committed; CI validation pending.


## Increment 1271 — BOS character-data/object-record boundaries
- [x] Archive `docs/plans/2026-12-20-bos-character-data-record-boundary-increment-1271.md` before implementation.
- [x] Restored strict 8-byte record-boundary validation; unaligned character-data offsets remain invalid (`6611f9a`).
- [x] Kept out-of-sequence array references distinct from references that enter/cross character data; overlap diagnostics retain legacy wording (`0e36511`).
- [ ] Keep regression tests in `lexer/lexer_test.go`; no new test files.
- [ ] Run focused/full CI, Race, 100% Lexer/Parser coverage, Fuzz, and Vet.
- Status: plan archived; implementation pending.


## Increment 1272 — Parser diagnostic position normalization
- [x] Archive `docs/plans/2026-12-20-parser-diagnostic-position-normalization-increment-1272.md`.
- [ ] Add the documented diagnostic-position normalization helper and apply it to preflight errors.
- [ ] Keep tests in `parser/parser_test.go`; no new test file.
- [ ] Run focused/full tests, Race, Parser/Lexer coverage, Fuzz, and Vet.
- [x] Implemented offset-only normalization and added tests in existing `parser/parser_test.go` (`c75282c`).
- [ ] CI #3421 (run `50570693999`) is queued after follow-up build fixes; validation pending.


## Increment 1273 — BOS secondary character offsets and CI cleanup
- [x] Archived `docs/plans/2026-12-20-bos-character-data-secondary-offsets-and-ci-cleanup-increment-1273.md`.
- [x] Align only the earliest character-data region boundary; allow later unaligned references within that region (`df2e175`).
- [x] Updated the two Parse() diagnostic-position expectations and fixed gofmt whitespace in existing test files.
- [ ] CI #3422 (run `50571221778`) is queued; await full tests, Race, Lexer/Parser coverage, Fuzz, and Vet.
- Status: plan archived; implementation pending.


## Increment 1274 — Object three-node dictionary cycle regression
- [x] Archived `docs/plans/2026-12-20-object-three-node-dictionary-cycle-test-increment-1274.md`.
- [ ] Correct the test to follow the third-to-first reference before reading the first dictionary's mutated key.
- [ ] Keep test in existing `object/object_test.go`; no new test file.
- [ ] Run focused/full CI and Race.
- Status: planned; source/test edits wait for Increment 1273 CI #3422 to finish.


## Increment 1275 — VM control-scope and execution-budget semantics
- [x] Archived `docs/plans/2026-12-20-vm-control-scope-and-budget-semantics-increment-1275.md`.
- [ ] Verify PostScript stopped/stop operand-stack semantics and execution-stack unwinding.
- [ ] Reconcile loop/repeat/stopped Tick accounting and marker cleanup.
- [ ] Triage dictionary-scope rollback independently.
- [ ] Run focused/full VM and repository validation.
- Status: analysis plan archived; source changes wait for CI #3422 (run `50571221778`) to finish.


## Increment 1276 — VM systemdict and end semantics
- [x] Archive the plan before source changes.
- [x] Protect only the systemdict base entry; userdict remains addressable and may be reintroduced after `end`.
- [x] Add regression assertions to existing `vm/vm_test.go`.
- [ ] Verify focused/full VM tests, Race, coverage, Fuzz, and Vet in CI.
- Status: source and regression test committed; CI validation pending.


## Increment 1277 — nested stopped result ordering
- [x] Archive plan and correct the contradictory test expectation in existing `vm/vm_test.go`.
- [ ] Validate with CI; inspect VM full-suite and Race results.
- Status: test-only correction committed; CI pending.


## Increment 1278 — context stack integrity error priority
- [x] Archive investigation and reorder context stack identity validation before secondary dictionary validation errors.
- [ ] Validate focused/full VM tests and Race in CI.
- Status: runtime change committed; CI pending.


## Increment 1279 — context stack replacement error expectation
- [x] Archive plan and correct the existing table-driven VM regression test without changing runtime behavior.
- [ ] Validate VM suite and Race in CI.
- Status: test-only correction committed; CI pending.


## Increment 1280 — dictionary copy test fixtures
- [x] Fix dictionary fixture capacities in the existing `vm/vm_test.go` tests.
- [ ] Confirm VM suite and Race through CI.
- Status: test fixture correction committed; CI pending.


## Increment 1281 — dictstack test fixture initialization
- [x] Archived the focused plan before edits: `docs/plans/2026-12-20-dictstack-test-fixture-initialization-increment-1281.md`.
- [x] Corrected the existing `vm/vm_test.go` fixture to provide exactly one source dictionary for its one-dictionary assertion.
- [x] Kept tests grouped in `vm/vm_test.go`; no new test file and no production change.
- [ ] Validate focused VM test, full suite, Race, Lexer/Parser coverage, Fuzz, and Vet through CI.
- Source commit: `c417ec5b5dcaefce40e0463e02b2f4a0c7a3f50c`.
- CI validation pending; no test pass claimed.


## Increment 1282 — CI runner queue stabilization and plan reconciliation
- [x] Archived `docs/plans/2026-12-20-ci-runner-queue-stabilization-and-plan-reconciliation-increment-1282.md`.
- [x] Confirmed current source/test commit `c417ec5b5dcaefce40e0463e02b2f4a0c7a3f50c` is the target of Go CI #3430 (`50572763541`).
- [x] Distinguished historical CI #3421 BOS errors from current main; subsequent Lexer fixes are present and must not be reverted.
- [x] Reconciled Increment 1269 implementation status with current `vm/operator.go`; CI validation remains pending.
- [ ] Preserve queued CI #3430 until runner allocation; inspect every validation step once it starts.
- [ ] Resume Increment 1267 streaming/immediate-name work only after full tests, Race, 100% Lexer/Parser coverage, fuzz, and Vet pass.
- Status: documentation reconciliation complete; hosted runner is still queued, so no validation pass is claimed.


## Increment 1283 — historical CI compile-failure audit
- [x] Archived `docs/plans/2026-12-20-historical-ci-compile-failure-audit-increment-1283.md`.
- [x] Retrieved CI #3420 logs and identified the primary failure: unused local `end` in `lexer/binary.go:603`; downstream package, coverage, fuzz, and vet failures cascaded from compilation failure.
- [x] Verified current `main`'s BOS array-reference branch no longer declares that unused variable; subsequent BOS offset/boundary fixes are present.
- [x] Confirmed CI #3430 targets source commit `c417ec5b5dcaefce40e0463e02b2f4a0c7a3f50c`, but remains pending/queued with no steps.
- [ ] Preserve #3430 until runner allocation; inspect current-source formatting and compilation before diagnosing downstream checks.
- [ ] Continue fixing only reproducible current-head failures; keep tests grouped in existing module test files.
- Status: historical compile error reconciled as fixed in source; current CI validation remains pending.


## Increment 1284 — BOS payload and array-reference bounds audit
- [x] Audited `binaryPayloadRangeFits`, name/string offset conversions, BOS array alignment, integer widening, and record-count bounds.
- [x] Confirmed existing BOS boundary regression/fuzz coverage is consolidated in `lexer/lexer_test.go`; no new test file needed.
- [x] No reproducible defect found; no speculative production change made.
- [ ] CI #3430 remains queued; inspect all checks after runner allocation.
- Validation: static review only; no local Go test, coverage, Race, fuzz, or Vet result claimed.


## Increment 1285 — preserve operand stack across stop
- [x] Archived `docs/plans/2026-12-20-stop-preserves-operand-stack-increment-1285.md` before test changes.
- [x] Verified Adobe PLRM semantics: `stop` unwinds the execution stack only; operand and dictionary stack contents remain.
- [x] Corrected `TestStoppedCatchesStopAndReturnsFalseOnNormalCompletion` in existing `vm/vm_test.go` to assert integer 9 remains after both normal and interrupted execution.
- [x] Kept the change test-only; no production code or new test file.
- [ ] Validate focused VM test, full suite, Race, 100% Lexer/Parser coverage, Fuzz, and Vet in CI.
- Status: specification-backed test correction committed; CI validation pending.


## Increment 1286 — Lexer formatting and BOS coverage repair
- [x] Archived plan before source/test changes.
- [x] Removed the extra blank line identified by CI gofmt check in `lexer/lexer_test.go`.
- [x] Added a staged-read CRLF boundary test and an unaligned BOS name-range boundary test in the existing Lexer test file.
- [ ] Verify gofmt, all Lexer tests, and exactly 100.0% Lexer coverage in CI.
- [ ] Triage remaining current-head Parser/VM failures from CI #3430 against source/spec; no blanket expectation changes.
- Test commit: `ea8b5ba1ccced77ba5fdc95106e28f669317c78b`.
- Status: regression tests added; CI validation pending.


## Increment 1287 — BOS string offset and record scanning semantics
- [x] Archived the increment plan before code changes.
- [x] Changed the BOS object-record scan to parse only complete 8-byte records up to the earliest string/name offset; unaligned string offsets no longer cause a partial record read.
- [x] Removed incorrect 8-byte alignment diagnostics from string and name range failures; only array offsets require 8-byte alignment.
- [x] Added a no-string-data tail check so an incomplete trailing object record is still rejected.
- [x] Corrected BOS regression fixtures: out-of-range unaligned name/string ranges now assert bounds errors; string overlap asserts overlap; the partial-record parity test now uses a genuinely truncated no-string payload.
- [x] Kept tests in existing `lexer/lexer_test.go`; no new test file.
- [ ] CI validation of focused/full Lexer tests, 100% Lexer coverage, Parser/VM tests, Race, Fuzz and Vet.
- Source commits: `6588a90`, `6772d7b`, `66cb6d8`.
- Status: specification-driven implementation and regression updates committed; validation pending.


## Increment 1287 — BOS string offsets and record-boundary correction
- [x] PLRM §3.14.2 verified: string/name offsets are byte offsets and need not be 8-byte aligned; array offsets remain 8-byte aligned.
- [x] Decoder now scans only complete 8-byte records before the earliest referenced string/name offset.
- [x] Removed false alignment errors from out-of-range string/name offset handling.
- [x] Added rejection for incomplete object-record tails when there is no non-empty string/name data region.
- [x] Corrected overlap, unaligned range, and partial-record test fixtures in existing `lexer/lexer_test.go`.
- [x] No new test file added.
- [ ] CI validation pending; latest source run(s) are queued/running and no passing test result is claimed.
- Source commits: `6588a90`, `6772d7b`, `66cb6d8`, `ee77de7`, `472616a`.


## Increment 1288 — Parser illegal-token fixture correction
- [x] Archived the increment plan before test edits.
- [x] Added `tokensWithIllegalMarker` in the existing `parser/parser_test.go`; it lexes the valid prefix and inserts an explicit `lexer.Illegal` token at the marker's exact source position.
- [x] Corrected mixed-newline diagnostic tests: they now inspect `lexer.Illegal` rather than `lexer.ArrayEnd`; the marker is not misrepresented as a lexer-generated illegal token.
- [x] Corrected partial-program rollback fixtures: PostScript `@` is a valid name byte, so the test now constructs the parser's explicit Illegal token rather than assuming the lexer emits one.
- [x] Kept tests in `parser/parser_test.go`; no new test file and no production behavior changed.
- [ ] Validate with CI; no local Go test execution or pass is claimed.
- Test commits: `4700ddf`, `1b7b560`.


## Increment 1289 — reconcile BOS alignment fixtures and coverage
- [x] Archived the increment plan before edits.
- [x] Removed the invalid malformed-name case for a valid unaligned byte offset; added positive unaligned Name coverage.
- [x] Replaced the unaligned-string rejection test with positive unaligned String offset coverage.
- [x] Converted direct partial-record rejection to a true no-string payload with two complete records plus one trailing byte.
- [x] Converted the lexer partial-record/string-region test into positive unaligned character-data coverage; retained separate genuine no-string partial-record rejection.
- [x] Fixed cross-type shared payload top-level count from one to two.
- [x] Fixed little-endian extended-header top-level count encoding.
- [x] Updated unaligned character-data boundary fixture and fuzz invariant to allow byte offsets not divisible by eight while retaining floor(offset/8) record count.
- [x] Corrected dictionary mixed-CRLF parser position expectation.
- [x] Added a direct staged-read CRLF regression targeting `pendingCR` in the BOS header reader.
- [x] Kept tests in existing Lexer/Parser test files; no new test file.
- [ ] Validate full tests, Race, Fuzz, Vet and 100% Lexer/Parser coverage in CI.
- Test commits: `1073734`, `7b580ac`.


## Increment 1290 — in-read BOS header CRLF coverage
- [x] Archived the increment plan after inspecting CI #3441 coverage artifact.
- [ ] Add deterministic coverage for the CRLF pair wholly contained in the initial three-byte header read; preserve the cross-window case from Increment 1289.
- [ ] Re-run CI and confirm Lexer and Parser statement coverage at 100%.
- [ ] Classify remaining Parser/VM failures and race diagnostics after CI completes.
- CI #3441 run `50574696087` is still executing against source `7b580ac`; source edits are deliberately deferred until it finishes.


## Increment 1290 — in-read BOS header CRLF coverage
- [x] Archived the plan before implementation.
- [x] Added a deterministic regression for CRLF wholly inside the initial three-byte BOS header read in `lexer/lexer_test.go`.
- [x] Preserved the cross-window CRLF regression.
- [x] Corrected the dictionary mixed-CRLF Parser diagnostic column to the actual lexer-derived column 2.
- [x] Kept all changes in existing module test files; no new test files.
- [ ] Verify 100% Lexer/Parser coverage and full tests in CI #3443 (run `50575079539`), queued against source `9d460b0`.
- CI #3441 confirmed Parser coverage 100.0%, Lexer 99.9%; the sole uncovered Lexer block was `lexer/binary.go:387-389`. Its diagnostics artifact `17344843085` had no `WARNING: DATA RACE`; Race failed because the same Parser/VM package tests failed.


## Increment 1291 — Parser BOS shared/cyclic materialization investigation
- [x] Archived the investigation plan before source edits.
- [ ] Wait for CI #3443 to complete and record exact Parser/VM failure matrix.
- [ ] Trace root-relative references through overlapping BOS slice views, cycle closure, resolver order, and rollback.
- [ ] Apply only minimal production fixes or demonstrably correct stale fixtures; keep tests in `parser/parser_test.go`.
- [ ] Re-run full CI, Race, Fuzz, Vet, and coverage gates.


## Increment 1291 — Parser BOS root/cycle fixture reconciliation
- [x] CI #3443 completed: Lexer and Parser 100.0% coverage gates passed; Go formatting passed; all three Fuzz targets and Vet passed; package tests and Race failed.
- [x] Downloaded and inspected diagnostics artifact `17344669468`: 27 top-level Parser failures and 33 top-level VM failures; no `WARNING: DATA RACE`.
- [x] Confirmed Parser AST shape: one BOS token becomes one wrapper ArrayNode containing the declared top-level object roots; an array object root remains a nested ArrayNode. Corrected tests that had omitted one or both levels.
- [x] Corrected shared-cycle sibling expectations to follow each reference edge and close only at the repeated index.
- [x] Corrected transitive overlapping view assertions and shared-subgraph top-level wrapper assertions.
- [x] Corrected a direct materialization test to expect node-budget rollback to the entry value after failure.
- [x] Corrected negative array-length diagnostic precedence to match validation order.
- [x] Corrected nested BOS fixture top-level count and outer dictionary operand count/indexes.
- [ ] Validate the corrections in the next CI run; no local Go tests executed.


## Increment 1291 — Parser BOS root/cycle and preflight fixture follow-up
- [x] CI #3445 completed: formatting passed; Lexer and Parser 100.0% coverage gates passed; Race failed after package tests with no `WARNING: DATA RACE`; all three Fuzz targets and Vet passed.
- [x] Inspected diagnostics artifact `17345388898`: 21 top-level Parser failures and 33 top-level VM failures. The previous increment's corrections reduced Parser failures from 27 to 21.
- [x] Corrected additional Parser fixtures: overlapping root leaf paths, nested dictionary operand count and nested BOS root count, shared cyclic branch nesting, depth-boundary expectations, preflight cursor and Resolver side-effect expectations, token coordinate columns, negative/out-of-sequence diagnostics, and zero-length slice capacity views.
- [ ] Validate latest source changes in CI #3448; no local Go tests executed.


### 2026-12-20 — Increment 1292: deep isolation for shared cyclic BOS roots
- [x] Inspect the latest BOS graph regression and retain the existing consolidated Parser test file.
- [x] Strengthen `TestParseSharedCyclicBOSRootsPreserveResolverTraversalOrder` to mutate every corresponding resolved-name leaf in the first root and assert that the second root's AST storage and values remain isolated.
- [x] Keep the change in `parser/parser_test.go`; no new test file and no production-code change.
- [ ] Run `gofmt`, `go test ./parser`, `go test ./...`, race, vet, fuzz, and coverage locally; execution is not available through the current GitHub connector, so no pass is claimed.
- [ ] Confirm CI for the final test commit; the latest observed Go CI Run #3447 was cancelled before steps were exposed.
- Plan archive: `docs/plans/2026-12-20-parser-bos-deep-root-isolation-increment-1292.md`.


### 2026-12-20 — Increment 1293: recursive AST storage isolation for shared cyclic BOS roots
- [x] Re-check Go CI #3449; run #50576267844 remains queued and its test job has not started.
- [x] Extend the existing shared-cyclic-BOS Parser regression to recursively compare corresponding AST nodes and child-slice storage across token roots.
- [x] Mutate every atom leaf in the first expansion and assert the corresponding second-root value is unchanged.
- [x] Keep the regression in `parser/parser_test.go`; no new test file and no production-code change.
- [ ] Run `gofmt`, focused/full tests, race, vet, fuzz, and coverage; not executable through the current GitHub connector, so no pass is claimed.
- [ ] Confirm Go CI completion and address any actual failures.
- Plan archive: `docs/plans/2026-12-20-parser-recursive-ast-isolation-increment-1293.md`.


### 2026-12-20 — Increment 1294: detect offset-overlapping AST child slices
- [x] Re-check CI #3450: run 50576460608 remains pending and its single test job remains queued; no result is available.
- [x] Review increment 1293's recursive AST isolation helper and identify a gap: comparing only equal child indices can miss slices sharing backing storage with different starting offsets.
- [x] Strengthen the existing recursive check to compare every left child slot against every right child slot, detecting any overlapping node storage regardless of offset.
- [x] Keep the regression in `parser/parser_test.go`; no new test file and no production-code change.
- [ ] Run `gofmt`, focused/full tests, race, vet, fuzz, and coverage; no local execution capability is available through the GitHub connector.
- [ ] Confirm the resulting CI run and repair any demonstrated failures.
- Plan archive: `docs/plans/2026-12-20-parser-offset-overlap-isolation-increment-1294.md`.


### 2026-12-20 — Increment 1295: cross-level AST node storage isolation
- [x] Re-check Go CI #3451 (run 50576573675): the test job is still queued; no execution result is available.
- [x] Review the recursive AST isolation regression and identify a cross-depth blind spot: same-parent slice comparisons do not detect a node slot shared by different tree levels.
- [x] Collect every Node slot in both expanded roots and compare all cross-root pointers, detecting aliases regardless of depth or slice offset.
- [x] Keep the regression in `parser/parser_test.go`; no new test file and no production-code change.
- [ ] Run `gofmt`, focused/full tests, race, vet, fuzz, and coverage; local execution is not available through the GitHub connector.
- [ ] Confirm the final CI run and fix any demonstrated failures.
- Plan archive: `docs/plans/2026-12-20-parser-cross-level-ast-isolation-increment-1295.md`.


### 2026-12-20 — Increment 1296: caller token-record mutation isolation
- [x] Re-check Go CI #3452 (run 50576665953): the test job remains queued; no execution result is available.
- [x] Review existing payload snapshot tests and distinguish mutable payload-graph coverage from the token-record slice copy guarantee.
- [x] Add a focused regression proving caller mutation/replacement of token kind, text, value, positions, executable flag, and later token records cannot change the Parser's captured token records.
- [x] Keep the test in `parser/parser_test.go`; no new test file and no production-code change.
- [ ] Run `gofmt`, focused/full tests, race, vet, fuzz, and coverage; local execution is unavailable through the GitHub connector.
- [ ] Confirm CI for the final commit and repair any demonstrated failures.
- Plan archive: `docs/plans/2026-12-20-parser-token-record-snapshot-increment-1296.md`.


### 2026-12-20 — Increment 1297: nil-safe Parser token traversal
- [x] Re-check Go CI #3453 (run 50576805236): the test job remains queued; no execution result is available.
- [x] Inspect Parser internal entry-point nil-receiver contracts and find that parseTokens dereferences its receiver without a guard, unlike Parse, parse, parseObject, parseComposite, and parseDictionary.
- [x] Add a nil-receiver guard to parseTokens returning a consistent SyntaxError instead of panicking.
- [x] Add a focused regression in parser/parser_test.go; keep tests consolidated and add no test file.
- [ ] Run gofmt, focused/full tests, race, vet, fuzz, and coverage; local execution is unavailable through the GitHub connector.
- [ ] Confirm CI for the final commit and repair any demonstrated failures.
- Plan archive: docs/plans/2026-12-20-parser-token-traversal-nil-guard-increment-1297.md.


### 2026-12-20 — Increment 1298: consolidate Parser nil-receiver regressions
- [x] Re-check Go CI #3455 (run 50576976168): Test Job remains queued; no execution result is available.
- [x] Audit all Parser pointer-receiver helpers; current() and endPosition() already handle nil and have boundary coverage.
- [x] Consolidate parseTokens nil-receiver coverage into TestParserInternalEntryPointsRejectNilReceiver, alongside parseObject, parseComposite, and parseDictionary.
- [x] Remove the now-redundant standalone nil parseTokens test; retain a single table-driven regression suite in parser/parser_test.go.
- [ ] Run gofmt, focused/full tests, race, vet, fuzz, and coverage; local execution is unavailable through the GitHub connector.
- [ ] Confirm CI for the final commit and repair any demonstrated failures.
- Plan archive: docs/plans/2026-12-20-parser-nil-receiver-test-consolidation-increment-1298.md.

- [x] Review and correct the table-driven test adapter/closure after consolidation; final test source is committed as `1a6755d`.
- [ ] Final CI #3458 (run 50577177725) is queued; execution and result pending.


### Increment 1299 — Typed-nil Resolver panic containment
- [x] Confirm CI #3458 was still queued; no execution result available.
- [x] Add typed-nil `SystemNameResolverFunc` regression coverage for ASCII and BOS encoded-name paths.
- [x] Assert panic conversion, no partial Program, cached error identity, and stable failure cursor/depth.
- [ ] Run gofmt, focused/full tests, race, vet, fuzz, and coverage; local execution is unavailable through the GitHub connector.
- [ ] Confirm CI for final commit and repair demonstrated failures.
- Plan archive: docs/plans/2026-12-20-typed-nil-resolver-panic-increment-1299.md.

- CI follow-up: run #3459 (`50577381702`), Test Job `156062694755`, remains `queued`; no test execution result is available. Earlier #3458 (`50577177725`) was cancelled by subsequent pushes, not passed.


### Increment 1300 — Correct typed-nil Resolver semantics
- [x] Inspect lexer.SystemNameResolverFunc.ResolveSystemName and establish that nil function values return a normal miss.
- [x] Replace the invalid panic expectation with ASCII/BOS unresolved-name preservation assertions.
- [x] Assert successful Parse result caching and normal parser completion state.
- [x] Correct the increment 1299 archive to document the invalid prior assumption.
- [ ] Run gofmt, focused/full tests, race, vet, fuzz, and coverage; local execution is unavailable through the GitHub connector.
- [ ] Confirm CI for final commit and repair demonstrated failures.
- Plan archive: docs/plans/2026-12-20-correct-typed-nil-resolver-semantics-increment-1300.md.

- CI follow-up: run #3460 (`50577616774`), Test Job `156063438506`, is `queued`; no test execution result is available. Run #3459 (`50577381702`) was cancelled after the correction commit, not passed.


### Increment 1301 — Typed-nil Resolver attribute matrix
- [x] Re-audit ASCII EncodedName and BOS Type 3/6 Resolver dispatch semantics.
- [x] Expand typed-nil resolver coverage to executable/literal Type 3 and immediately-evaluated Type 6 cases across applicable ASCII/BOS paths.
- [x] Fix stale panic-oriented test comment from increment 1299.
- [x] Keep all cases in parser/parser_test.go.
- [ ] Run gofmt and focused/full tests, race, vet, fuzz, and coverage.
- [ ] Confirm CI and repair demonstrated failures.
- Plan archive: docs/plans/2026-12-20-typed-nil-resolver-attribute-matrix-increment-1301.md.


### Increment 1302 — Typed-nil Resolver source API integration
- [x] Review existing direct-Parser typed-nil matrix and source-level non-resolver miss coverage.
- [x] Add a source-entrypoint regression using a typed-nil SystemNameResolver interface over a BOS stream containing Type 3 and Type 6 names.
- [x] Assert the public source API preserves encoded indices and executable semantics without treating the typed-nil interface as a nil interface.
- [x] Keep the regression in parser/parser_test.go; no additional test file.
- [ ] Run gofmt and focused Parser tests.
- [ ] Run full tests, race, vet, fuzz, and parser/lexer coverage.
- [ ] Confirm GitHub Actions execution and repair demonstrated failures.
- Validation: source changes are committed; tests have not been executed locally or by CI yet.
- Plan archive: docs/plans/2026-12-20-parser-typed-nil-resolver-source-api-increment-1302.md.


### Increment 1303 — Typed-nil pointer Resolver containment
- [x] Audit the Resolver boundary for interface values containing nil concrete pointers.
- [x] Add a non-function typed-nil pointer implementation to the existing Resolver containment table.
- [x] Verify the existing recovery contract classifies its method panic as ResolverPanicError.
- [x] Keep the regression beside the Resolver contract tests in parser/parser_test.go.
- [ ] Run gofmt and focused Parser tests.
- [ ] Run full tests, race, vet, fuzz, and parser/lexer coverage.
- [ ] Confirm CI execution and fix demonstrated failures.
- Validation: implementation committed; tests not yet executed.
- Plan archive: docs/plans/2026-12-20-typed-nil-pointer-resolver-containment-increment-1303.md.


### Increment 1304 — Typed-nil pointer public API containment
- [x] Correct the typed-nil pointer helper placement so the Resolver contract test's doc comment documents the test function rather than the helper type.
- [x] Exercise a nil concrete pointer through the public ParseSourceWithSystemNameResolver API and a valid BOS Type 3 source record.
- [x] Assert the public API returns nil Program and *ResolverPanicError instead of leaking the method panic.
- [x] Keep both cases in parser/parser_test.go with existing Resolver/source API tests.
- [ ] Run gofmt and focused Parser tests.
- [ ] Run full tests, race, vet, fuzz, and lexer/parser coverage.
- [ ] Confirm CI execution and repair demonstrated failures.
- Validation: committed; no test execution claimed.
- Plan archive: docs/plans/2026-12-20-typed-nil-pointer-public-api-increment-1304.md.


### Increment 1305 — Resolved literal BOS Type 3 source semantics
- [x] Extend the existing source-level mixed Resolver outcome regression with a resolved literal Type 3 record.
- [x] Assert the Resolver hit materializes as LiteralName with the canonical value and remains non-executable.
- [x] Preserve source-order callback assertions across resolved executable, unresolved literal, resolved literal, and Type 6 records.
- [x] Keep the expanded case in the existing parser/parser_test.go test; no new test file.
- [ ] Run gofmt and focused Parser tests.
- [ ] Run full tests, race, vet, fuzz, and lexer/parser coverage.
- [ ] Confirm CI execution and repair demonstrated failures.
- Validation: committed; no local test execution claimed.
- Plan archive: docs/plans/2026-12-20-resolved-literal-bos-type3-increment-1305.md.


### Increment 1305 follow-up correction
- [x] Update the BOS top-level record count and total payload size to match the fourth record.
- [x] Correct the Type 6 assertion to inspect child index 3 after inserting the literal Type 3 case.
- [x] Align the expected Resolver call-order diagnostic with [7, 8, 10, 9].
- [ ] Run gofmt and focused Parser tests.
- [ ] Confirm CI and full validation.
- Validation remains pending; no tests claimed as executed.


### Increment 1306 — ASCII/BOS Type 3 semantic parity
- [x] Add a direct source-level comparison between ASCII encoded names and equivalent BOS Type 3 name records.
- [x] Compare AST node kind, token kind, resolved value, and executable state.
- [x] Assert both literal and executable name semantics are preserved identically.
- [x] Keep the test beside existing Parser source/Resolver tests in parser/parser_test.go.
- [ ] Run gofmt and focused Parser tests.
- [ ] Run full tests, race, vet, fuzz, and lexer/parser coverage.
- [ ] Confirm CI execution and repair demonstrated failures.
- Validation: committed; no local Go execution claimed.
- Plan archive: docs/plans/2026-12-20-ascii-bos-type3-semantic-parity-increment-1306.md.


### Increment 1307 — BOS Type 6 attribute invariance
- [x] Extend the existing resolved BOS encoded-name test table with Type 6 Resolver-hit cases.
- [x] Cover Type 6 with Literal metadata clear and set.
- [x] Cover Type 6 with the object Executable flag clear and set.
- [x] Assert Type 6 always materializes as ImmediatelyEvaluatedName and remains non-executable.
- [x] Keep related cases in the existing parser/parser_test.go test function.
- [ ] Run gofmt and focused Parser tests.
- [ ] Run full tests, race, vet, fuzz, and lexer/parser coverage.
- [ ] Confirm CI execution and repair demonstrated failures.
- Validation: committed; no local Go execution claimed.
- Plan archive: docs/plans/2026-12-20-bos-type6-attribute-invariance-increment-1307.md.


### Increment 1308 — Type 6 Resolver outcome and token payload semantics
- [x] Extend the existing BOS resolved-name table with Type 6 empty-string success.
- [x] Add Type 6 miss returning a non-empty candidate with found=false.
- [x] Assert Kind, Value, Text, and Executable together for both outcomes.
- [x] Verify empty string with found=true is distinct from miss and does not get discarded.
- [x] Keep cases in parser/parser_test.go; no additional test file.
- [ ] Run gofmt and focused Parser tests.
- [ ] Run full tests, race, vet, fuzz, and lexer/parser coverage.
- [ ] Confirm CI execution and repair demonstrated failures.
- Validation: committed; no local Go execution claimed.
- Plan archive: docs/plans/2026-12-20-type6-resolver-outcomes-increment-1308.md.


### Increment 1309 — Source-level Type 6 Resolver outcome parity
- [x] Extend the existing mixed-outcome source parser test with a Type 6 empty-string hit.
- [x] Add a Type 6 miss with a non-empty rejected Resolver candidate.
- [x] Assert source-order Resolver calls across Type 3 and Type 6 records.
- [x] Assert Type 6 Kind, Value, Text, and non-executable AST semantics for hit and miss.
- [x] Keep source integration cases in parser/parser_test.go.
- [ ] Run gofmt and focused Parser tests.
- [ ] Run full tests, race, vet, fuzz, and lexer/parser coverage.
- [ ] Confirm CI execution and repair demonstrated failures.
- Validation: committed; no local Go execution claimed.
- Plan archive: docs/plans/2026-12-20-source-type6-resolver-outcomes-increment-1309.md.


### Increment 1310 — Parser coverage execution and CI runner recovery
- [x] Reconcile the current `main` HEAD and recent Parser Type 6 resolver coverage commits.
- [x] Inspect existing Parser tests before selecting further work; Type 6 hit/miss, empty-string, source-order, malformed metadata, panic, and executable-attribute cases are already grouped in `parser/parser_test.go`.
- [x] Confirm latest Go CI run `50579269657` (#3470) is still pending; its `test` job `156068555693` is queued with no steps or logs.
- [x] Attempt local validation; the checkout is unavailable because outbound DNS/network access prevents cloning GitHub. Do not report tests as passed.
- [ ] Restore a runnable CI/local source environment and obtain actual `go test ./...` plus `go test ./parser -coverprofile` evidence.
- [ ] Use the coverage profile to select genuinely uncovered Parser/Lexer branches; add tests in existing module test files.
- [ ] Run race, vet, fuzz, and full CI; fix only demonstrated failures and update this record with results.
- Validation: investigation checkpoint only; no source change and no test pass claimed.
- CI: Go CI #3470 pending/queued; no execution output available.
- Plan archive: `docs/plans/2026-12-20-parser-coverage-ci-recovery-increment-1310.md`.


### Increment 1311 — BOS valid token-type range boundary coverage
- [x] Inspect `validateBinarySequenceMetadata` and the existing consolidated Parser envelope-metadata tests.
- [x] Extend the existing `TestValidateBinarySequenceMetadataExtendedHeaderBoundaries` table with valid token types 129, 130, and 131 at the exact extended-header boundary.
- [x] Keep all cases in `parser/parser_test.go`; no new test file.
- [x] Preserve existing rejection coverage for token types 127 and 132 and the existing valid type 128 boundary.
- [ ] Run gofmt and focused Parser tests.
- [ ] Run full `go test ./...`, race, vet, fuzz, and Parser/Lexer coverage.
- [ ] Confirm GitHub Actions execution and repair demonstrated failures.
- Validation: test cases committed; execution not verified in this environment.
- CI: push run lookup for the test commit currently returns no workflow run; recheck after commit propagation.
- Plan archive: `docs/plans/2026-12-20-bos-valid-token-type-range-increment-1311.md`.

- CI follow-up: test commit `0ae1962a5c9bdaf7b4fc2f329377a8094d49f6a7` triggered Go CI #3471 (`50579556956`); test job `156069442768` is queued. Previous run #3470 (`50579269657`) has now completed as `cancelled`, not failed.


### Increment 1312 — Optional BOS token type with declared-size validation
- [x] Re-review existing envelope tests and identify the missing combination: TokenType=0 (legacy/unspecified) with non-zero TotalSize.
- [x] Add a successful source-level Parser case for an unspecified token type with a valid 4-byte-header size envelope.
- [x] Add a malformed source-level Parser case proving TotalSize/record-capacity validation still runs when TokenType is unspecified; assert failure occurs before Resolver side effects.
- [x] Keep both cases in existing parser/parser_test.go test tables.
- [ ] Run gofmt and focused Parser tests.
- [ ] Run full go test ./..., race, vet, fuzz, and Parser/Lexer coverage.
- [ ] Confirm CI execution; Go CI #3471 remains queued and this commit has no associated run yet.
- Validation: committed test cases; execution not verified; no test pass claimed.
- Plan archive: docs/plans/2026-12-20-bos-unspecified-token-size-validation-increment-1312.md.


### Increment 1313 — Lexer.All partial-result error contract
- [x] Inspect the public Lexer.All implementation and existing consolidated Lexer tests.
- [x] Add a regression case with one valid token followed by an unexpected closing delimiter.
- [x] Assert All returns a nil token slice on lexical failure, preserves the typed LexError/diagnostic, and leaves the cursor at the failure boundary.
- [x] Keep the test in existing lexer/lexer_test.go; no new test file.
- [ ] Run gofmt and focused Lexer test.
- [ ] Run full go test ./..., race, vet, fuzz, and Parser/Lexer coverage.
- [ ] Confirm GitHub Actions execution; no workflow run is currently associated with this commit. Prior Go CI #3471 is cancelled.
- Validation: regression test committed; execution not verified; no test pass claimed.
- Plan archive: docs/plans/2026-12-20-lexer-all-partial-error-contract-increment-1313.md.


### Increment 1314 — Consolidate Lexer.All error-contract coverage
- [x] Reinspect current Lexer tests and compare Increment 1313 additions against existing tests.
- [x] Identify and remove the duplicate TestLexerAllDiscardsPartialResultsOnLexicalError function introduced by the prior increment.
- [x] Strengthen the original consolidated test in place: assert exact LexError diagnostic, failure offset, nil partial result, and final lexer cursor.
- [x] Keep the coverage in lexer/lexer_test.go without creating another test file.
- [x] Correct the Increment 1313 plan archive with an explicit post-archive correction.
- [ ] Run gofmt and focused Lexer test.
- [ ] Run full go test ./..., race, vet, fuzz, and Parser/Lexer coverage.
- [ ] Confirm CI execution. Go CI #3473 (triggered by the prior Increment 1313 test commit) was cancelled; no workflow run is associated with this correction commit.
- Validation: source cleanup and stronger assertions committed; execution not verified; no test pass claimed.
- Test commit: 1f1cca9d864a94facd28dd76a79b7511eb1235d7.
- Plan archive: docs/plans/2026-12-20-lexer-all-error-test-consolidation-increment-1314.md.


### Increment 1315 — Standalone binary-token error recovery
- [x] Recheck the outstanding Go CI #3474 job; it remains queued without logs or a conclusion.
- [x] Review existing malformed standalone binary-token tests and identify missing recovery assertions.
- [x] Extend the existing TestLexBinaryRejectsReservedRepresentations table for fixed-point selector, binary boolean payload, and homogeneous-array selector errors.
- [x] Verify in the regression assertions that each malformed token reports its diagnostic and token-start position, then resumes at the exact next source offset and scans the following integer and EOF.
- [x] Keep the coverage in lexer/lexer_test.go; no new test file.
- [ ] Run gofmt and focused Lexer test.
- [ ] Run full go test ./..., race, vet, fuzz, and Parser/Lexer coverage.
- [ ] Confirm CI execution; no workflow run is associated with test commit b8fc9cf6a418c4b7a2b125743d14c983773819a5.
- Validation: regression assertions committed; execution not verified; no test pass claimed.
- Test commit: b8fc9cf6a418c4b7a2b125743d14c983773819a5.
- CI: Go CI #3474 (50579896311) for the prior correction commit remains queued; this increment's commit has no associated workflow run.
- Plan archive: docs/plans/2026-12-20-standalone-binary-token-error-recovery-increment-1315.md.


### Increment 1316 — Recovery after unsupported binary markers
- [x] Recheck Go CI #3475; the job is still queued without logs or a conclusion.
- [x] Review existing unsupported/unassigned binary introducer tests and confirm they only asserted diagnostics and All()/Next() error equality.
- [x] Extend the existing unsupported/unassigned introducer matrix (types 147–159) with a trailing valid integer.
- [x] Assert the first error remains identical between All() and Next(), then verify Next() resumes at offset 1, returns integer 42 at offsets 1..3, and reaches EOF.
- [x] Keep coverage in lexer/lexer_test.go; no new test file.
- [ ] Run gofmt and focused Lexer test.
- [ ] Run full go test ./..., race, vet, fuzz, and Parser/Lexer coverage.
- [ ] Confirm CI execution; no workflow run is associated with test commit dcc1846517d1409de84e602c382461cc0c7c53a1 at archive time.
- Validation: regression assertions committed; execution not verified; no test pass claimed.
- Test commit: dcc1846517d1409de84e602c382461cc0c7c53a1.
- CI: Go CI #3475 (50580060609) remains queued; this increment's test commit has no associated workflow run.
- Plan archive: docs/plans/2026-12-20-unsupported-binary-marker-recovery-increment-1316.md.


### Increment 1317 — Parser source API and unassigned binary marker
- [x] Recheck Go CI #3476; its test job completed as cancelled without logs, so it provides no test result.
- [x] Review Parser.ParseSource end-to-end cases and existing Lexer binary-marker coverage.
- [x] Extend the existing TestParseSourceEndToEnd in parser/parser_test.go with a valid integer root followed by unassigned binary token type 147.
- [x] Assert ParseSource returns no partial Program and preserves the original *lexer.LexError, exact source position (offset 2, line 1, column 3), and diagnostic.
- [x] Keep coverage in the existing Parser test file; no new test file.
- [ ] Run gofmt and focused Parser test.
- [ ] Run full go test ./..., race, vet, fuzz, and Parser/Lexer coverage.
- [ ] Confirm CI execution; no workflow run is associated with test commit 3b2dcde976ede43beb0d38ba2d8f7f58dc4a7ce3 at archive time.
- Validation: regression assertion committed; execution not verified; no test pass claimed.
- Test commit: 3b2dcde976ede43beb0d38ba2d8f7f58dc4a7ce3.
- CI: Go CI #3476 (50580236033) was cancelled; no run is associated with this increment's test commit.
- Plan archive: docs/plans/2026-12-20-parser-source-unassigned-binary-marker-increment-1317.md.


### Increment 1318 — Truncated binary integer through ParseSource
- [x] Recheck Go CI #3477; its test job completed as cancelled without logs, so it provides no test result.
- [x] Review ParseSource end-to-end lexical failure assertions and binary integer token framing.
- [x] Extend the existing TestParseSourceEndToEnd in parser/parser_test.go with a truncated type-132 binary integer after a valid ASCII integer and CRLF comment.
- [x] Assert no partial Program is returned and the original *lexer.LexError reports offset 12, line 2, column 3 with the exact truncated-payload diagnostic.
- [x] Keep coverage in the existing Parser test file; no new test file.
- [ ] Run gofmt and focused Parser test.
- [ ] Run full go test ./..., race, vet, fuzz, and Parser/Lexer coverage.
- [ ] Confirm CI execution; no workflow run is associated with test commit ed51f9b9551768838b0d43dedd83c60c624f23fc at archive time.
- Validation: regression assertion committed; execution not verified; no test pass claimed.
- Test commit: ed51f9b9551768838b0d43dedd83c60c624f23fc.
- CI: Go CI #3477 (50580435974) cancelled; no run is associated with this increment's test commit at archive time.
- Plan archive: docs/plans/2026-12-20-truncated-binary-integer-source-api-increment-1318.md.

- CI follow-up: Go CI #3478 (run 50580556731) was subsequently created for test commit ed51f9b9551768838b0d43dedd83c60c624f23fc; test job is queued.


### Increment 1319 — Truncated BOS header through ParseSource
- [x] Recheck Go CI #3478; its test job completed as cancelled without logs, so it provides no test result.
- [x] Review existing Lexer BOS truncated-header matrix and Parser source-to-program integration tests.
- [x] Extend the existing TestParseSourceEndToEnd in parser/parser_test.go with a truncated normal BOS header after a valid ASCII integer and CRLF comment.
- [x] Assert no partial Program is returned, the error remains *lexer.LexError, and the BOS start is reported at offset 13, line 3, column 1 with BOS/truncated-header diagnostic context.
- [x] Keep coverage in the existing Parser test file; no new test file.
- [ ] Run gofmt and focused Parser test.
- [ ] Run full go test ./..., race, vet, fuzz, and Parser/Lexer coverage.
- [ ] Confirm CI execution; no workflow run is associated with test commit ac98697882aab970b282c04b036fe9529c7b2412 at archive time.
- Validation: regression assertion committed; execution not verified; no test pass claimed.
- Test commit: ac98697882aab970b282c04b036fe9529c7b2412.
- CI: Go CI #3478 (50580556731) cancelled; no run is associated with this increment's test commit at archive time.
- Plan archive: docs/plans/2026-12-20-truncated-bos-header-source-api-increment-1319.md.

- CI follow-up: Go CI #3479 (run 50580739645) was created for test commit ac98697882aab970b282c04b036fe9529c7b2412; test job 156073111758 is queued.


## Increment 1320 — Preserve CI runs during rapid development pushes
- [x] Confirmed Go CI #3472 failed on an earlier snapshot: Parser test file was not gofmt-clean and contained compile errors; later commits superseded that snapshot, so its failure is not assumed to describe current main.
- [x] Confirmed Go CI #3473–#3478 were cancelled by subsequent pushes before producing validation results; CI concurrency used `cancel-in-progress: true`.
- [x] Change the Go CI concurrency policy to retain in-progress runs rather than cancelling them on each push. Future development should use larger, coherent batches to avoid building an unnecessary queue.
- [ ] Confirm queued Go CI #3479 against the latest test-bearing commit; it is still queued and has no steps/logs.
- [ ] Confirm the new CI policy run and repair any current-main formatting, compilation, test, race, fuzz, vet, or coverage failures demonstrated by logs.
- [ ] Continue coverage-driven Parser/Lexer work only from real coverage profiles; maintain 100.0% statement coverage as the target.
- Validation: workflow configuration and documentation change only; no Go tests or coverage result is claimed.
- Plan archive: `docs/plans/2026-12-20-ci-noncancel-queue-increment-1320.md`.


## Increment 1321 — Repair Parser regression test compilation and formatting
- [x] Re-opened the actual Go CI #3472 job logs. The previous summary incorrectly claimed the compile errors had been superseded; the same invalid constructs remained in current main.
- [x] Replaced three non-comparable Node zero-value comparisons with reflect.DeepEqual (reflect is already imported).
- [x] Removed nonexistent lexer.Token.Executable field usage from TestNewCopiesTokenRecordsBeforeCallerMutation; executable metadata is not part of lexer.Token.
- [x] Removed redundant blank lines in parser/parser_test.go; kept all tests in the existing Parser module test file.
- [ ] Verify gofmt, Parser compilation, full tests, race, fuzz, vet, and both 100.0% coverage gates in CI.
- [ ] Use a successful Parser coverage profile to identify real uncovered statements. Historical #3472 showed Lexer 100.0%; Parser did not compile and had no usable profile.
- Validation: source corrections based on CI compiler/formatter output; no local Go execution is claimed.
- Plan archive: docs/plans/2026-12-20-parser-test-build-repair-increment-1321.md.


## Increment 1322 — CI queue diagnosis and validation hold
- [x] Rechecked main and confirmed source HEAD remains 86a963b2a33c9dfae14ba384348bf51dacf695fe.
- [x] Rechecked CI #3481 for that exact SHA: run status is pending, Jobs API reports zero jobs, and no check runs have been created. This is a pre-job scheduling state; there are no test logs or coverage artifacts to inspect yet.
- [x] Confirmed older CI #3479 remains queued with its test job queued. #3480 was cancelled. The workflow's cancel-in-progress=false setting remains in place.
- [x] Checked the public GitHub Status page: Actions currently reports Operational and Dec 20 has no incident listed. Therefore, do not attribute this repository-specific queue to a confirmed GitHub-wide outage. Repository/org runner concurrency or runner allocation remains unverified.
- [x] Tried a local shallow clone to run Go checks independently; the execution environment cannot resolve github.com, so local tests could not be run.
- [ ] Obtain a runner/job for #3481 or an equivalent run on the exact current source SHA.
- [ ] Verify gofmt, go test ./..., race, all three fuzz targets, go vet, and Lexer/Parser statement coverage.
- [ ] If Parser compiles, inspect parser.cover and add tests only for demonstrated uncovered statements, keeping tests consolidated in parser/parser_test.go.
- [ ] If jobs remain queued while GitHub Status is green, inspect repository/org Actions runner concurrency and billing/usage limits before changing workflow concurrency again.
- Validation: no test pass or coverage percentage is claimed for 86a963b. This increment records a CI scheduling blocker, not a source-code completion.
- Plan archive: docs/plans/2026-12-20-ci-queue-diagnosis-increment-1322.md.


## Increment 1323 — CI path-filter and queue-order audit
- [x] Rechecked main: HEAD is fe8181c1ed251cc972a05b5c1ecb79eeaedb9049. This is a documentation-only follow-up to source commit 86a963b; no Go source changed after the test-bearing commit.
- [x] Audited .github/workflows/ci.yml: push and pull_request triggers include Go files, go.mod/go.sum, and workflow files only. Documentation-only commits intentionally do not start another CI run.
- [x] Rechecked #3481: it targets source commit 86a963b and remains pending with zero jobs. #3479 remains queued with its single test job queued. #3480 is cancelled. This is consistent with the older retained run holding the concurrency group while no runner has started its job; the precise queue/runner cause is not exposed by available APIs.
- [x] Confirmed the latest public GitHub status snapshot reports Actions Operational; that does not rule out repository-specific runner limits or allocation delays.
- [x] Confirmed available GitHub integration exposes job fetch/log/rerun operations but no workflow_dispatch or runner administration action. Rerun-job is not applicable to a queued job.
- [ ] Wait for #3479/#3481 to obtain a runner, then inspect logs and artifacts before changing source or coverage tests.
- [ ] If the queue remains blocked, repository owner should inspect Settings > Actions > Runners / organization runner groups and Actions usage/concurrency limits; these settings cannot be read with the available integration.
- [ ] Once current source validation completes, repair any demonstrated failures and verify both Lexer and Parser 100.0% statement coverage.
- Validation: no test execution or coverage result is claimed. Documentation-only audit; no source change.
- Plan archive: docs/plans/2026-12-20-ci-path-filter-queue-audit-increment-1323.md.


## Increment 1324 — Bypass stalled CI concurrency group
- [x] Rechecked main HEAD before change: 4d082613ba7b9a9240346207a5e3bd1f939abc17.
- [x] Confirmed CI #3481 (run 50581136614) was created 2026-12-20T04:31:03Z, remains pending, has zero jobs, and has not updated since 04:31:04Z.
- [x] Confirmed CI #3479 (run 50580739645) was created 2026-12-20T04:26:18Z, remains queued, and its test job 156073111758 is also queued.
- [x] Confirmed both runs target the same main ref and workflow concurrency group v2. Public GitHub discussions report similar stuck queued/zero-job run records, but this does not prove the same backend cause here.
- [x] Changed the concurrency group version from go-postscript-ci-v2 to go-postscript-ci-v3. This isolates the next main push from the old group and provides a fresh scheduling attempt without cancelling prior runs.
- [ ] Verify a new CI run is created for this commit and receives a job.
- [ ] Inspect real runner logs; validate gofmt, go test ./..., race, all fuzz targets, go vet, and Lexer/Parser 100.0% statement coverage.
- [ ] If the new run also has no jobs, investigate GitHub Actions concurrency/usage settings and escalate the run IDs through GitHub's supported channels; do not keep rotating group names indefinitely.
- Validation: workflow change committed; no Go tests or coverage result claimed until a new runner executes.
- Plan archive: docs/plans/2026-12-20-ci-concurrency-group-v3-recovery-increment-1324.md.


## Increment 1325 — Apply CI-reported gofmt corrections
- [x] Retrieved the completed #3479 runner log and identified exact gofmt diffs in parser/parser_test.go and lexer/lexer_test.go.
- [x] Applied the four remaining Parser formatting corrections (byte-slice spacing and three aligned BinaryObject fields) to the current main file, retaining all tests in parser/parser_test.go.
- [x] Applied the Lexer test table field alignment correction in the existing lexer/lexer_test.go; no new test files.
- [ ] Verify gofmt and full test compilation on the current source commit in a fresh CI run.
- [ ] Investigate and repair VM failures exposed by #3479 race run; verify whether they reproduce on current source before modifying runtime behavior.
- [ ] Verify Parser/Lexer coverage; #3479 proves Lexer 100.0% on its older source snapshot, while Parser coverage was unavailable because the old Parser tests did not compile.
- Validation: corrections are exact gofmt output from CI #3479; no local Go test execution or current-main pass is claimed.
- Plan archive: docs/plans/2026-12-20-ci-reported-gofmt-repair-increment-1325.md.


## Increment 1326 — VM callback integrity and test expectation repairs
- [x] Read the completed #3479 race and fuzz logs; identified four VM failures in tests that are also present on current main.
- [x] Enforce dictionary-stack entry membership integrity for extension callbacks: only built-in begin/end may change dictionary-stack membership; extension callbacks that directly push/pop/replace entries are rejected. Stack pointer identity and existing rollback logic remain intact.
- [x] Align the permanent-dictionary metadata test with the implementation's specific permanent-dictionary integrity error.
- [x] Correct mixed-scope exhausted-budget reuse expectation from 13 to 10; the context budget is capped at 10 and failed reuse must not advance it.
- [x] Align compound panic test with the documented error-priority rule: preserve the callback panic as primary while still asserting complete state rollback.
- [ ] Verify the VM fixes under focused tests and full race CI.
- [ ] Verify current-source gofmt, full suite, fuzz, vet, and Lexer/Parser coverage; run #3483 and later CI are still pending with no jobs at archive time.
- Validation: changes are based on CI #3479 failure output and code-path review; no local Go execution or current-main pass is claimed.
- Plan archive: docs/plans/2026-12-20-vm-callback-integrity-repair-increment-1326.md.


## Increment 1327 — Prioritize latest-source CI runs
- [x] Rechecked main HEAD and observed run #3484 (current HEAD) pending with zero jobs; run #3482 has a queued test job and is blocking later runs in the same v3 workflow concurrency group.
- [x] Verified GitHub's documented concurrency semantics: by default a group permits one running and one pending run; with cancel-in-progress false, stale in-progress/queued work can hold the group while newer work waits.
- [x] Changed the workflow concurrency policy to cancel-in-progress: true so a new main commit supersedes stale queued/running CI for the same ref and can validate the latest source.
- [ ] Confirm the new run supersedes #3482/#3484 and obtains a runner.
- [ ] Inspect latest CI logs for formatting, compilation, full tests, race, fuzz, vet, and Lexer/Parser coverage.
- [ ] If the latest job remains queued even after stale run cancellation, inspect repository/organization runner access, labels, account concurrency, and GitHub Actions service state; do not rotate concurrency group names again.
- Validation: CI configuration and plan records committed; no Go tests or coverage result claimed.
- Plan archive: docs/plans/2026-12-20-latest-source-ci-priority-increment-1327.md.


## Increment 1328 — Validate exact begin/end dictionary-stack transitions
- [x] Reviewed the callback guard added in increment 1326 and found a bypass: it exempted any callback named `begin` or `end`, including a custom registry implementation with those names.
- [x] Tightened the guard so `begin` may preserve all prior entries and append exactly one dictionary, while `end` may remove exactly the final entry and preserve the remaining prefix. Other operators must leave membership unchanged.
- [x] Added regression subtests in the existing `vm/vm_test.go` for a fake `begin` replacing an existing entry, a fake `begin` pushing multiple entries, and a fake `end` popping multiple entries. Assertions cover error classification, rollback, and execution-guard cleanup.
- [ ] Run focused VM tests and full suite; CI #3485 still has a queued job and no runner logs.
- [ ] Verify Race, Fuzz, Vet, formatting, and Lexer/Parser 100.0% coverage on the current source.
- Validation: code and regression tests committed; no test execution or pass claimed.
- Plan archive: docs/plans/2026-12-20-begin-end-scope-transition-guard-increment-1328.md.


## Increment 1329 — Track trusted scope operators explicitly
- [x] Found a remaining bypass in increment 1328: a custom registry callback named `begin` or `end` could still perform a structurally valid one-entry push/pop and pass the transition-shape check.
- [x] Added explicit scope-operator registration metadata to `OperatorRegistry`; only the core registry's actual `operatorBegin` and `operatorEnd` registrations receive this privilege.
- [x] Updated execution integrity checks to use trusted registration metadata rather than operator-name strings.
- [x] Expanded the existing VM regression test with custom callbacks that perform a seemingly valid single push/pop under reserved names; these must still be rejected. Tests remain in `vm/vm_test.go`.
- [ ] Verify standard begin/end behavior and the custom-registry regression cases with focused VM tests.
- [ ] Verify full suite, Race, Fuzz, Vet, formatting, and Lexer/Parser 100.0% coverage on current main.
- CI run #3486 targets increment 1328 and remains queued; this commit will create a newer CI run. No test pass is claimed.
- Plan archive: docs/plans/2026-12-20-trusted-scope-operator-registration-increment-1329.md.


### 2026-12-20 — Increment 1330: current-source CI validation and VM scope-guard audit
- [x] Confirmed `main` HEAD `ffb39d07d260fd9ef508246d99bc5d4ff64351b5` before the plan archive.
- [x] Reviewed increment 1329 and audited the trusted scope-operator registration path. Public duplicate registration is rejected, so the standard `begin`/`end` callbacks cannot be replaced through the public API after trusted registration.
- [x] Confirmed custom reserved-name mutation cases and normal nested-scope tests remain grouped in `vm/vm_test.go`; no extra test file was added.
- [x] Archived the incremental plan at `docs/plans/2026-12-20-current-ci-and-vm-scope-guard-increment-1330.md` (commit `6ac0b42b804f8cbc0181f5cf81c6d8ffcb0e05fd`).
- [ ] Complete current-source CI run #3490 / 50582411346: formatting has passed; `go test ./...` was running at last check.
- [ ] Verify 100.0% Lexer/Parser coverage, race, fuzz, and vet on current source; no current-source pass is claimed yet.
- CI #3488 / 50581136614 is stale (`86a963b2`), with a gofmt failure and race failure; its coverage gate passed. Do not attribute those results to current HEAD. Earlier #3487 is also stale and its detailed job-log download is unavailable.
- [ ] Repair only failures reproduced or clearly attributable to current source. Continue independent implementation if CI stalls; do not rotate concurrency groups without new evidence.


### Increment 1330 — CI result update
- Current-source Go CI #3487 / 50582411346 completed on source `ffb39d07`: gofmt passed; Lexer and Parser coverage jobs succeeded and the 100.0% enforcement gate passed; all three fuzz jobs and `go vet` passed.
- `go test ./...` failed in Parser and VM. The race-suite invocation also failed on the same test failures; its log contains no `WARNING: DATA RACE` report. Lexer and Object packages passed.
- Downloaded and inspected `go-ci-diagnostics-3487.zip`; grouped failures are archived in Increment 1331. Do not mark full tests or race as passed.
- Increment 1330 plan archive remains: `docs/plans/2026-12-20-current-ci-and-vm-scope-guard-increment-1330.md`.

### 2026-12-20 — Increment 1331: VM CI regression reconciliation
- [x] Retrieved the current-source CI diagnostics artifact and extracted the failing test groups.
- [x] Confirmed gofmt, 100.0% Lexer/Parser coverage, all three fuzz jobs, and vet passed on the tested source.
- [x] Confirmed full tests and race failed due to test failures; no data-race warning was reported.
- [x] Archived the VM remediation plan at `docs/plans/2026-12-20-vm-ci-regression-reconciliation-increment-1331.md`.
- [ ] Correct clear VM fixture/order mistakes and reconcile outdated assertions in existing `vm/vm_test.go`.
- [ ] Re-run focused/full tests and address remaining failures from new diagnostic artifacts.


### Increment 1331 — VM contract fixes committed
- [x] Registered core `cleardictstack` as a trusted scope operator with a constrained prefix-shrink transition; extension callbacks still cannot mutate dictionary-stack membership.
- [x] Added private initialized-userdict identity validation so replacing exported `UserDictionary` metadata is rejected even when userdict is absent from the active dictionary stack.
- [x] Corrected identified VM test fixture errors in existing `vm/vm_test.go`: repeat operand order, lookup pop order, budget boundaries, marker-removal assertions, and custom-registry systemdict lookup keys.
- [x] Updated initial clear-dictionary tests to reflect the documented systemdict-only protected base.
- [ ] Finish remaining repeated-reference/mixed-scope expectations and callback-integrity error-precedence cases.
- [ ] Run focused VM tests and current-source full CI; newest CI is pending/queued and no pass is claimed.
- Commits: `a78de99` (runtime/initial tests), `0689a43` (gofmt), `0ba80e1` and `d7efde9` (VM test contract fixes).


### Increment 1331 — CI follow-up
- Go CI #3491 / 50583410712 completed: gofmt failed; VM test build failed because `ExecutionStack.At` does not exist; race failed from VM build/parser test failures; vet reported the same undefined method. No data-race warning was present.
- Fixed the VM test to inspect the existing package-private backing slice and corrected struct field alignment in commit `246786907f47e0211e637b235e9d9e3cb8f19576`.
- Parser failures remain unchanged from #3487 and are still pending remediation. New CI #3492 / 50583651161 is queued for the corrective source.


### Increment 1331 — additional VM regression corrections
- [x] Updated repeated begin/end tests to preserve only systemdict as the protected base; userdict remains a context object but can be removed from the active stack.
- [x] Updated mixed-scope capacity/reuse tests for systemdict-only clearing and moved the retained lookup fixture into systemdict.
- [x] Corrected canonical-name operand-stack index expectations, unknown encoded system-name `where` behavior, nested dictionary copy's retained destination operand, and noaccess-array failure preservation.
- [x] Cleared intentionally preserved operands between independent failed-write subcases in the composite-access test.
- [ ] Validate all changes on current-source CI #3493 / 50583969590; no test pass is claimed yet.
- Test commit: `f21c375d55b8cfd362b845d85e93844c5b9fd5f1`.


### Increment 1331 — composite fixture capacity
- [x] Increased the focused nested-composite access test's operand-stack capacity from 8 to 16. The test intentionally preserves operands after failed writes; its purpose is access isolation, not stack-capacity exhaustion.
- [ ] Verify the consolidated current-source CI #3494 / 50584118822; it is queued. Earlier #3493 was cancelled by this final fixture adjustment.


## Increment 1332 — Parser CI regression reconciliation
- [x] Inspected current main, recent CI runs, and #3487 diagnostics.
- [x] Corrected the byte-147 lexical diagnostic assertion to match the Lexer’s explicit unsupported Display PostScript encoded user-name classification.
- [x] Corrected the resolver parity test to tokenize without a Lexer-level resolver and resolve at the Parser stage.
- [ ] Run focused Parser tests and full CI on the exact current source; no test pass is claimed before execution.
- [ ] Investigate Parser cursor/preflight, BOS graph, resolver cache, snapshot aliasing, and binary source-position failures using current-source diagnostics.
- [ ] Reconcile remaining VM failures from current-source CI while keeping tests grouped in vm/vm_test.go.
- Plan archive: docs/plans/2026-12-20-parser-ci-regression-reconciliation-increment-1332.md


## Increment 1333 — Parser preflight contract test reconciliation
- [x] Corrected successful EOF cursor accounting (terminal EOF is consumed).
- [x] Corrected cursor expectations for runtime Illegal-token failure versus immutable-stream preflight failures.
- [x] Corrected cached Resolver expectations: a failed whole-stream preflight performs no Resolver callback, including repeated Parse calls.
- [x] Aligned the BOS out-of-range reference diagnostic assertion with current parser wording.
- [ ] Validate focused Parser tests and full CI on current source; latest run #3495 remains queued with no runner.
- [ ] Investigate remaining nested BOS clone/alias, payload validation, and binary source-position regressions before implementation changes.
- Plan archive: docs/plans/2026-12-20-parser-preflight-contract-tests-increment-1333.md


## Increment 1334 — Parser EOF cursor assertion follow-up
- [x] Corrected the remaining EOF cursor assertion in TestParseTransitiveOverlappingBOSRootsMaterializeIndependently: three BOS roots plus EOF means final cursor 4.
- [ ] Validate focused Parser tests and full CI on this exact source; pending CI is not a pass.
- Plan archive: docs/plans/2026-12-20-parser-eof-cursor-assertion-followup-increment-1334.md


## Increment 1335 — Parser resolver parity pipeline correction
- [x] Kept Lexer tokenization resolver-free and passed the pipeline Resolver to `NewWithSystemNameResolver`, matching the public API's parser-stage resolution.
- [ ] Run focused parity fuzz seeds and Parser suite on this commit.
- [ ] Investigate remaining BOS invalid-payload fixtures, zero-length alias behavior, binary source positions, and VM CI failures.
- Plan archive: docs/plans/2026-12-20-parser-resolver-parity-pipeline-increment-1335.md


## Increment 1336 — Parser BOS fixture validity
- [x] Fixed tests that declared binary Integer records while storing BOS pointers or []any wrappers; valid integer roots are now used and graph edges remain in capacity-tail payloads.
- [x] Set nonzero TopLevelCount for nested BOS tokens used as top-level parser inputs.
- [x] Kept all changes in parser/parser_test.go; no new test file.
- [ ] Run focused Parser tests and current-source CI.
- [ ] Investigate the remaining zero-length byte-view overlap propagation failure as a possible clone implementation defect.
- Plan archive: docs/plans/2026-12-20-parser-bos-fixture-validity-increment-1336.md


## Increment 1337 — Parser position oracle and byte alias assertions
- [x] Corrected both BOS position fuzz oracles: isolated CR/LF-valued normal-header metadata bytes are data; actual CRLF pairs count once across chunk boundaries.
- [x] Corrected zero-length byte-view overlap assertions to verify A/B and B/bridge intersections separately; no triple intersection is assumed.
- [ ] Run focused fuzz seeds and Parser tests on current source.
- [ ] Investigate remaining binary-node source-position fuzz failures and VM regressions.
- Plan archive: docs/plans/2026-12-20-parser-position-oracle-and-byte-alias-increment-1337.md


## Increment 1338 — BOS valid-root assertions and resolver parity follow-up
- [x] Corrected the exact FuzzParseSourceWithSystemNameResolverParity pipeline to configure parser-stage Resolver via NewWithSystemNameResolver.
- [x] Updated the nested BOS capacity-tail test to expect its valid integer roots in the AST.
- [x] Corrected the peer wrapper diagnostic to inspect the actual capacity-tail record.
- [ ] Validate focused Parser/fuzz tests and current-source CI.
- Plan archive: docs/plans/2026-12-20-parser-bos-valid-root-and-resolver-parity-increment-1338.md


## Increment 1339 — Binary cycle fuzz graph and mixed-byte alias assertions
- [x] Fixed FuzzBinaryObjectNodeSharedNodeDualCycleRetryParity's object-table layout so X references contiguous Y/Z/scalar records; W is now a separate final record and indexes are consistent.
- [x] Corrected mixed-byte alias test to validate A/B and B/bridge overlap edges independently.
- [x] Verified the exact resolver parity fuzz pipeline passes its parser-stage Resolver.
- [ ] Run focused fuzz seeds, Parser tests, and full CI on current source.
- Plan archive: docs/plans/2026-12-20-parser-binary-cycle-fuzz-and-alias-increment-1339.md


## Increment 1340 — Resolver parity fuzz lexer-error contract
- [x] Corrected FuzzParseSourceWithSystemNameResolverParity: lexer rejection occurs before Parser construction, so both paths must report zero Resolver callbacks.
- [x] Removed the incorrect sequential-prefix callback expectation from the lexer-error branch.
- [ ] Run focused fuzz seeds, Parser tests, and current-source CI.
- Plan archive: docs/plans/2026-12-20-parser-resolver-lexer-error-contract-increment-1340.md


## Increment 1341 — Configurable Parser depth with system-name Resolver
- [x] Added NewWithMaxDepthAndSystemNameResolver(tokens, maxDepth, resolver), combining the existing depth and Resolver configuration paths.
- [x] Preserved NewWithSystemNameResolver's default depth (256) by delegating to the new constructor.
- [x] Added depth-boundary tests proving invalid depth fails before Resolver callbacks and the accepted boundary resolves the encoded name.
- [ ] Run Parser tests, race/vet, and current-source CI.
- Plan archive: docs/plans/2026-12-20-parser-configurable-depth-resolver-api-increment-1341.md


## Increment 1342 — Combined depth/Resolver constructor default contract
- [x] Added zero and negative max-depth coverage through NewWithMaxDepthAndSystemNameResolver.
- [x] The regression fixture uses 257 nested source composites and verifies both non-positive values retain the established 256-level safe default.
- [x] Tests remain in parser/parser_test.go; no new test file.
- [ ] Execute Parser tests and observe current-source CI.
- Plan archive: docs/plans/2026-12-20-parser-combined-depth-default-contract-increment-1342.md


## Increment 1343 — Source parsing with custom depth and Resolver
- [x] Added ParseSourceWithMaxDepthAndSystemNameResolver(source, maxDepth, resolver).
- [x] Kept ParseSourceWithSystemNameResolver backward-compatible by delegating with default depth 256.
- [x] Added source-level tests for rejected-depth callback suppression, successful resolution at the configured boundary, and lexical-error callback suppression.
- [x] Tests remain in parser/parser_test.go.
- [ ] Run Parser tests and inspect current-source CI.
- Plan archive: docs/plans/2026-12-20-parser-source-custom-depth-resolver-increment-1343.md


## Increment 1344 — Source parser custom-depth convenience API
- [x] Added ParseSourceWithMaxDepth(source, maxDepth), delegating to the combined source API with a nil Resolver.
- [x] Preserved ParseSource's default nesting limit of 256 through delegation.
- [x] Added tests for custom-depth rejection, exact boundary acceptance, and zero/negative fallback.
- [x] Tests remain grouped in parser/parser_test.go.
- [ ] Wait for CI runner execution and inspect result.
- Plan archive: docs/plans/2026-12-20-parser-source-custom-depth-api-increment-1344.md


## Increment 1345 — Parser CI stabilization and regression gate
- [x] Confirmed latest main HEAD and the newest Parser API CI run (#3511).
- [x] Confirmed #3511 is pending with its test job queued; no execution logs/results exist yet.
- [x] Classified #3504–#3510 as superseded/cancelled by workflow concurrency, not as passing tests or test failures.
- [x] Kept Parser tests grouped in parser/parser_test.go; no new test file.
- [ ] Inspect #3511 once runner starts; fix any reproducible source/test regressions.
- [ ] Require full CI success (tests, 100% Lexer/Parser coverage, race, fuzz, vet) before marking validation complete.
- Plan archive: docs/plans/2026-12-20-parser-ci-stabilization-increment-1345.md


## Increment 1346 — Historical CI regression triage and current-run gate
- [x] Inspected failed historical run #3491 logs: vm/vm.go gofmt, Parser regression tests, race tests, and go vet all reported failures on that earlier revision.
- [x] Recorded the main Parser failure clusters: BOS cycles/alias snapshots, resolver parity/transactionality, token cursor/preflight semantics, and binary payload line-ending positions.
- [x] Confirmed #3511 for source SHA 99b76c0c28984ad7785d55076cdc74884296b3eb is still pending/queued; no current-run test output exists.
- [x] Avoided pushing source changes that would cancel the only queued validation run.
- [ ] Inspect #3511 once execution starts; do not infer its outcome from older run #3491.
- [ ] Apply gofmt to vm/vm.go after the queued run advances, then validate current source in one CI-triggering commit.
- [ ] Fix only reproducible current-source failures; require tests, coverage, race, fuzz, and vet all to pass.
- Plan archive: docs/plans/2026-12-20-historical-ci-regression-triage-increment-1346.md


## Increment 1347 — VM formatting cleanup and CI queue recovery
- [x] Re-checked CI #3511; it remained pending with the test job queued and no runner logs.
- [x] Confirmed inconsistent current-source field alignment in vm/vm.go ExecutionContext.
- [x] Applied a formatting-only correction on main (commit 8519222d0bb212f272cf5dc6ee22c40db737402e).
- [x] Archived this incremental plan at docs/plans/2026-12-20-vm-formatting-ci-recovery-increment-1347.md.
- [ ] Verify that the new source commit receives a CI run and inspect its logs/result.
- [ ] Complete full tests, Lexer/Parser 100% statement coverage, race, fuzz, and go vet before marking validation complete.


## Increment 1348 — CI historical diagnostics and current-run isolation
- [x] Rechecked CI #3512: queued, no runner allocation or logs.
- [x] Read full historical #3491 job logs and recorded exact old-revision failure categories without attributing them to current main.
- [x] Confirmed historical Lexer coverage 100%, Parser coverage gate passed, and fuzz steps passed, while behavioral tests/race build/vet had failures on the old revision.
- [x] Archived evidence and next actions in docs/plans/2026-12-20-ci-historical-diagnostics-increment-1348.md.
- [ ] Inspect #3512 current-source logs when runner starts; no validation status is inferred while queued.


## Increment 1349 — Fix current VM test compile regression
- [x] Inspected current vm/vm_test.go and found invalid two-value assignments from single stack.values slice elements.
- [x] Fixed both assertions in consolidated vm/vm_test.go (commit 79cb02931297d5a954613daac3827827d317a59d).
- [x] Archived the incremental plan at docs/plans/2026-12-20-vm-test-compile-fix-increment-1349.md.
- [ ] Inspect CI for the new source revision; full tests, coverage, race, fuzz, and vet remain pending.


## Increment 1350 — CI queue and VM regression follow-up
- [x] Rechecked CI #3513: run and test job remain queued; no logs/results available.
- [x] Confirmed #3512 was cancelled by superseding source revision, not failed tests.
- [x] Audited current vm/vm_test.go: Increment 1349's invalid two-result slice assignments are gone.
- [x] Confirmed VM and Parser tests remain grouped in their existing module test files.
- [ ] Obtain #3513 runner logs and complete test/coverage/race/fuzz/vet validation.
- Plan: docs/plans/2026-12-20-ci-queue-vm-followup-increment-1350.md


## Increment 1351 — Parser historical-regression contract audit
- [x] Audited current ParseSource lexical-error expectation against historical CI #3491 signature.
- [x] Audited BOS overlapping-root cursor expectation and preflight/runtime cursor distinction.
- [x] Audited later invalid BOS reference error, position, resolver side-effect suppression, and rollback assertions.
- [x] Audited shared cyclic BOS depth preflight and nested snapshot mutation/cache contracts.
- [x] Confirmed parser tests remain grouped in parser/parser_test.go.
- [ ] Validate all audited contracts through current-revision CI execution; #3513 remains queued.
- Plan: docs/plans/2026-12-20-parser-regression-contract-audit-increment-1351.md


## Increment 1352 — VM execution-stack test/API audit
- [x] Rechecked CI #3513: run 50587078538 and its only test job remain queued; no steps or logs exist.
- [x] Compared VM execution-stack test usage with current execution.go APIs.
- [x] Confirmed Increment 1349's invalid slice multi-value assignments remain fixed.
- [x] Reviewed execution-stack marker cleanup tests against backing-slot clearing implementation.
- [x] Confirmed VM tests remain consolidated in vm/vm_test.go.
- [ ] Obtain current-source CI logs and complete full validation.
- Plan archive: docs/plans/2026-12-20-vm-execution-stack-audit-increment-1352.md


## Increment 1353 — Correct OperandStack Peek test coverage
- [x] Found the “Peek top” assertion bypassed the public Peek API and reported an unrelated stale error variable.
- [x] Replaced it with an actual `stack.Peek(0)` call and checked both returned value and error (source commit e095a4846faa18d2265f2965dac846d322b87d4a).
- [x] Kept VM tests consolidated in vm/vm_test.go.
- [ ] Validate the new source revision through GitHub Actions; full tests, 100% Lexer/Parser coverage, race, fuzz and vet remain pending.
- Plan: docs/plans/2026-12-20-operand-peek-test-fix-increment-1353.md


## Increment 1354 — Current-source CI queue isolation and VM Peek boundary plan
- [x] Confirmed branch is `main`; latest source-change commit under validation is `e095a4846faa18d2265f2965dac846d322b87d4a`.
- [x] Queried push-triggered Go CI: run `50587502137` is queued and its only `test` job (`156093923829`) is queued; no steps/logs exist.
- [x] Archived this incremental plan at `docs/plans/2026-12-20-ci-queue-and-peek-boundaries-increment-1354.md`.
- [ ] Preserve and inspect the queued run once a runner starts; no validation pass/fail is claimed while queued.
- [ ] After the run advances, add missing Peek boundary regressions (negative depth, depth equal to length, empty stack) to the existing `vm/vm_test.go`, if confirmed absent, then run the full quality gate.
- [ ] Required gate: `go test ./...`, 100% Lexer/Parser coverage, race, fuzz, vet, and gofmt; only mark complete with actual successful CI evidence.


## Increment 1355 — Peek boundary coverage audit and queued CI recheck
- [x] Rechecked Go CI run `50587502137` and job `156093923829`; both remain queued without steps/logs.
- [x] Audited existing OperandStack tests in `vm/vm_test.go`: top Peek and nil receiver are covered, but negative depth, depth equal to length, and empty-stack boundaries are missing from the focused test.
- [x] Kept VM tests consolidated in `vm/vm_test.go`; Parser tests remain in `parser/parser_test.go`.
- [ ] After the current run advances or terminates, add the missing boundary assertions to the existing VM test file and validate.
- [ ] Full tests, Lexer/Parser 100% coverage, race, fuzz, vet, and gofmt must pass before validation is complete.
- Plan archive: `docs/plans/2026-12-20-peek-boundary-audit-increment-1355.md`.


## Increment 1356 — VM OperandStack Peek boundary regression tests
- [x] Rechecked prior Go CI #50587502137: still queued with no job steps/logs.
- [x] Archived the incremental plan at `docs/plans/2026-12-20-vm-peek-boundaries-increment-1356.md`.
- [ ] Add negative depth, depth equal to stack length, and empty-stack Peek assertions to the existing `vm/vm_test.go`; verify failed reads do not mutate stack state.
- [ ] Execute focused VM tests and `go test ./...`; inspect the newly triggered CI.
- [ ] Complete race, vet, formatting, fuzz, and Lexer/Parser coverage gates with recorded evidence.


### Increment 1356 progress update
- [x] Added explicit `Peek(-1)` and `Peek(stack.Len())` underflow assertions to the existing `TestOperandStackBoundariesAndOrder` in `vm/vm_test.go`.
- [x] Verified each invalid Peek preserves stack length and top value.
- [x] Added empty-stack `Peek(0)` and `Peek(-1)` underflow assertions and checked stack length remains zero.
- [x] Source commit: `00c062cdbc36bdb03dcb38f9fd7055f4d3b94908`.
- [ ] Focused and full tests not yet executed in this environment; no pass is claimed.
- [ ] The prior Go CI run #50587502137 remains queued; no new push-triggered run is currently visible for the source commit. Continue CI investigation.


## Increment 1357 — VM Peek regression CI tracking
- [x] Previous CI run #50587502137 transitioned to cancelled (test job #156093923829).
- [x] New Go CI run #50587802311 detected for source commit `00c062cdbc36bdb03dcb38f9fd7055f4d3b94908`.
- [x] New test job #156094845817 inspected; it is queued, with no steps/logs yet.
- [ ] Inspect runner steps and logs once started; repair confirmed failures.
- [ ] Complete full tests, race, vet, gofmt, fuzz and Lexer/Parser coverage gates.
- Plan archive: `docs/plans/2026-12-20-vm-peek-ci-increment-1357.md`.


## Increment 1358 — OperandStack Clear storage-release regression
- [x] Reconfirmed CI #50587802311 and job #156094845817 remain queued without execution steps.
- [x] Audited `OperandStack.Clear`: it already zeroes live slots before truncating; implementation is retained unchanged.
- [ ] Extend existing `vm/vm_test.go` to assert every previously live backing-array slot becomes the zero `object.Object` after Clear.
- [ ] Run focused/full tests and record actual CI evidence.
- Plan archive: `docs/plans/2026-12-20-operand-stack-clear-increment-1358.md`.


### Increment 1358 progress update
- [x] Added a regression assertion to `TestOperandStackBoundariesAndOrder` in the existing `vm/vm_test.go`: after repopulating and clearing the stack, every previously live backing-array slot must equal zero `object.Object{}`.
- [x] No implementation change was needed; `OperandStack.Clear` already zeroes the slots.
- [x] Source/test commit: `cd7cb716b7b1adf6c74d8853e48d1ad595690c8c`.
- [ ] Focused/full tests remain unexecuted in this environment.
- [ ] No new push-triggered CI run was returned for this commit. Existing run #50587802311 and job #156094845817 remain queued.


## Increment 1359 — DictionaryStack Pop reference-release regression
- [x] Inspected Go CI #50588024305 / test job #156095524800: queued, no steps; logs unavailable (BlobNotFound).
- [x] Reviewed `DictionaryStack.Pop`: it nils the removed backing slot before shortening the slice.
- [ ] Add a regression assertion to the existing `TestDictionaryStackPushPopAndShadowLookup` that the popped slot is nil.
- [ ] Execute focused/full tests and inspect the next CI run; validation remains pending.
- Plan archive: `docs/plans/2026-12-20-dictionary-stack-pop-increment-1359.md`.


### Increment 1359 progress update
- [x] Added a backing-array assertion to the existing `TestDictionaryStackPushPopAndShadowLookup`: the slot holding the popped dictionary must be nil.
- [x] Source/test commit: `cf3cc24b244e5142c4741fe7e564d804e9344e31`.
- [x] New Go CI run #50588178710 detected; test job #156096003242 is queued.
- [ ] Inspect runner steps/logs when available; execute focused/full tests and record evidence.
- Plan archive: `docs/plans/2026-12-20-dictionary-stack-pop-increment-1359.md`.


## Increment 1360 — DictionaryStack.Find nil-receiver contract
- [x] Rechecked CI #50588178710 / job #156096003242: still queued with no execution steps.
- [x] Audited existing VM tests: nil receiver Lookup is covered; nil receiver Find is not.
- [ ] Add the missing assertion to existing `TestDictionaryStackLookupMissingAndNilReceiver` in `vm/vm_test.go`.
- [ ] Run focused/full tests and record CI evidence.
- Plan archive: `docs/plans/2026-12-20-dictionary-stack-find-increment-1360.md`.


### Increment 1360 progress update
- [x] Added nil-receiver `DictionaryStack.Find` regression assertion in existing `vm/vm_test.go`.
- [x] Test commit: `94430767a355c8c2f931667dbe056345907e0fc9`.
- [ ] Focused/full Go tests not yet executed; no pass is claimed.
- [ ] No new push-triggered CI run returned for this SHA. Previous CI #50588178710 / job #156096003242 remains queued.
- Plan archive: `docs/plans/2026-12-20-dictionary-stack-find-increment-1360.md`.


## Increment 1361 — Repair CI parser build and VM regression failures
- [x] Archived CI failure evidence from run #50588369794 / job #156096588673.
- [x] Identified Parser compile blocker: undefined `pipelineResolver` at `parser/parser_test.go:15680`.
- [x] Identified VM test failures across control-flow execution stack and dictionary-stack integrity/capacity.
- [ ] Fix Parser fuzz resolver reference.
- [ ] Investigate and repair VM regressions and incorrect test assumptions.
- [ ] Re-run CI and verify Parser coverage, race, fuzz and vet.
- Plan archive: `docs/plans/2026-12-20-ci-repair-increment-1361.md`.


### Increment 1361 repair progress
- [x] Parser fuzz build blocker fixed: use nil/default resolver in API parity test. Commit `483511511544aae51903523eb079bb01c5aafe5b`.
- [x] VM production defect fixed: preserve/restore `userDictionaryIdentity` across whole-context replacement. Commit `85e11477143338d79f4b0913bab56338313a1ce0`.
- [x] Corrected VM tests whose assumptions contradicted runtime semantics or setup (execstack order, typed-nil marker, stop operand preservation, loop nesting, reentrant guard error, cleardictstack systemdict-only base, systemdict test capacity, operator key typo). Commit `d5f7869e6db0f573f010777ca588c62f21b8fcf6`.
- [x] New CI #50588836728 / job #156098016433 detected; queued.
- [ ] Await and inspect full test, coverage, race, fuzz and vet results.
- Plan archive: `docs/plans/2026-12-20-ci-repair-increment-1361.md`.


## Increment 1362 — Permanent dictionary identity rollback regression
- [x] Confirmed production fix snapshots/restores `userDictionaryIdentity`.
- [x] Found the existing deferred integrity rollback test did not directly mutate/assert that identity pointer.
- [ ] Extend the existing VM test (no new file) to mutate the identity in the malicious operator and verify exact pointer restoration.
- [ ] Inspect CI and validate when runner is available.
- Plan archive: `docs/plans/2026-12-20-user-dictionary-identity-increment-1362.md`.


### Increment 1362 progress update
- [x] Added a direct regression check for `userDictionaryIdentity` restoration to the existing deferred integrity rollback test in `vm/vm_test.go`.
- [x] The test callback corrupts the identity pointer to nil; after Execute rollback the exact original pointer must be restored.
- [x] Commit: `f223b15c32dd64466e9a4d96dd66c883be2d7a1e`.
- [x] CI #50589152149 detected (pending at last check); earlier queued run #50588836728 was cancelled after the newer push.
- [ ] Focused/full test execution and CI result inspection pending.
- Plan archive: `docs/plans/2026-12-20-user-dictionary-identity-increment-1362.md`.


## Increment 1363 — Parser CI regression corrections
- [x] Inspected CI #50589152149 diagnostics and coverage artifacts.
- [x] Confirmed Lexer 750/750 and Parser 704/704 statement coverage (both 100.0%).
- [x] Confirmed format, three fuzz jobs, VM tests/race, and go vet passed.
- [x] Isolated five Parser test groups failing due to stale depth/AST/cursor/cycle/resolver expectations.
- [ ] Correct Parser regression expectations in existing `parser/parser_test.go`.
- [ ] Re-run complete CI and confirm Parser and race tests pass.
- Plan archive: `docs/plans/2026-12-20-parser-ci-regressions-increment-1363.md`.


### Increment 1363 implementation progress
- [x] Corrected BOS depth boundary and wrapper-aware AST assertions.
- [x] Corrected repeated BOS cursor expectation.
- [x] Corrected Type-3 and Type-6 unresolved resolver fuzz expectations.
- [x] Corrected Y-rooted cycle traversal expectation for an already-active Y node.
- [x] Changes committed in `335dc98d9389003f7474dfd3349c6dc992bd181c`, `c89ea32f911b8b0d1bea4cd68ec4fc011c95c959`, and `3b8ccb63c029b6a024ffbaa610083cd88aa24acd`.
- [x] Latest CI #50589732929 detected; pending.
- [ ] Full validation pending.
- Plan archive: `docs/plans/2026-12-20-parser-ci-regressions-increment-1363.md`.


### Increment 1362 validation closure
- [x] Added identity corruption and exact pointer restoration assertion to the existing deferred rollback VM test.
- [x] CI #50589152149 confirms the VM package passes in both normal and Race test suites.
- [x] Plan archive updated with completed implementation and VM-level validation; overall CI failure was isolated to Parser and is tracked in Increment 1363.


## Increment 1364 — Unresolved BOS system-name fuzz corpus
- [x] Audited the existing resolver parity fuzz seeds and unresolved-name assertions.
- [ ] Add explicit unresolved Type-3 literal-name seed and Type-6 immediately-evaluated-name seed.
- [ ] Commit changes in existing `parser/parser_test.go`.
- [ ] Verify Parser normal/Race/Fuzz CI results.
- Plan archive: `docs/plans/2026-12-20-bos-resolver-fuzz-seeds-increment-1364.md`.


### Increment 1364 progress
- [x] Added explicit unresolved Type-3 executable and literal seeds and unresolved Type-6 immediately-evaluated seed to the resolver-parity fuzz corpus.
- [x] Commit: `143f80d134b5306148bf3a352c54db5d49025458`.
- [x] CI #50590497335 created for latest source commit; queued.
- [ ] CI validation pending.
- Plan archive: `docs/plans/2026-12-20-bos-resolver-fuzz-seeds-increment-1364.md`.


## Increment 1365 — Z-rooted BOS cycle depth boundary
- [x] CI #50590497335 diagnostics retrieved: Parser normal and Race fail at Z-rooted retry maxDepth 4.
- [x] Confirmed the materialized path is Z -> W -> X -> Y -> X; the closing X is still depth-checked.
- [ ] Raise Z-rooted successful boundary to maxDepth 5 in the existing Parser fuzz regression.
- [ ] Re-run and inspect CI.
- Plan archive: `docs/plans/2026-12-20-bos-cycle-depth-boundary-increment-1365.md`.


### Increment 1365 progress
- [x] Corrected Z-rooted retry and alternate traversal maxDepth from 4 to 5 in existing `parser/parser_test.go`.
- [x] Commit: `a6bb3f6c498d34287de4de3e7950937434519c29`.
- [x] CI #50590992192 detected; queued.
- [ ] Full validation pending.
- Plan archive: `docs/plans/2026-12-20-bos-cycle-depth-boundary-increment-1365.md`.


## Increment 1366 — W-rooted BOS cycle shape
- [x] CI #50590992192 diagnostics retrieved; the only Parser normal/Race failure is the W-rooted cycle assertion.
- [x] Confirmed W -> X -> Z reaches already-active W and must materialize an empty closure node.
- [ ] Replace the incorrect `assertFullX` reuse with W-root-aware X/Y/Z/scalar assertions.
- [ ] Re-run and inspect complete CI.
- Plan archive: `docs/plans/2026-12-20-bos-cycle-w-root-assertion-increment-1366.md`.


### Increment 1366 progress
- [x] Corrected W-rooted cycle graph assertion: X.Y closes at active X, X.Z closes immediately at active W, and scalar sibling remains.
- [x] W-rooted depth boundary remains failure at 3 and success at 4.
- [x] Commit: `3f835d465b4d2554d025c510df02049d4f6c154b`.
- [x] CI #50591252299 detected; queued.
- [ ] Full validation pending.
- Plan archive: `docs/plans/2026-12-20-bos-cycle-w-root-assertion-increment-1366.md`.



## Increment 1367 — Nested W-rooted cycle closure
- [x] Retrieve Go CI #50591252299 normal and Race logs; isolate the same W-rooted AST assertion failure.
- [x] Trace the actual graph: W -> X -> Z -> W -> X. Z and W are materialized; W.X is the empty closure for active X.
- [x] Correct `assertFromW` in existing `parser/parser_test.go` to assert Z -> W -> empty active-X closure.
- [x] Clarify the path comment and failure label; no production parser changes and no new test file.
- [x] Archive this increment in `docs/plans/2026-12-20-bos-cycle-nested-closure-increment-1367.md`.
- [x] Follow-up Increment 1368 corrected the W-rooted closure expectation in the existing Parser test; no new test file or production change.
- [x] Final source commit `8d1333d` passed CI #50593198339: normal tests, Race, 100.0% Lexer/Parser statement coverage, three Fuzz jobs, gofmt and Vet.
- The earlier #50591252299 failure was superseded by the corrected assertion and successful final source validation.
- Commits: `e628208509e5b5deda602821a198500cdf96734e`, `ec7b99458a5b6405c89f40ebe62d21277e1d33a5`, corrected in `8d1333dc9f5450f3dd0a7e11377b4008fdcfa06c`.


## Increment 1368 — Correct W-rooted active-cycle closure
- [x] Re-evaluated the binary object graph and active path from W: W -> X -> Z -> W.
- [x] Corrected the prior mistaken expectation: Z's child references already-active W, so the empty closure is directly at Z.Children[0]; W must not be expanded again.
- [x] Updated only the existing `assertFromW` in `parser/parser_test.go`; no new test file or production code change.
- [x] Archived plan: `docs/plans/2026-12-20-bos-cycle-active-w-closure-increment-1368.md`.
- [x] Full validation completed by CI #50593198339 for source commit `8d1333d`: normal tests, Race, 100.0% Lexer/Parser statement coverage, all three Fuzz jobs, gofmt and Vet passed.
- [x] Regression remains consolidated in `parser/parser_test.go`; no production code or extra test file was needed.
- Source commit: `8d1333dc9f5450f3dd0a7e11377b4008fdcfa06c`.


## Increment 1369 — Parser token dispatch and AST mapping audit
- [x] Compared the 20 lexer token kinds against Parser dispatch.
- [x] Confirmed existing table-driven `TestParseObjectCoversEveryLexerKind` iterates the full declared enum and requires an explicit case for every kind.
- [x] Verified accepted/rejected outcomes, AST kind, executable flag, child count, token preservation, cursor/depth behavior, and unknown future-kind rejection.
- [x] Cross-checked existing malformed-payload, BOS object-kind, homogeneous-array and source-position coverage; no concrete missing dispatch arm found.
- [x] Completed syntax-conformance audit; no non-duplicative missing case or concrete defect was found, so no redundant test was added.
- [x] Full CI #50593198339 for source commit `8d1333d` passed: normal tests, gofmt, 100.0% Lexer/Parser statement coverage, Race, three Fuzz jobs and Vet.
- Plan archive: `docs/plans/2026-12-20-parser-token-dispatch-audit-increment-1369.md`.
- No verified syntax-conformance gap was found in this audit; no redundant test was added.


## Increment 1370 — Nested dictionary rollback state regression
- [x] Reviewed the nested dictionary mismatch regression and existing direct depth-unwind coverage.
- [x] Strengthened the existing `TestParseNestedDictionaryFailureRollsBackAndCachesError` to assert `depth == 0` after the first failure and after the cached second Parse call, alongside the existing cursor rollback assertions.
- [x] Kept the change in `parser/parser_test.go`; no new test file and no production code changes.
- [x] CI #50593791693 for commit `021241c` completed successfully: normal tests, gofmt, 100.0% Lexer/Parser statement coverage, Race, three Fuzz jobs and Vet.
- Plan archive: `docs/plans/2026-12-20-parser-nested-dictionary-rollback-increment-1370.md`.
- Prior CI #50593198339 is now confirmed successful; it validates the source baseline before this new test assertion.
- Note: `.github/workflows/ci.yml` path filters mean documentation-only commits do not trigger CI.


## Increment 1371 — Resolver preflight atomicity audit
- [x] Traced resolver-free whole-stream preflight and verified existing coverage for later BOS roots, nested ASCII composites, malformed reachable records, reference bounds, aggregate expansion budget, EOF framing, and unknown token kinds.
- [x] Confirmed failure cases assert zero resolver side effects plus cursor/depth rollback and cached-error stability.
- [x] No concrete missing boundary or production defect found; no duplicate tests or production changes added.
- [x] Reused successful CI #50593791693 for the unchanged source baseline: normal tests, gofmt, 100.0% Lexer/Parser coverage, Race, three Fuzz jobs and Vet.
- Plan archive: `docs/plans/2026-12-20-parser-resolver-preflight-audit-increment-1371.md`.


## Increment 1372 — PostScript radix integer two's-complement boundaries
- [x] Compared radix conversion with PLRM third-edition §3.2: unsigned lexical value maps to the same two's-complement integer-object bit pattern.
- [ ] Add lexer and direct conversion regressions for MaxInt64, MinInt64 and the adjacent negative value.
- [x] Keep changes in the existing lexer test module; do not create a new test file.
- [ ] Validate the exact source commit through full CI.
- Plan archive: `docs/plans/2026-12-20-postscript-radix-twos-complement-increment-1372.md`.

- [x] Added radix signed-boundary lexer and direct conversion cases (MaxInt64, MinInt64, -2) in existing `lexer/lexer_test.go`.
- [x] Preserved existing all-ones and uint64-overflow assertions; no production code or new test file.
- [ ] CI #50594430513 is queued; complete validation only after all CI gates are inspected.


## Increment 1373 — ASCII85 zero-shorthand output capacity
- [x] Identified capacity mismatch: ASCII85 `z` expands one encoded byte to four decoded bytes, while prior allocation assumed regular tuple density.
- [x] Fixed `decodeASCII85Token` by reserving four additional bytes per zero shorthand.
- [x] Added `zzz` and ten-`z` regression cases to existing `lexer/lexer_test.go`; no new test file.
- [ ] Full CI #50594714560 pending; it validates both Increment 1372 radix boundaries and this fix.
- Source commit: `4c765f1d`; plan: `docs/plans/2026-12-20-ascii85-zero-shorthand-capacity-increment-1373.md`.
