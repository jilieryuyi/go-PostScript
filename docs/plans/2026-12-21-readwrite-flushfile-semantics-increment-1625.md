# Increment 1625 — ReadWrite flushfile semantics

## Goal
Close the remaining focused regression gap for PostScript flushfile on a duplex (ReadWrite) file without adding another test file.

## Checklist
- [x] Inspect the existing object.File.Flush implementation for read-only, write-only, and read-write modes.
- [x] Add one ReadWrite operator regression beside the existing flushfile tests in vm/vm_test.go.
- [x] Assert output flushing, input draining through EOF, operand consumption, and that neither the file nor its underlying closer is closed.
- [ ] Run formatting and focused VM tests.
- [ ] Obtain full hosted CI acceptance (tests, race, fuzz, Vet, and coverage gates); repair any reproduced failure.

## Progress
Implementation and documentation are committed together. CI validation remains pending; no test-pass claim is made until the hosted run completes.
