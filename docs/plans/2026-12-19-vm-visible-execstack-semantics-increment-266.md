# Increment 266 — consistent visible execution-stack semantics

## Goal
Make `countexecstack` and `execstack` report the same language-visible execution depth, while preserving the PostScript array/subarray contract.

## Specification basis
Adobe PostScript Language Reference, Third Edition:
- `countexecstack` counts objects on the execution stack and pushes the count.
- `execstack` stores all execution-stack objects in the supplied array, with the bottommost object at index 0 and topmost at index n-1, then returns the initial n-element subarray. The execution stack is unchanged.
Reference: https://www.adobe.com/jp/print/postscript/pdfs/PLRM.pdf (operator details, pages 551 and 583).

## Implementation decision
The VM represents repeat/loop/stopped control frames using private `executionMarker` values with `InvalidKind`. These are interpreter bookkeeping records, not PostScript language objects. A shared snapshot helper filters them, and both public operators derive depth/content from that same visible-object sequence. This keeps the reported count equal to the returned subarray length.

## Scope
- Add one shared visible execution-stack snapshot helper.
- Use it in both `countexecstack` and `execstack`.
- Cover all three private marker kinds.
- Verify count/subarray length agreement, ordering, and non-mutating inspection.
- Verify returned subarray is a view sharing the caller array's backing storage.
- Keep tests in existing `vm/vm_test.go`.

## Checklist
- [x] Audit Adobe operator definitions and current marker representation.
- [x] Unify visible-depth calculation and snapshot filtering.
- [x] Test repeat/loop/stopped marker filtering and count/subarray agreement.
- [x] Test shared backing storage of the returned prefix subarray.
- [x] Correct test fixture capacity for three objects plus three markers.
- [x] Archive plan and update cumulative development records.
- [ ] Run gofmt and focused VM tests.
- [ ] Run `go test ./...`.

## Validation
The environment has Go 1.23.2 but no checked-out repository, and DNS lookup for github.com returns no address. Formatting and tests have not run. CI status is checked after commits; runner failures do not block development.


## CI validation record
- Test commit: `fa062dbec6457c18871c134582462afdd7d2a3ff`.
- Go CI run `50341284892` (job `155294229297`) failed with an empty steps list.
- Runner Diagnostic run `50341284672` (job `155294226901`) failed with an empty steps list.
- Neither job executed tests. Local gofmt, focused VM tests, and `go test ./...` remain unverified because no checkout is available and github.com DNS resolution fails.
