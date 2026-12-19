# Increment 545 — VM composite bulk-write atomicity

## Goal
Use the object layer's validated bulk range mutation APIs for VM operators that replace complete array or string ranges, avoiding per-element mutation loops.

## Audit finding
- The object package already provides Array.PutRange and String.PutRange. Each validates destination access and the complete range before copying.
- VM astore and copy still wrote composites element by element after validation. This duplicated mutation policy and made the operator boundary dependent on a sequence of writes.
- A single range operation gives one preflight-and-commit boundary and explicitly supports overlapping views when the source is snapshotted.

## Implementation
- Change astore's object.Array destination path to Array.PutRange(0, items).
- Change composite copy's object.Array destination path to Array.PutRange(0, source).
- Change composite copy's object.String destination path to String.PutRange(0, sourceBytes).
- Keep legacy inline Children array paths unchanged; they already use the built-in copy operation after complete validation.
- Add TestCompositeCopyUsesSnapshotForOverlappingArrayAndStringViews in the existing vm/vm_test.go. It verifies right-shift overlapping copies for arrays and strings and checks the PostScript copy result remains on the operand stack.
- Existing access-mode tests continue to cover failed writes preserving operands and destination contents.

## Validation
- Source-level inspection completed.
- gofmt, go test ./vm, and go test ./... have not been executed through the current GitHub connection; no local pass is claimed.
- CI status will be checked after the main-branch commit. CI failures without diagnostic output do not block subsequent increments.

## Checklist
- [x] Audit bulk composite writes in astore and copy.
- [x] Use validated Array.PutRange and String.PutRange for object-backed composites.
- [x] Add grouped overlapping-view regression tests.
- [x] Keep tests in vm/vm_test.go.
- [ ] Run gofmt and Go tests.
- [ ] Record CI outcome.
