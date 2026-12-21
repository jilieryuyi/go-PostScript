# Increment 1602 — LanguageLevel 1 flushfile

## Goal
Complete the output-buffer flush operation for caller-authorized runtime files, preserving file capabilities and operand-stack atomicity.

## Scope
- Add a capability-checked `object.File.Flush` method.
- If the wrapped writer implements `Flush() error`, invoke it and propagate its error; treat writers without buffering as already flushed.
- Register the PostScript `flushfile` operator. It accepts a writable file, flushes it, and consumes the operand only on success.
- Keep regression tests in the existing `object/object_test.go` and `vm/vm_test.go`.

## Acceptance
- [x] Implement File.Flush with closed-state checks, optional output-writer flushing, and buffered-input discard support.
- [x] Implement and register flushfile.
- [x] Cover output success/errors, buffered input discard, wrapper pushback discard, read-write dual-direction flush, closed-file rejection, and operand behavior.
- [ ] Hosted CI: gofmt, full tests, race, fuzz targets, vet, and Lexer/Parser 100% statement coverage.
- [ ] Fix failures and re-run on latest main.

## Commits
- `5ecc6ba`: File.Flush implementation.
- `c348147`, `6f176a3`: grouped object tests and duplicate cleanup.
- `565b718`: flushfile implementation and registration.
- `4d27ce5`: VM operator tests.
