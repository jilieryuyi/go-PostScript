## Increment 1086 — BOS pre-existing traversal path mark restoration

- [x] Inspect existing shared-reference, cycle-closure, failure rollback, and caller path restoration tests.
- [x] Confirm recursive materialization saves and restores pre-existing marks for each expanded index.
- [ ] Add a regression case where a caller-pre-marked nested index closes a cycle while its parent is expanded.
- [ ] Assert the returned structure reflects cycle closure and the caller's original path map remains byte-for-byte equivalent in entries.
- [ ] Keep the test inside the existing BOS path/cycle test section in parser/parser_test.go; no new test file.
- [ ] Run focused Parser tests and full go test ./... when a runner is available; record only observed results.
- [ ] Inspect Actions jobs/logs and fix concrete failures.