# BOS repeated system-name resolution — Increment 231

## Goal

Verify the resolver invocation contract when multiple BOS objects reference the same system-name index, and ensure the enclosing BOS token boundary leaves the following PostScript token untouched.

## Audit findings

- Existing tests resolve repeated Type 6 system-name references, but only assert that both values resolve to the same name; they do not count resolver invocations or distinguish per-object calls.
- Existing recovery tests cover malformed binary tokens followed by ordinary tokens, but not a successful BOS containing repeated resolver references followed by a token whose position is asserted.

## Checklist

- [x] Inspect decoder's resolver call site and repeated-reference tests.
- [x] Archive plan before implementation.
- [x] Add repeated same-index references across Type 3 and Type 6 records with a call-count assertion.
- [x] Exercise all BOS token types 128–131 and verify each record receives its own resolver result.
- [x] Append a normal PostScript token after BOS and verify its exact start/end positions and value.
- [x] Keep tests in `lexer/lexer_test.go`; no new test file.
- [x] Update coverage and development records.
- [x] Inspect CI diagnostics; CI failures do not block development.
- [x] Report local validation honestly.

## Acceptance

Resolver is invoked once per system-name object occurrence, including repeated indices; each result is attached to its corresponding object. The following token begins exactly at the BOS end offset and scans normally.

- Go CI Run 50328739937 / Job 155250478324 and Runner Diagnostic Run 50328739755 / Job 155250476526 failed. Jobs API returned empty step arrays; no actionable step-level logs were available.
- Local gofmt, focused/full tests, Race, Vet, and coverage remain unexecuted; runtime validation is unverified.
