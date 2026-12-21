# Increment 1661 — BOS file token after whitespace and comments

## Goal
Verify file-form `token` skips leading PostScript whitespace and a comment before recognizing a binary object sequence.

## Scope
- Prefix a valid one-root BOS sequence with spaces, a tab, and a CR-terminated comment.
- Assert the decoded integer root and success flag.
- Assert the byte immediately after the BOS payload remains unread.
- Keep the integration test in `vm/vm_test.go`; do not add a test file or helper.

## Implementation and validation
- [x] Add a file-token integration test for whitespace/comment-prefixed BOS.
- [x] Assert the one-element result wrapper, integer value 42, and true flag.
- [x] Assert exact post-payload sentinel preservation.
- [x] Reuse `vm/vm_test.go`.
- [ ] Run gofmt and targeted VM tests.
- [ ] Run full tests, race, configured fuzz jobs, Vet, and Lexer/Parser 100% coverage gates.
- [ ] Reconcile hosted CI; fix evidenced failures and continue development.

## Progress
Test and plan are committed directly to `main`. Local execution is not available in this GitHub-only editing session; hosted CI is the acceptance gate.
