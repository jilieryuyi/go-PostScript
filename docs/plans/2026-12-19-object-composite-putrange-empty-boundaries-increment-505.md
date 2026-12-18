# Increment 505 — composite PutRange empty boundaries and nil receivers

## Goal
Complete the direct object-layer boundary matrix for Array.PutRange and String.PutRange, including zero-length writes, invalid empty ranges, and nil receivers.

## Checklist
- [x] Inspect current Array/String PutRange validation and existing boundary coverage.
- [x] Add zero-length write cases at start, middle, and end for both composite types.
- [x] Verify invalid zero-length ranges (negative, past-end, and maximum int) return errors without mutation.
- [x] Verify nil Array and String receivers return errors rather than panic.
- [x] Reuse object/object_test.go; do not add a new test file.
- [ ] Run gofmt on object/object_test.go.
- [ ] Run go test ./object.
- [ ] Run go test ./vm.
- [ ] Run go test ./....

## Expected semantics
A zero-length write is valid at every index in [0, Len], including Len, and is a no-op. Empty writes outside that range are rejected. Nil receivers return ordinary errors. No invalid operation may mutate backing storage.

## Validation policy
Do not mark tests passed unless commands actually execute. CI failures do not block subsequent development; record their observed state without guessing at root cause.

## Current verification
- Source and tests were inspected through the GitHub repository API.
- Local gofmt and Go test commands have not been executed in this environment.
- CI inspected: Go CI Run 50412767297 and Runner Diagnostic Run 50412767311 both completed with failure; each job reported steps=null and logs_url=null. The failure cause cannot be determined from available metadata. A CI failure is not a development stop condition.
