# Increment 743 — BOS identity across nested and direct token roots

**Date:** 2026-12-19  
**Branch:** main  
**Status:** Regression test and plan/status archives committed; runtime validation pending.

## Audit finding
Snapshot traversal already deduplicates BinaryObjectSequence pointers and separately tracks container/slice views. Existing coverage checks shared BOS sequence identity across direct token roots, and other tests cover BOS sequences nested inside containers. The cross-path case—one exact BOS pointer reached once through a []any payload and once as a direct token root—was not explicit.

## Implementation
Added TestNewPreservesBOSIdentityAcrossNestedAndDirectTokenRoots to parser/parser_test.go.

The test places one BinaryObjectSequence pointer inside a []any token value and also uses that same pointer as a direct BOS token value. It verifies both paths resolve to one detached sequence clone, that the sequence's mutable []byte payload is cloned and remains shared through the common sequence, and that caller-owned sequence/payload storage is not retained.

No production source changes and no new test file.

## Completion checklist
- [x] Audit BOS graph reachability through distinct token-root paths.
- [x] Add nested-container plus direct-token identity regression.
- [x] Assert shared cloned sequence pointer and nested payload identity.
- [x] Assert caller-owned sequence and byte storage isolation.
- [x] Keep tests consolidated in parser/parser_test.go.
- [x] Update DEVELOPMENT_PLAN.md and DEVELOPMENT_STATUS.md.
- [ ] Run gofmt, focused regression, go test ./parser, go test ./..., race, vet, and coverage.
- [ ] Review CI independently; CI failure does not block the next increment.

## Validation
GitHub file operations do not execute Go commands. Formatting, compilation, and tests have not been run in this session; no passing result is claimed.

## CI follow-up
- Runner Diagnostic #2179 and Go CI #2565 failed on test commit 23ef203.
- Both jobs exposed null step lists and log URLs; downloading either log returned BlobNotFound (404).
- The failure cause is unknown. No local formatting, compilation, or test pass is claimed.
