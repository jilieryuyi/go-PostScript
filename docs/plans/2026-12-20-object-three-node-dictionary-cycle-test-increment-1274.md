# Increment 1274 — Object three-node dictionary cycle regression

Date: 2026-12-20
Branch: `main`

## Evidence
- CI #3421 race/full-suite log reports `TestDictionaryIndirectCycleAcrossThreeNodes` failing at `object/object_test.go:4065`.
- The test creates three distinct dictionaries in a cycle: first -> second -> third -> first.
- It then inserts `stateKey=true` into `firstRef` (which the same test already proved is the `first` dictionary), but reads `stateKey` from `third`, where an earlier `false` value was inserted. Distinct dictionaries must not implicitly share entries merely because they reference each other.
- The intended cycle visibility check should traverse the third-to-first edge and read the state from the reached first dictionary. This is a test assertion/fixture correction, not a production semantic change.

## Tasks
- [x] Archive this plan before test changes.
- [x] Confirm the existing test already follows first -> second -> third -> first and verifies pointer identity at each edge.
- [x] Change the final lookup from `third.Get(stateKey)` to `firstRef.Get(stateKey)`; `firstRef` is the dictionary reached through the third-to-first edge.
- [x] Assert the reached first dictionary contains the updated `true` value.
- [ ] Keep the regression in existing `object/object_test.go`; do not create a new test file.
- [ ] Run focused Object tests and full CI, including Race, coverage, Fuzz, and Vet (triggered by this source commit).
- [ ] Record exact CI results; do not mark complete on a queued run.

## Dependency
- CI #3422 (run `50571221778`, commit `df2e175`) remained queued. Development proceeded to avoid indefinite blockage; the new source commit supersedes that queued run. Do not treat #3422 as passed.

## Validation
- CI #3421 log: `TestDictionaryIndirectCycleAcrossThreeNodes` fails because the mutation is performed on the first dictionary but the assertion reads the third dictionary's separate `stateKey`.
- No production dictionary implementation change is justified by this test failure.


## Implementation
- Source commit: `156e8fe3a20d4c4b34b9870a49fc2859df8b021f`.
- Only the erroneous test lookup changed; production dictionary semantics were not modified.
- CI #3422 remained queued and is superseded by the workflow triggered from this commit.
