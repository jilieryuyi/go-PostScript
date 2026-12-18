# VM object types, access control, and conversions increment 85

Date: 2026-12-18

## Goal

Implement core PostScript object introspection, access restriction, execution-attribute conversion, and scalar conversion operators on `main`.

## Scope

- `type`: return the PostScript type name for supported object kinds.
- `readonly`, `executeonly`, `noaccess`: restrict composite-object permissions monotonically.
- `cvx`, `cvlit`: toggle executable/literal attributes and convert literal/executable name kinds.
- `cvi`, `cvr`, `cvn`: convert numeric and name/string objects with strict validation.
- Normalize literal arrays into shared runtime array references when they enter execution, so aliases share access changes.
- Keep tests consolidated in `vm/vm_test.go`.

## Tasks

- [x] P85-01: Inspect object model, permissions, interpreter normalization, and operator conventions.
- [x] P85-02: Normalize runtime arrays and strings without breaking executable-array scheduling.
- [x] P85-03: Implement `type` and composite access restriction operators.
- [x] P85-04: Implement `cvx` / `cvlit` for names and composites.
- [x] P85-05: Implement `cvi`, `cvr`, and `cvn` with range and parse validation.
- [x] P85-06: Add consolidated tests for types, aliases, permissions, conversion, and failure preservation.
- [ ] P85-07: Run gofmt, go test ./..., race, vet, fuzz, and lexer/parser coverprofiles.
- [x] P85-08: Inspect Go CI and Runner Diagnostic; both latest jobs failed before runner startup.

## Deferred

- `cvs` and `cvrs` require a clear, tested PostScript string-buffer / returned-substring contract and will be handled in a separate increment rather than approximated.

## Validation

Implementation tasks P85-02 through P85-06 are complete, including the `cvlit` procedure-to-literal-array conversion and execute-only array execution path. `cvs` / `cvrs` are deferred to a later increment pending the exact string-buffer semantics. Latest Go CI `50274615341` and Runner Diagnostic `50274615382` both report `runner_id: 0`, `steps: 0` (runner infrastructure failure, not a Go test result). Container Go version is `go1.23.2`; `git ls-remote` cannot resolve `github.com`, so gofmt, go test, race, vet, fuzz, and coverage remain unexecuted. Do not report tests or coverage as passed unless actually executed against the current repository. Keep all changes and plan updates on `main`.
