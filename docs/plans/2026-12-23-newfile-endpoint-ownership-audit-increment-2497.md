# Increment 2497 — NewFile endpoint validation, identity, and ownership audit

## Goal
Audit construction-time capability validation and endpoint ownership semantics in `object/file.go`, including typed-nil rejection, shared Reader/Writer identity, rejected-construction ownership, and access-mode isolation.

## Constraints
- Work directly on `main`.
- Keep any justified Object regression in `object/object_test.go`; do not create another test file.
- Ignore CI results.
- Do not claim Go tests passed unless executed locally.

## Checklist
- [x] Inspect `isNilFileEndpoint`, `sameFileEndpoint`, and `NewFile`.
- [x] Audit required endpoint validation for each access mode and invalid access values.
- [x] Audit typed-nil endpoint handling across nil-able kinds and optional typed-nil closer normalization.
- [x] Audit pointer/comparable/uncomparable endpoint identity decisions.
- [x] Audit rejected-construction ownership: NewFile must not close caller endpoints on validation failure.
- [x] Audit read-only/write-only Flush and Close behavior for unused endpoint capabilities.
- [x] Confirm existing Object tests cover the above contracts; no demonstrated gap or production defect.
- [ ] Local Go test execution pending; the connected GitHub repository interface does not provide a local Go shell. CI is ignored.

## Findings
The constructor validates access before retaining endpoints, rejects missing and typed-nil required capabilities, normalizes a typed-nil optional closer to nil, and determines shared identity conservatively: identical pointers or equal comparable values are shared; uncomparable values are treated as independent. Existing tests cover these decisions and verify rejected construction does not close caller-owned resources. Access-mode tests also verify unused capabilities are not invoked.

## Status
Static constructor/ownership audit complete. Runtime verification pending.
