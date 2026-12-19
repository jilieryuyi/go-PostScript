# Increment 993 — Correct BOS reference-path retry fixture

- [x] Inspect the latest completed Go CI run and isolate the Parser assertion in `TestBinaryObjectNodeRestoresReferencePathAfterChildFailure`.
- [x] Confirm the root reference selected three records (`Offset: 1, Length: 3`) although the test's intended scenario and assertions describe exactly two nested branches.
- [x] Change the root reference length to 2; the second branch still exercises failure on the malformed leaf and retry after repairing it.
- [x] Keep the test in `parser/parser_test.go`; no additional test file and no production change.
- [ ] Run `gofmt`, `go test ./parser`, and `go test ./...` through CI; no local execution is available in this workflow.
- [ ] Recheck Parser coverage and remaining package failures from the follow-up CI artifacts.

## Evidence

- Baseline Go CI #3046 (run `50505599792`, commit `a8831c708f6d56fbe11136434dd4bbc91a7eaf01`) failed the test because the root range included the third top-level record, a scalar, while the test asserted only two children.
- The failure is a test-fixture mismatch, not evidence that reference-path cleanup is broken. The test still verifies path-map cleanup after a child failure and successful retry with the same map.
- Change commit: `cbdd4c813e13415d26c25e1d52171b0ae4118f0a`.
- CI #3047 was queued and #3049 was pending at the time of this archive; validation is not yet confirmed.
