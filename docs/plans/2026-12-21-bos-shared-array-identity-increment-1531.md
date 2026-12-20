# Increment 1531 — BOS shared-array identity through object conversion and VM

- Branch: `main`
- Status: **COMPLETED — HOSTED CI PASSED**
- Goal: establish whether repeated references to the same BOS array record preserve PostScript composite identity through `ParseSource → object.Convert → vm.Interpreter.Execute`.

## Evidence and motivation

- Existing parser regressions explicitly verify that shared BOS array references are expanded into independent AST child values; the original `BinaryArrayReference` is retained only for cycle-closing leaves.
- `object.Object` has an `Identity` field, but conversion currently assigns it to procedure nodes; the treatment of BOS array-reference identity therefore needs an end-to-end semantic test before any implementation decision.
- PostScript composite identity is observable through `eq`; this increment will use only supported VM operators and the existing public pipeline to check whether two references to one BOS array compare equal.
- This is a synthetic, minimal regression fixture, not a claim of externally sourced BOS corpus content.

## Scope

1. Add a focused regression to the existing `vm/vm_test.go`; do not create a new test file.
2. Construct a BOS with two top-level references to the same subsidiary array record, using an explicit helper for record offsets and lengths.
3. Exercise `parser.ParseSource`, `object.Convert`, and VM execution; compare the two resulting array references with `eq`.
4. Add a control case where two distinct array records have equal contents and must remain distinct under `eq`.
5. If the test exposes a semantic defect, implement the smallest identity-preserving conversion/runtime change and add focused assertions in the same existing test file. Avoid unrelated refactors.
6. Update the plan, development status, and log incrementally; mark each item complete only after evidence.

## Acceptance criteria

- [x] Shared BOS array references compare equal at runtime.
- [ ] Distinct BOS array records with equal contents compare unequal.
- [x] Test remains grouped in `vm/vm_test.go`; no new test file.
- [x] `gofmt`, `go test ./...`, 100% Lexer/Parser statement coverage gates, Race, all three Fuzz targets, and Vet pass in hosted CI.
- [x] Final main SHA and CI run recorded in this plan and development records.

## Guardrails

- Work directly on `main`; do not create or switch branches.
- Do not change parser behavior solely to make AST nodes pointer-identical; preserve existing bounded materialization guarantees.
- Do not infer successful identity preservation from AST equality; assert runtime PostScript `eq` semantics.
- No production change unless the regression demonstrates a concrete defect.
- Continue monitoring CI and fix failures before marking this increment complete.

## Implementation checkpoint — 2026-12-21

- Added `TestInterpreterPreservesBOSSharedArrayIdentity` to the existing `vm/vm_test.go`.
- The test exercises the public `parser.ParseSource → object.Convert → vm.Interpreter.Execute` pipeline and PostScript `eq`.
- Cases: two BOS references to the same array record must compare true; two separate array records with identical contents must compare false.
- The test exposed an identity loss: parser AST expansion preserves the BOS reference offset in each array token, but object conversion previously converted each expanded node into an independent inline array, and VM normalization then materialized distinct runtime references.
- Updated `object.Convert` to keep a sequence-scoped map keyed by BOS sequence identity plus referenced offset/length. It publishes placeholder arrays before child conversion so recursive references close onto the same runtime array. Ordinary ASCII arrays and procedures retain existing behavior.
- No new test file. Hosted CI pending.
- Implementation commits: `af54f3cee8cd1b2ab3d3348f87617fb70aba537f` (conversion) and `3fbfbba4d8d6b3ebac3c1b2220431c5f164c2363` (VM regression).

## Final verification — 2026-12-21

- Final verified source SHA: `d013f000f1eae0a846572142ddad639a411234fc`.
- GitHub Actions run [#3856](https://github.com/jilieryuyi/go-PostScript/actions/runs/50685718170) completed with **success** on that exact SHA.
- Successful gates: gofmt, `go test ./...`, Lexer/Parser 100% statement coverage, Race, Fuzz Lexer Grammar, Fuzz Parser Source Grammar, Fuzz Parser Arbitrary Token Streams, `go vet`, and diagnostic artifact upload.
- Increment 1531 acceptance criteria: **all completed**.
