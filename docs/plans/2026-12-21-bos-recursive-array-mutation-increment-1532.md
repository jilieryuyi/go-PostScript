# Increment 1532 — BOS recursive and shared-array mutation semantics

- Branch: `main`
- Status: **COMPLETED — HOSTED CI PASSED**
- Goal: verify that the BOS array identity preserved by increment 1531 remains correct for recursive graphs and observable mutation, not only `eq`.

## Scope

1. Add tests to existing `vm/vm_test.go`; do not create a new test file.
2. Verify a self-referential BOS array returns itself through `0 get`, and that PostScript `eq` observes the same runtime object.
3. Verify two references to one BOS array share mutations: write through one alias and read the updated value through the other.
4. Keep a distinct-array control proving mutation through one object does not change another equal-content array.
5. Exercise the public `parser.ParseSource → object.Convert → vm.Interpreter.Execute` pipeline and standard PostScript operators.
6. Change production code only if one of these tests exposes a concrete defect.

## Acceptance criteria

- [x] Self-referential BOS array identity is preserved through conversion and VM `get`.
- [x] Shared BOS aliases observe the same mutation.
- [x] Distinct equal-content BOS arrays remain independently mutable.
- [x] Tests remain grouped in existing `vm/vm_test.go`; no new test file.
- [x] `gofmt`, `go test ./...`, Lexer/Parser 100% statement coverage gates, Race, all three Fuzz targets, and Vet pass in hosted CI.
- [x] Final main SHA and CI run recorded in this plan and development records.

## Guardrails

- Work directly on `main`; do not create or switch branches.
- Preserve the bounded parser materialization behavior and conversion depth limit.
- Test observable PostScript behavior rather than relying only on internal pointer inspection.
- No production changes without a failing regression.
- Monitor CI and repair failures before marking the increment complete.

## Implementation checkpoint — 2026-12-21

- Added `TestInterpreterPreservesBOSRecursiveAndSharedArrayMutation` to existing `vm/vm_test.go`.
- The self-reference case builds a BOS array whose only element points back to the same array record, then evaluates `dup 0 get eq`; expected result is true.
- The alias mutation case creates two top-level references to one array target, mutates the first via `exch 0 99 put`, and reads through the second; expected value is 99.
- A distinct-target control uses equal initial contents and expects the second array to retain 42 after mutating the first.
- Tests exercise `ParseSource → object.Convert → Interpreter.Execute`. No production changes in this increment; it validates the identity-preserving conversion introduced in increment 1531.
- No new test file. Hosted CI pending.
- Test commit: `dcdbe5d11f9e8348e765f101023adebd6c6f4b22`.

## CI failure diagnosis and repair — 2026-12-21

- CI #3869 exposed a conversion bug in the self-reference case: the parser intentionally emits a cycle-closing array-reference leaf without materialized children, but conversion checked `reference.Length == len(node.Children)` before checking whether the target array was already cached.
- Fixed the ordering: validate nonnegative reference fields, reuse an existing cached array immediately (allowing the parser's bounded cycle-closing leaf), and validate child count only when materializing a new target.
- Updated the test helpers to receive the active `*testing.T`, so `Fatalf` reports against the correct subtest rather than its parent.
- Fix commits: `9e080a10f3ef50e50a75fa518b9d4031ea6e7592` and `96aafb9585a3e1f67d37c1c94f84a5a6fd0910ee`.
- New hosted CI run pending; do not mark complete until it passes all gates.

## Final verification — 2026-12-21

- Verified source SHA: `95a46f83250f0f82a3323e264c98adfc028e997b`.
- GitHub Actions run [#3875](https://github.com/jilieryuyi/go-PostScript/actions/runs/50686675397) completed with **success** on that exact SHA.
- Successful gates: gofmt, `go test ./...`, Lexer/Parser 100% statement coverage, Race, all three Fuzz targets, `go vet`, and diagnostic artifact upload.
- CI #3869 initially caught the cycle-closing child-count validation ordering bug; fixed in `9e080a10f3ef50e50a75fa518b9d4031ea6e7592`. The corrected subtest helper and final code were verified by #3875.
- Increment 1532 acceptance criteria: **all completed**.
