# Increment 880 — nested BOS reference overflow and preflight boundaries

- [x] Inspect latest `main`, existing BOS regression tests, and reference validation logic.
- [x] Archive this plan before implementation.
- [x] Add a deeply nested malformed array-reference regression using the platform maximum integer offset.
- [x] Verify a valid encoded name visited earlier in that nested graph does not invoke Resolver before full preflight completes.
- [x] Assert the exact syntax error position/message and parser state rollback.
- [x] Cover zero-length references at the sequence boundary versus one-past-boundary.
- [x] Keep all tests grouped in `parser/parser_test.go`.
- [x] Update plan, development plan, status, and log; record CI/runtime validation honestly.

## Completion
Implementation/source assertions: complete. Runtime validation: not executed. CI: pending at documentation time.

## CI observation
Go CI run `50476689270` and Runner Diagnostic run `50476689288` failed for implementation commit `0c173c38c52773c6c765a0c1ad6e0359a1cd87c9`. The Go CI job reports `runner_id=0` and zero steps; no test process started, so this is a runner/infrastructure failure rather than a test result.
