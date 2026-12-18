# VM array and operand-stack operators increment 83

Date: 2026-12-18

## Goal

Implement the next core PostScript array and operand-stack operators on `main`, reusing the reference-backed object model and preserving stack state on validation failures.

## Scope

- `array`, `length`, `get`, `put`, `aload`, `astore`.
- `copy` for operand-stack duplication and mutable arrays; `index`, `roll`.
- `mark`, `cleartomark`, `counttomark`.
- Array/string access permissions and bounds must be enforced by object APIs.
- Tests remain consolidated in `vm/vm_test.go`.

## Tasks

- [x] P83-01: Inspect object.Array / object.String APIs and VM operator conventions.
- [ ] P83-02: Add shared runtime-array extraction and scalar validation helpers.
- [ ] P83-03: Implement array, length, get, put, aload, astore.
- [ ] P83-04: Implement copy, index, roll.
- [ ] P83-05: Implement mark, cleartomark, counttomark with safe marker lookup.
- [ ] P83-06: Add success, type, range, access, underflow, and operand-preservation tests.
- [ ] P83-07: Run gofmt, go test ./..., race, vet, targeted fuzz, and lexer/parser coverprofiles.
- [ ] P83-08: Inspect Go CI and Runner Diagnostic; infrastructure failures do not block development.

## Validation

Do not report tests or coverage as passed unless actually executed against the current repository. Keep all changes and plan updates on `main`.
