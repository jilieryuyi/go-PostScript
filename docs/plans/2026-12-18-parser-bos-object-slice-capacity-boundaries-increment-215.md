# Increment 215 — Parser BOS object-slice capacity boundaries

## Goal

Verify that Parser snapshots preserve BinaryObjectSequence.Objects slice windows and keep adjacent full-capacity object regions independent.

## Scope

- Add a focused regression test to the existing `parser/parser_test.go`.
- Construct multiple `BinaryObjectSequence` values whose `Objects` slices share one backing array but occupy exactly adjacent full-capacity ranges.
- Verify each cloned sequence retains its original len/cap and record values.
- Mutate the final capacity slot of one cloned view and prove the adjacent cloned view is unchanged.
- Verify caller-owned object records remain unchanged.
- Inspect the existing overlap-region coalescing and recursive population logic; change production code only if a reproducible defect is found.

## Checklist

- [x] Review `prepareTokenSliceClones` object-record region sorting, adjacency split, and capacity-window reconstruction.
- [x] Archive this incremental plan before implementation.
- [x] Add `TestNewKeepsAdjacentBOSObjectSliceRegionsIndependent` to existing `parser/parser_test.go`, covering adjacent `BinaryObjectSequence.Objects` capacity windows.
- [x] Update development plan, status, and log.
- [ ] Run gofmt and focused/full tests if a runnable checkout is available; otherwise explicitly leave validation unverified.
- [x] Inspect CI: Go CI Run 50322391558 / Job 155228358252 and Runner Diagnostic Run 50322391560 / Job 155228357450 both failed; Jobs API returned null logs URLs and null step details.

## Completion criteria

Adjacent `BinaryObjectSequence.Objects` capacity ranges remain independent in the Parser snapshot, with slice windows and caller-owned storage preserved.
