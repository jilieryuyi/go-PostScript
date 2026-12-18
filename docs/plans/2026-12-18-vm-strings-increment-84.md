# VM strings, intervals, search, and equality increment 84

Date: 2026-12-18

## Goal

Expand the core PostScript string and composite-object operators on `main`, preserving byte-oriented string semantics, shared interval views, and operand-stack state on errors.

## Scope

- `string`: allocate a writable zero-filled byte string.
- `getinterval` / `putinterval`: support arrays and strings with checked ranges and access permissions; interval views share backing storage.
- `search` / `anchorsearch`: byte-string matching with PostScript result stack order.
- `eq` / `ne`: numeric cross-type comparison and stable scalar/composite identity semantics.
- Tests remain consolidated in `vm/vm_test.go`.

## Tasks

- [x] P84-01: Inspect object.String / object.Array slicing and VM operator conventions.
- [x] P84-02: Add safe string payload and integer range helpers.
- [x] P84-03: Implement `string`, `getinterval`, and `putinterval` for strings and arrays.
- [x] P84-04: Implement `search` and `anchorsearch` with shared string slices.
- [x] P84-05: Implement `eq` and `ne` for numeric, scalar, and composite objects.
- [x] P84-06: Add tests for stack order, shared backing storage, bounds, access, and failure preservation.
- [ ] P84-07: Run gofmt, go test ./..., race, vet, targeted fuzz, and lexer/parser coverprofiles.
- [x] P84-08: Inspect Go CI and Runner Diagnostic; both latest jobs failed before runner startup.

## Validation

Implementation tasks P84-02 through P84-06 and CI diagnosis P84-08 are complete. Latest Go CI `50273708523` and Runner Diagnostic `50273708536` both report `runner_id: 0`, `steps: 0` (runner infrastructure failure, not a Go test result). The container has Go 1.23.2 but cannot resolve github.com to clone the repository; gofmt, go test, race, vet, fuzz, and coverage remain unexecuted. Additional edge tests cover string `putinterval` and empty-seek `search`. Keep all changes and plan updates on `main`.
