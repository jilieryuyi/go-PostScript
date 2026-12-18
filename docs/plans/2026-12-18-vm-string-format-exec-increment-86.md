# VM string formatting and executable strings increment 86

Date: 2026-12-18

## Goal

Implement PostScript string-buffer formatting operators and execute source strings through the existing lexer/parser/object conversion pipeline.

## Tasks

- [x] P86-01: Inspect String access semantics, interpreter scheduling, parser API, and object conversion.
- [x] P86-02: Add execute-only-safe string source access and parse executable strings into scheduled VM objects.
- [x] P86-03: Implement `cvs` with bounded buffer writes and returned shared substring.
- [x] P86-04: Implement `cvrs` with radix validation and bounded buffer writes.
- [x] P86-05: Add consolidated tests for string execution, formatting, buffer bounds, access modes, and failure preservation.
- [ ] P86-06: Run gofmt, go test ./..., race, vet, fuzz, and lexer/parser coverprofiles.
- [x] P86-07: Inspect Go CI and Runner Diagnostic; both latest jobs failed before runner startup.

## Semantics / limits

- String source is parsed using the repository's own lexer, parser, and `object.Convert`; no alternate tokenizer is introduced.
- `exec` string requires execute permission; execute-only strings can execute without exposing their contents through ordinary read APIs.
- `cvs` and `cvrs` write from buffer offset zero, preserve bytes after the returned text, and return a shared view of exactly the written prefix.
- `cvrs` supports integer values and radices 2 through 36. Unsupported composite formatting is rejected rather than approximated.
- All buffer length and access checks occur before mutation or operand consumption.

## Validation

Implementation tasks P86-02 through P86-05 are complete. `cvs` currently formats scalar values and strings; `cvrs` currently formats integers for radices 2 through 36. Composite pretty-printing and real-number radix formatting are intentionally not approximated. Latest Go CI `50275065948` and Runner Diagnostic `50275066077` both report `runner_id: 0`, `steps: 0` (runner infrastructure failure, not a Go test result). The container has Go 1.23.2 but cannot resolve github.com to clone the repository; gofmt, go test, race, vet, fuzz, and coverage remain unexecuted. Never claim tests or coverage passed without execution against the current checkout.
