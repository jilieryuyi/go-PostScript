# Object model increment 72 — structural conversion layer

Date: 2026-12-18

## Goal

Introduce a standalone PostScript object-model package between the parser AST and future interpreter / VM layers. Keep conversion structural and preserve source semantics without executing code.

## Implementation

- Added package `object` with `Kind`, `Object`, and `Program`.
- Added `object.Convert(*parser.Program)`, mapping scalar token kinds to typed object kinds and Parser composites to arrays, procedures, and dictionaries.
- Preserved literal/executable name distinctions, encoded system-name references, object execution attributes, ordered dictionary operands, and source spans.
- Added payload and composite-token validation, contextual conversion errors, and a recursion-depth guard to reject cyclic or excessively deep caller-supplied AST graphs.
- Added tests in the module-local `object/object_test.go`; no scattered test files.
- Documented the package in English and Chinese in README. No new dependencies.

## Increment tasks

- [x] P72-01: Inspect Parser node/token contracts and identify object-model boundary.
- [x] P72-02: Add object kinds, scalar payload representation, composite children, source spans, and Program container.
- [x] P72-03: Implement Parser Program conversion with validation and bounded recursion.
- [x] P72-04: Test scalar/composite kinds, execution attributes, source spans, encoded names, empty programs, invalid payloads, malformed composite tokens, null/mark, and cyclic AST protection.
- [x] P72-05: Document the new package and non-execution boundary.
- [x] P72-06: Trigger Go CI and Runner Diagnostic; inspect job summaries.
- [ ] P72-07: Run gofmt, go test ./..., race, vet, fuzz, and collect package coverprofiles when a runner executes steps.
- [ ] P72-08: Verify Lexer and Parser statement coverage reaches 100.0% using actual coverprofiles.

## Validation and limitations

- New package source, tests, and README were fetched back from `main`.
- Go CI run `50267259545` and Runner Diagnostic run `50267259472` failed with job summaries that contain no steps. Subsequent source commits also triggered workflows, but no Go validation command executed.
- No local Go runtime validation or coverprofile is available. No test pass or coverage percentage is claimed.
- Conversion is not an interpreter: dictionary pairing, name lookup, procedure execution, and VM semantics remain future work.

## Completion

The structural object-model layer and consolidated package tests are committed. Execution-based validation and 100% Lexer / Parser coverage acceptance remain pending.
