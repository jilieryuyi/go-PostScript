# Increment 1533 — BOS array-reference sequence isolation

- Branch: `main`
- Status: **SUPERSEDED — final scope is recorded in the completed Increment 1533 plan**
- Baseline: `55d5761daab6ab464a99b7d5afdd5f327b818449`
- Previous increment: 1532 completed; CI #3879 passed on the baseline HEAD.

## Goal

Prove that the sequence-scoped BOS array identity cache preserves aliases within one BOS sequence without accidentally sharing runtime arrays across distinct BOS sequences that happen to use identical offset/length pairs.

## Scope

1. Add focused conversion regressions to existing `object/object_test.go`; do not create a new test file.
2. Construct two distinct `BinaryObjectSequenceData` instances with identical array-reference offset and length metadata.
3. Verify repeated references inside one sequence resolve to the same runtime array pointer.
4. Verify references from different sequence instances resolve to distinct runtime arrays, even when their offset and length are equal.
5. Verify values and mutations remain isolated across the two sequence instances.
6. Change production code only if a regression demonstrates a concrete defect.

## Acceptance criteria

- [ ] Same-sequence references preserve shared runtime array identity.
- [ ] Different-sequence references never collide in the conversion cache.
- [ ] Equal offset/length metadata across sequences does not cause cross-sequence aliasing.
- [ ] Tests remain grouped in existing `object/object_test.go`; no new test file.
- [ ] `gofmt`, `go test ./...`, Lexer/Parser 100% statement coverage, Race, all three Fuzz targets, and Vet pass in hosted CI on the final source SHA.
- [ ] Development plan, status, and log record exact final commit and CI run.

## Guardrails

- Work directly on `main`; do not create or switch branches.
- Keep the conversion cache scoped by the identity of the owning BOS sequence.
- Preserve recursive/self-referential array handling from increments 1531–1532.
- Do not weaken child-count/range validation.
- No production changes without a failing regression.
- Do not mark tests passed unless the final hosted CI run reports success.

## Implementation checklist

- [ ] Build a compact parser-program fixture with two distinct BOS sequence owners and equal reference metadata.
- [ ] Add same-sequence alias and cross-sequence isolation assertions in `object/object_test.go`.
- [ ] Run focused and full tests through hosted CI.
- [ ] Repair any concrete regression and rerun CI on the final SHA.
- [ ] Mark completion only after all acceptance criteria pass.
