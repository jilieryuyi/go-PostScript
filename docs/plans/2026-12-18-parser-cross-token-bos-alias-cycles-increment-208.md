# Increment 208 — cross-token BOS alias cycles

## Goal

Verify that Parser snapshot preparation discovers and preserves object-table backing aliases across independent token roots, including cyclic graphs with repeated sequence references.

## Findings

- NewWithMaxDepth pre-scans all token values together, so its object-table region registry is intended to preserve aliases that are not reachable from a single root.
- Existing coverage verifies overlapping object-table views within a token set and cross-token payload cycles, but does not directly combine cross-token overlapping BOS object-table views with a cycle that reaches the same backing slots through another sequence.
- The object-table clone path marks a region populated before recursively cloning its values; this is the key cycle-termination invariant and deserves an explicit regression test.

## Scope

- Add tests only to parser/parser_test.go.
- Construct distinct BOS sequences across token roots whose Objects slices overlap and whose object values cross-reference one another.
- Verify cloned views preserve their offset and backing identity, cycle edges resolve to the exact cloned sequence pointers, and source mutations do not leak into the snapshot.
- Add a repeated-sequence edge through multiple object slots to guard against duplicate cloning.
- Change production code only if a regression test exposes a concrete defect.

## Checklist

- [x] Review cross-token pre-scan and object-region population order.
- [x] Archive the increment plan before implementation.
- [x] Add cross-token overlapping BOS object-table cycle test.
- [x] Add repeated sequence edge identity test.
- [x] Update development status and log.
- [ ] Run gofmt and focused/full Go tests if the environment permits; do not claim unexecuted tests passed.
- [x] Inspect CI and record available diagnostics.

## Verification status

- Added one regression test combining distinct BOS sequence roots, overlapping object-table views, a mutual cycle, and repeated references to the same sequence.
- The test checks shared element address identity, exact cloned sequence edges, repeated-reference identity, and source-data isolation.
- Production code was not changed because the reviewed pre-scan and early-population guard already implement the required behavior; the new test locks it down.
- Local formatting and Go tests have not been executed; no pass is claimed.

## CI diagnostics

- Runner Diagnostic Run `50320076379` (#1381), Job `155220307036`, and Go CI Run `50320076371` (#1767), Job `155220307647`, completed with failure.
- The Jobs API returned `steps: null` and `logs_url: null` for both jobs. No actionable step-level failure or test output was available.
- Local `gofmt` and Go tests were not executed; test status remains unverified.

## Completion criteria

Cross-token overlapping object-table views preserve exact cloned offsets, cyclic references resolve to one clone per source sequence, and all cloned storage remains detached from caller-owned memory.
