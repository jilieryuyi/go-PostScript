# Increment 1662 — BOS file token after consecutive comments

## Goal
Verify file-form `token` skips multiple consecutive PostScript comments across supported line-ending forms before decoding BOS data.

## Scope
- Cover consecutive comments terminated by LF, CR, and CRLF.
- Assert decoded integer root 17 and the success flag.
- Assert the byte immediately after the BOS payload remains unread.
- Keep the integration coverage in `vm/vm_test.go`.

## Implementation and validation
- [x] Add table-driven consecutive-comment cases for LF, CR, and CRLF.
- [x] Assert the decoded root and true result flag for every line-ending form.
- [x] Assert exact post-payload sentinel preservation for every case.
- [x] Reuse `vm/vm_test.go`; no new test file/helper.
- [ ] Run gofmt and targeted VM tests.
- [ ] Run full tests, race, configured fuzz jobs, Vet, and Lexer/Parser 100% coverage gates.
- [ ] Reconcile hosted CI; fix evidenced failures and continue development.

## Progress
Test and plan are committed directly to `main`. Hosted CI remains queued; validation is pending.
