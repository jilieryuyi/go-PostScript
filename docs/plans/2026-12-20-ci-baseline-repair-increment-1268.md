# Increment 1268 — restore the CI baseline across Lexer, Object, Parser, and VM

Date: 2026-12-20
Branch: `main`
Status: triage complete; package-level repairs pending.

## Objective
Restore a trustworthy green test baseline before adding Increment 1267's new streaming interpreter API. CI #3399 exposed 110 top-level failing tests across four packages. Do not hide failures by weakening assertions without a documented semantic/API justification.

## CI evidence
- Run: `50565821426` (#3399), source head `f28b6721d5f4cdd0986a559992c57ae2050fe940`.
- Go formatting: passed.
- Main `go test ./...`: failed.
- Top-level failures: Lexer 15, Object 24, Parser 31, VM 40.
- Race test: failed on the same assertion failures; zero `WARNING: DATA RACE` reports. Treat as failing tests, not a detected data race.
- Lexer and Parser coverage reports collected; 100% statement coverage enforcement passed.
- Lexer grammar fuzz, Parser source fuzz, arbitrary-token parser fuzz, and `go vet` passed.
- Artifacts inspected: `go-ci-diagnostics` (ID `17341700130`) and `parser-coverage-reports` (ID `17340888036`).

## Failure clusters

### Lexer — 15 failing top-level tests
- BOS object-record boundary error precedence and diagnostic contract.
- Character-data / array-reference range validation boundaries.
- Normal/extended declared-size truncation and cursor preservation.
- CRLF accounting when opaque BOS payload ends between CR and LF.
- Four byte-order/token variants must remain behaviorally equivalent.

### Object — 24 failing top-level tests
- Shallow-copy and nested composite alias behavior.
- Access permission transition lattice and readable/executable snapshots.
- Dictionary numeric key identity and deletion semantics.
- Dictionary CopyFrom with cycles, shared references, capacity, and backing-storage aliases.
- Composite/string snapshots, empty views, and view capacity preservation.

### Parser — 31 failing top-level tests
- BOS nested/shared/cyclic object graph materialization and rollback.
- Resolver side-effect ordering and stable token-snapshot cloning.
- CRLF source positions propagated through BOS.
- Source metadata/error precedence and finite IEEE-754 real conversion.
- Fuzz parity and declared-root/reference-tail isolation.

### VM — 40 failing top-level tests
- stop/loop/repeat marker cleanup and execution-budget rollback.
- dictionary stack scope restoration, aliases, and operator integration.
- transactional rollback after operator errors/panics and context/stack replacement.
- object access restrictions and executable-array expansion limits.
- stack atomicity and interpreter reuse after failure.

## Plan and status
- [x] Retrieve full CI #3399 diagnostic artifact and inspect per-package test failures.
- [x] Confirm formatting repair is effective.
- [x] Confirm 100% Lexer/Parser statement coverage enforcement passed.
- [x] Confirm fuzz and vet steps passed.
- [x] Confirm race failure contains no `WARNING: DATA RACE` report and duplicates ordinary test assertion failures.
- [x] Count and group the 110 top-level failing tests.
- [ ] Fix Lexer BOS boundary/error precedence and CRLF accounting; keep tests in `lexer/lexer_test.go`.
- [ ] Fix Object composite alias/access/dictionary invariants; keep tests in existing `object/object_test.go` / `object/dictionary_test.go`.
- [ ] Fix Parser BOS graph materialization, source positions, and resolver preflight; keep tests in `parser/parser_test.go`.
- [ ] Fix VM control-scope cleanup, transaction rollback, and execution limits; keep tests in `vm/vm_test.go`.
- [ ] Re-run package-level tests after each coherent repair batch through GitHub Actions.
- [ ] Run full `go test ./...`, race, fuzz, vet, and coverage gates; require all relevant checks green.
- [ ] Resume Increment 1267 streaming source execution only after baseline is green.

## Repair policy
- Do not change a test's expected semantics just to silence a failure. Validate the intended behavior against PLRM or the package's documented API first.
- If an existing test conflicts with PLRM, record the citation/rationale and correct the test rather than changing correct production behavior.
- If production code violates a documented contract, fix production code and preserve/add a focused regression.
- No new test files unless the existing module test file becomes genuinely unmaintainable; prefer grouping by module as requested.
- The current environment cannot run Go locally; use CI as the execution authority and report each result precisely.

## Blockers
- No CI-green baseline is available yet.
- Increment 1267's new source-execution feature is gated until this increment closes the existing failures.


## First source repair — Lexer declared-size truncation diagnostic
- [x] Updated `lexer/binary.go`: normal and extended BOS headers now report the same declared-sequence-size diagnostic when the declared payload is truncated.
- [x] Commit: `fb1ddba1de4ac98fcfe567bbf838f03ab236d82b`.
- [x] New CI #3400 run `50566370207` was created for this Go-source change; it is queued at the last check. No test result is claimed.


## Second source/test repair — composite alias regression setup
- [x] Corrected `TestArrayFromRepeatedShallowCopiesPreserveNestedAliases`: the test claimed to force reallocation but appended only two objects to a slice with length 2 and capacity 4, so no reallocation occurred. Append three objects to exceed capacity and actually test detachment.
- [x] Commit: `7a7de64d5687cdee397c4d092dd3331b6b25583d`.
- [x] CI #3400 run `50566370207` was cancelled by the next push because workflow concurrency uses `cancel-in-progress: true`.
- [ ] CI #3401 run `50566448031` is pending for the combined Lexer and Object test changes.


## Test-quality audit findings (not yet changed)
- `TestDictionaryCopyFromAllowsReadOnlySource` expects the first key value `"get"` although the test inserts `"shared"`; likely an assertion typo.
- `TestCompositeValueSnapshotsAreDetachedFromSourceAndViews` mutates its own snapshot byte to `'X'` and later expects the snapshot to revert to `"bc"`; this contradicts detached snapshot semantics.
- `TestDictionaryDeleteRetainsExternalCompositeReferences` creates a nested dictionary with capacity 1, fills it, then attempts a second insertion; the fixture does not leave room for the operation under the documented fixed-capacity API.
- `TestDictionaryCopyFromMutuallyReferencingSourceAndDestination` inserts a third destination key after constructing/copying two entries into a capacity-2 dictionary.
- `TestParseBOSIEEE754FiniteRealSourceToAST` expects negative finite values to have a false sign bit; this contradicts IEEE-754 sign preservation.
- These are test expectation/fixture defects, not grounds to weaken production behavior. Correct only after checking the complete surrounding contract; keep source changes isolated from test-only corrections.
- Access-mode expectations around `ReadOnly` versus executable snapshots also need PLRM verification before changing either implementation or tests.


## CI #3401 interim result
- [x] Formatting check passed.
- [x] Main `go test ./...` step completed with failure (the run is still executing remaining diagnostic/coverage/race/fuzz/vet jobs).
- [x] Lexer and Parser coverage collection completed; 100% statement coverage enforcement passed.
- [ ] Race, fuzz, vet, and diagnostic artifact upload remain pending at the latest observation.
- [ ] Do not treat CI #3401 as complete or green.

## Confirmed test fixture/assertion corrections queued
- `TestDictionaryCopyFromAllowsReadOnlySource`: first expected key must be `shared`, matching the inserted key; current `get` is a literal mismatch.
- `TestCompositeValueSnapshotsAreDetachedFromSourceAndViews`: after explicitly assigning `viewSnapshot[0] = 'X'`, its detached bytes must remain `Xc` even after the underlying view is mutated. The source view should remain `bc` before the subsequent view write.
- `TestDictionaryDeleteRetainsExternalCompositeReferences`: nested dictionary capacity must be 2 because the test inserts the original key and then `after_delete`.
- `TestDictionaryCopyFromMutuallyReferencingSourceAndDestination`: destination capacity must be 3 because after the copy it contains two entries and the test inserts a third `state` key.
- `TestParseBOSIEEE754FiniteRealSourceToAST`: signbit expectation must compare against `pattern.bits >> 31`, not only negative zero; exact bitwise equality already requires negative finite values to preserve their sign.
- These are precise test-fixture/assertion repairs; no production semantics should be changed to accommodate them.


## CI #3401 completed diagnosis
- [x] Run `50566448031` (#3401) completed with conclusion `failure`.
- [x] Formatting, 100% Lexer/Parser statement coverage, all three fuzz steps, and `go vet` passed.
- [ ] `go test ./...` and Race failed with 104 top-level failing tests; race log contains no explicit `WARNING: DATA RACE` marker.
- [x] Diagnostic artifact `17341029711` and coverage artifact `17341730866` downloaded and inspected.

## Additional confirmed test-fixture and semantic-contract repairs
- [x] ReadOnly retains execute permission (PostScript readonly removes write access; it does not remove execute access). Corrected permission matrices, snapshot lifecycle, nested empty views, and CopyFrom access expectations.
- [x] Corrected pre-existing view tests: views must be created while their source is readable, then independently restricted to ExecuteOnly.
- [x] Corrected shared-storage expectations: a view over root slice [1,4) observes root writes at index 1 as its first byte; a [2,4) view over `uvwxyz` remains `Xx` after root index 2 becomes X.
- [x] Corrected a nested header growth test: append two values to an outer slice with capacity two to force reallocation.
- [x] Corrected a shared mutation assertion to expect the Dictionary object actually inserted into the parent array.
- [x] Corrected view snapshot expectation after direct snapshot mutation (`Xc`), dictionary key expectation (`shared`), fixed dictionary fixture capacities, and IEEE-754 sign-bit assertion.
- [x] Corrected VM execution stack batch overflow setup to exceed available capacity and marked the nested array executable in the nested-expansion overflow case.
- [ ] Verify these test-only repairs in CI #3405; no passing result claimed yet.


## CI #3405 completed diagnosis
- [x] Run `50567126773` (#3405) completed with conclusion `failure`.
- [x] Go formatting passed.
- [x] Lexer and Parser coverage collection plus the 100% statement-coverage gate passed.
- [x] Lexer fuzz, Parser source fuzz, arbitrary-token fuzz, and `go vet` passed.
- [ ] `go test ./...` and Race failed; diagnostics contain 84 top-level failing tests and zero explicit `WARNING: DATA RACE` markers.
- [x] Diagnostic artifact `17341494035` downloaded and inspected.
- [ ] Remaining failures span Lexer BOS validation/CRLF, Object dictionary/composite behavior, Parser BOS graph/materialization, and VM control/rollback behavior.

## Increment 1268 — BOS header source-position repair
- [x] Identified the CRLF offset: BOS normal-header total-size byte `0x0d` was being processed by line-aware opaque-payload accounting as if it were a physical CR. The token payload's trailing CRLF then appeared to advance two lines.
- [x] Changed only BOS header cursor accounting: header bytes advance byte offset/column without interpreting binary field values as CR/LF. Payload accounting remains unchanged.
- [x] Commits: `79f188c956bdd0ecf71d1f2780dd19c891b224ff` (initial helper form), `6539998528ee1c11276847193313c61092086531` (inline hot-path form to avoid introducing untested Lexer statements).
- [x] CI #3406 run `50567589711` was cancelled by the immediate follow-up refactor; current CI #3407 run `50567619535` targets `6539998` and is queued.
- [ ] Confirm CRLF regression tests and full Lexer coverage gate in CI #3407; no pass claimed yet.


## Follow-up audit from CI #3405 — confirmed semantic test defects
- [x] `TestDictionaryAccessPermissionMatrixAndMonotonicity`: ReadOnly → ExecuteOnly is a valid further restriction in the current access lattice (read removed; execute retained); test currently incorrectly expects rejection.
- [x] `TestEmptyCompositeSnapshotSemantics`: ReadOnly arrays/strings retain execute permission, so `ExecutableValues` / `ExecutableBytes` should succeed; only NoAccess should reject execution snapshots.
- [x] `TestDictionaryIntegerAndRealKeysShareExactNumericIdentity`: integer 10 and real 10.0 compare numerically equal; a second Put replaces the existing value rather than increasing Len.
- [x] `TestDictionaryDeleteNumericAliasesPreservesCapacityAndBackingStorage`: deleting a real key numerically equal to an existing integer key must find/delete that entry; the test incorrectly labels it absent.
- [x] `TestDictionaryCopyFromPreservesCyclicReferenceGraph`: CopyFrom preserves existing source graph reference identity; destination additions are not retroactively inserted into the original source through a peer's back-reference. The final assertion conflicts with the preceding identity assertions.
- [x] `TestDictionaryIndirectCycleAcrossThreeNodes`: the first dictionary is created with capacity 1 but later receives both the cycle edge and a state key; capacity must be 2.
- [ ] Apply these test-only corrections in the next grouped Object batch after CI #3407 completes; no production semantics should be changed for these assertions.


## CI #3407 completed and CRLF staged-header follow-up
- [x] Run `50567619535` (#3407) completed with conclusion `failure`.
- [x] Formatting, 100% Lexer/Parser statement coverage, all three fuzz stages, and `go vet` passed.
- [ ] Standard tests and Race failed with 85 top-level failures; no explicit `WARNING: DATA RACE` marker.
- [x] Previous CRLF boundary regressions passed after the first BOS header-accounting change.
- [x] A new extended-header regression exposed the second half of the contract: a real CRLF pair may straddle the staged 3-byte and 4-byte header reads, while an isolated size byte 0x0d must remain binary metadata.
- [x] Follow-up commit `eeea23fd9d5d7aeb56b833e9bc34128cffc2e82e` now counts only actual CRLF pairs in BOS headers, preserves split-pair state, and leaves isolated CR/LF-valued header bytes as data.
- [ ] CI #3408 run `50567842601` is queued for `eeea23f`; confirm old and extended-header CRLF tests and 100% Lexer coverage.


## CI #3407 deeper failure-log audit — next grouped repair queue
- [x] Extracted and reviewed go-test.log and race-test.log from artifact 17341802790; both contain the same failing test set, with no explicit race-detector warning.
- [x] Lexer failures include inconsistent expected diagnostic precedence/wording for malformed BOS record ranges, plus an extended-header CRLF fixture whose expected line accounting contradicts the intended rule: binary CR/LF-valued fields are data unless they form an actual CRLF pair. Current lexer implementation deliberately treats staged isolated CR and LF bytes as binary metadata; revise the fixture to represent an actual CRLF pair across the header boundary, rather than expecting isolated binary values to advance line count.
- [x] Confirmed Object test fixes to batch: allow ReadOnly→ExecuteOnly restriction; mark integer/real equal numeric fixtures; fix CopyFrom cycle assertion to test retained peer/source identity without assuming later destination writes are copied into source; increase first dictionary capacity in three-node cycle; replace absent aliases with genuinely distinct numeric values; ReadOnly empty composite execution snapshots succeed.
- [ ] Audit BOS diagnostic precedence against decoder validation order and Adobe BOS framing before changing production code or expected error strings.
- [ ] Parser: inspect shared-cycle sibling expansion and procedure child order; do not weaken cycle-path tracking.
- [ ] VM: prioritize control-scope marker cleanup, round tie semantics, stopped/loop step-budget accounting, and dictionary-key normalization for String objects.
- [ ] VM execution-integrity failures: inspect transaction guard and error precedence together; preserve original operator/panic errors while restoring context, but report integrity violations when they are the only failure.
- [ ] CI #3408 remains queued against eeea23f; wait for completion before source commits to avoid cancel-in-progress.


## CI #3408 early coverage diagnosis
- [x] Coverage artifact `17342172292` downloaded while the run was still executing.
- [x] Parser remains at 100% statement coverage.
- [ ] Lexer has one uncovered block: `lexer/binary.go` pending-CR continuation branch where a pending CR is followed by a non-LF byte.
- [x] The pending-CR state is only established when the next source byte is already LF; under the Lexer’s immutable-input execution model, the non-LF branch is unreachable. Remove the redundant conditional branch while preserving CRLF split handling, rather than adding artificial test-only mutation.
- [ ] CI #3408 Race/Fuzz/vet stages are still running; wait for final run result before next source push.


## CI #3408 completed and grouped repair
- [x] Run `50567842601` (#3408) completed with failure.
- [x] Formatting passed; Parser coverage passed; Lexer coverage gate failed due one unreachable pending-CR/non-LF branch; all fuzz stages and vet passed.
- [x] Standard tests and Race failed with 84 top-level failures; no explicit `WARNING: DATA RACE` marker.
- [x] Confirmed the extended BOS CRLF split-boundary regression no longer appears in the Lexer failures.
- [x] Simplified the pending-CR continuation branch: state is only established when the next source byte is LF, so consume it directly without an unreachable conditional.
- [x] Applied one grouped Object test correction: ReadOnly→ExecuteOnly is a valid restriction; equal integer/real numeric fixtures are marked equal; CopyFrom cycle test now checks destination-only mutation without assuming it propagates to source; first three-node dictionary capacity raised to 2; absent numeric aliases use distinct values; ReadOnly executable snapshots are accepted.
- [x] Source commit: `1507144762dfcd05977d368d125991c5021d00f1`.
- [ ] CI #3409 run `50568382389` queued; validate 100% Lexer/Parser coverage and grouped Object fixes.


## Parser failure triage from CI #3408
- [x] Shared BOS array cycles terminate at a repeated record index; the failing AST shows the cycle-closing array node with no children, which is the intended finite closure. Verify whether the assertion expects an extra level before changing traversal.
- [x] BOS tokens inside procedures/dictionaries materialize as one executable top-level sequence array whose children are declared top-level records; several failing assertions appear to skip this wrapper level. Inspect each fixture's top-level count and record types before changing AST shape.
- [x] Mixed-newline position failures include binary header CR/LF-valued bytes. Expected coordinates must distinguish binary header metadata from physical CRLF payload/source bytes.
- [x] Composite-prefix tests use byte 0x01 as an “illegal” token, but Lexer currently tokenizes it as a Name; replace with a genuinely invalid lexical input only after confirming scanner contract.
- [ ] Resolver parity fuzz tests compare cloned BOS graph payload pointers; adjust parity assertion to compare AST semantics while retaining identity assertions inside each individual parse.
- [ ] BOS metadata precedence and negative array-reference/length mismatch need spec-aligned validation-order review.
- [ ] Remaining Parser issues: depth accounting across shared roots, resolver side-effect preflight, token-snapshot aliasing/capacity-tail mutation, and cycle retry budget rollback.


## CI #3409 correction and retry
- [x] CI #3409 failed before test execution because the pending-CR simplification left an extra closing brace in `lexer/binary.go`; diagnostic artifact `17342690498` confirms syntax error at line 310 and explains skipped tests/fuzz/vet.
- [x] Corrected the block structure and retained the intended invariant: pendingCR means the next source byte is LF, so it is consumed once without a redundant byte test.
- [x] Corrected the numeric alias test's length expectation: when integer and real keys are equal, the second Put replaces the value and dictionary length remains 1.
- [x] Follow-up commit `942024f2abacff19fa38058d1c7ec64c52987f29`.
- [ ] CI #3410 validates syntax, formatting, Lexer/Parser coverage, and the actual Object/Parser/VM test set.


## VM production-fix candidates confirmed by source inspection
- [x] `round` implementation currently uses `fraction < -0.5`; exact negative half ties therefore round toward zero, contradicting the existing test expectation and PostScript round semantics. Change to `fraction <= -0.5` and retain toward-greater behavior for positive half ties.
- [x] `Execute.executeOperator` returns configuration/integrity errors before considering an operator's own returned error. This masks the original operator failure when a callback both mutates context and returns an error; defer integrity error selection until after preserving the wrapped callback error, while still reporting integrity errors when callback returned nil.
- [x] `operatorWhere` currently passes a String object with `*object.String` payload directly to DictionaryStack.Find; the dictionary layer rejects that representation. Normalize String key payload to byte/text form before lookup, without changing the caller's operand object.
- [ ] Confirm control-scope failures (stop/stopped, loop/repeat, marker cleanup and budget accounting) with CI #3410 logs before changing marker algorithm.
- [ ] Confirm parser BOS AST wrapper/cycle failures and lexer diagnostic precedence from CI #3410 before source changes.
