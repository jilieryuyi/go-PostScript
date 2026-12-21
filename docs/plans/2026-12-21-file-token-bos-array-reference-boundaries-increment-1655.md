# Increment 1655 — file token BOS array-reference boundaries

## Goal
Expand file-form `token` negative coverage around BOS array-reference offsets, lengths, and the object-record region boundary.

## Cases
- Non-empty array reference with an unaligned byte offset.
- Array reference whose requested record range extends beyond the decoded object table.
- Object-record region with a partial trailing record byte.

## Acceptance
- [x] Add a table-driven malformed BOS fixture covering all three boundary classes.
- [x] Assert each case returns an error without consuming/replacing the original file operand.
- [x] Assert non-EOF malformed data leaves the file open.
- [x] Assert the byte following the declared BOS payload remains readable.
- [x] Reuse vm/vm_test.go; no new test file/helper.
- [ ] Run gofmt and targeted VM tests.
- [ ] Run full tests, race, configured fuzz jobs, Vet, and Lexer/Parser 100% coverage gates.
- [ ] Reconcile hosted CI; fix evidenced failures and continue development.

## Progress
Focused table-driven BOS reference and record-boundary integration coverage committed directly to main; hosted validation pending.
