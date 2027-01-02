# Increment 1658 — BOS exact-EOF file-token boundary

## Goal
Verify the transition from a successfully decoded BOS sequence ending exactly at physical EOF to the next file-form `token` call.

## Scope
- A normal BOS sequence whose declared payload ends at EOF (no sentinel or padding).
- First token call returns the decoded array and true.
- Second token call at clean EOF returns false without removing prior results or closing the readable file.
- Keep coverage in vm/vm_test.go.

## Implementation and validation
- [x] Add exact-EOF BOS fixture without trailing bytes.
- [x] Assert first file-token result and true flag.
- [x] Assert subsequent token returns false and preserves prior stack results.
- [x] Assert clean EOF does not close the file.
- [x] Reuse vm/vm_test.go; no new test file/helper.
- [ ] Run gofmt and targeted VM tests.
- [ ] Run full tests, race, configured fuzz jobs, Vet, and Lexer/Parser 100% coverage gates.
- [ ] Reconcile hosted CI; fix evidenced failures and continue development.

## Progress
Exact-EOF BOS-to-token EOF integration coverage committed directly to main; hosted validation pending.
