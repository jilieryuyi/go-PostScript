# Increment 1790 — readline bare-CR lookahead close-error atomicity

## Goal
Cover the distinct EOF path where readline has consumed a bare CR and then probes for the optional LF. A failing automatic Close during that lookahead must not commit the partially read line or consume operands.

## Scope
- Extend the existing TestFileStringReadersPropagateCloseErrorsAfterPartialEOF table in vm/vm_test.go.
- Add a readline input consisting of a payload byte followed by bare CR; the reader reports data with io.EOF and the underlying closer fails.
- Reuse the existing table assertions for propagated close error, unchanged destination and operands, terminal file state, and exactly-once Close on retry.
- No production change, new test file, or helper.

## Progress
- [x] Audited readline CR/LF, pushback, deferred EOF, and existing close-error coverage.
- [x] Added a bare-CR lookahead EOF-close-error case to the existing table-driven test.
- [ ] Run gofmt, focused/full tests, race, configured fuzz, Vet, and coverage gates.
- [ ] Monitor hosted CI and repair evidenced failures.

Status: regression coverage committed; validation pending.
Source commit: 313036a0a4452a40db394b936c1c49cf2f969bba.
