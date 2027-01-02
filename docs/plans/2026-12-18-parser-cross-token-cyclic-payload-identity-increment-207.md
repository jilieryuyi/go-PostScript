# Increment 207 — cross-token cyclic payload identity

## Goal

Exercise graph identity when mutable payloads are shared across tokens and form cycles that cross between []any and BinaryObjectSequence object tables.

## Findings

- NewWithMaxDepth creates one clone registry for every token, which should preserve shared payload identity across token boundaries.
- Existing tests cover mutual BOS sequence references and nested payload sharing inside one sequence, but do not directly prove a cross-token []any ↔ BOS cycle closes on the cloned nodes.
- Increment 206's nested payload identity assertion uses reflect.ValueOf(slice).Pointer(). A fresh inspection confirms reflect is already imported, so no import repair is necessary; retain the existing valid identity assertion.

## Scope

- Add tests only to parser/parser_test.go; do not create another test file.
- Verify two tokens sharing one []any payload receive the same detached clone.
- Verify a cycle traversing []any → BinaryObjectSequence → Objects → []any closes on the cloned graph.
- Verify source mutations do not leak into the parser snapshot and clone mutations remain visible through every shared edge.
- Fix the Increment 206 test assertion so it compiles without an unnecessary reflect import.
- Change production code only if a failing regression test demonstrates a real defect.

## Checklist

- [x] Inspect token clone context and existing graph-identity coverage.
- [x] Archive this increment plan before implementation.
- [x] Recheck the nested-payload identity assertion; reflect is already imported and the assertion is valid, so no repair was needed.
- [x] Add cross-token shared payload identity coverage.
- [x] Add a cross-type cyclic graph snapshot test.
- [x] Update development status and log.
- [ ] Run gofmt and focused/full Go tests if the environment permits; do not claim unexecuted tests passed.
- [x] Inspect CI and record available diagnostics.

## Verification status

- Added cross-token shared `[]any` identity coverage, including nested byte payload aliasing and source-detachment assertions.
- Added a cross-type cycle spanning `[]any` and `BinaryObjectSequence.Objects`; both directions are asserted to point to the cloned nodes.
- No production code changes were justified by the reviewed behavior.
- Local formatting and Go test commands remain unexecuted; results are unverified.

## CI diagnostics

- Go CI Run `50319711137` (#1766), Job `155219029245`, and Runner Diagnostic Run `50319711050` (#1380), Job `155219027934`, completed with failure.
- Jobs API returned `steps: null`; the step-summary endpoint returned empty arrays and both job `logs_url` values were null. The failing stage and test output are unavailable.
- Local `gofmt` and Go tests were not run. Test status remains unverified; no pass is claimed.

## Completion criteria

The tests demonstrate one detached clone per shared mutable node across tokens and a correctly closed cyclic graph, with no source-storage aliasing.
