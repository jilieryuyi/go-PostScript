# Parser BOS preflight precedence and source-span fixtures — Increment 960

## Evidence

Go CI #2907 / Runner Diagnostic #2521 ran after the EOF and unused-local corrections:
- Formatting passed.
- Parser source grammar Fuzz, arbitrary-token Fuzz, and `go vet ./...` passed.
- Parser statement coverage remains 97.6%; Lexer statement coverage remains 99.4%.
- Parser failures now include BOS negative-reference assertions and several nested BOS token streams rejected first for overlapping/out-of-order spans.
- Production `parser.go` preflight currently combines negative offsets/lengths and out-of-sequence ranges into the diagnostic `binary array reference is outside sequence` (around the BinaryObjectSequence branch); the lower-level `binaryObjectNode` helper emits the more specific negative-offset diagnostic. Tests invoking Parse must assert the preflight contract, while direct helper tests should assert the helper contract.
- The full suite also reports many VM test failures and a Race failure; those are separate follow-up work and must not be conflated with Parser fixtures.

## Scope

- Continue directly on `main`.
- In existing `parser/parser_test.go`, align direct-helper versus Parse-level BOS diagnostic expectations with the actual validation layer.
- Fix monotonically increasing source positions for nested Array/Procedure/Dictionary and mixed-composite BOS rollback token streams.
- Fix the ordinary-token/BOS interleaving fixture so offsets and line/column coordinates remain globally consistent.
- Do not change production validation or weaken checks.
- Keep tests consolidated in the existing Parser test file; no new test files.

## Checklist

- [x] Archive this plan before implementation.
- [x] Direct `binaryObjectNode` negative-offset assertions now expect its specific negative-offset diagnostic; Parse-level BOS fuzz assertions expect the combined preflight range diagnostic.
- [x] Nested Array/Procedure/Dictionary closer spans now follow stream order; Dictionary opener spans no longer overlap.
- [x] Mixed-composite closer spans now follow stream order; BOS ordinary-token interleaving uses monotonic offsets and consistent single-line columns.
- [ ] Update plan/status/log and inspect next CI.
- [ ] Track VM test and Race failures as a separate increment.

## Acceptance

- Direct helper tests assert its specific negative-offset diagnostic.
- Parse-level BOS tests assert the existing preflight diagnostic for invalid references.
- Synthetic token spans are monotonic and coordinate-consistent.
- No production code behavior changes; test organization remains consolidated.
