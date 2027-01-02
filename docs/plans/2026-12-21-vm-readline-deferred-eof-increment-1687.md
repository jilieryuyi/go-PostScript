# Increment 1687 — Readline terminators and deferred EOF

Date: 2026-12-21
Branch: `main`
Base: `b232e955ead516da1033c6d861cd90081d1271e0`

## Goal
Exercise readline across LF, split-read CRLF, bare CR followed by EOF, unterminated final input, and empty input. Confirm exactly when EOF is observed and how subsequent calls behave.

## Scope
- Use the existing terminal reader with one-byte chunks and deferred EOF.
- Verify returned substring and termination flag for each line-ending form.
- Distinguish CRLF (lookahead consumes LF but does not need to observe EOF) from bare CR (lookahead observes EOF).
- Verify EOF closes the file once and a repeated readline leaves operands unchanged.

## Checklist
- [x] Add table-driven coverage to `vm/vm_test.go`.
- [x] Cover LF, CRLF, bare CR + EOF, unterminated final line, and empty input.
- [x] Assert EOF close timing and repeated-call stack atomicity.
- [ ] Run gofmt and focused VM tests.
- [ ] Run full tests, race, configured fuzz jobs, Vet, and Lexer/Parser coverage gates.
- [ ] Reconcile hosted CI and repair evidenced failures.

## Guardrails
- Do not claim EOF was observed when readline stops immediately after a line terminator.
- Keep same-module tests together; no additional test file.
