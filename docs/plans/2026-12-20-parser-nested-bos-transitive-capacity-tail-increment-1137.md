# Increment 1137 — Nested BOS identity in transitive object-table capacity tails

- **Branch:** `main`
- **Status:** regression committed; execution and CI verification pending.
- **Gap:** Existing tests cover transitive BOS table overlap, capacity-tail payload discovery, and nested/direct BOS identity separately. Add a combined regression proving nested BOS references hidden in capacity tails are discovered once across a transitive overlap chain, including a cyclic nested BOS graph.
- [x] Add one focused regression to existing `parser/parser_test.go`; do not create a new test file.
- [x] Construct three BOS object-table views A/B/C where A-B and B-C overlap by capacity, but A/C do not directly overlap.
- [x] Place references to one nested self-cyclic BOS sequence in the capacity tails of A and B and in the visible region of C; also expose the same nested sequence through a separate token root.
- [x] Reverse root discovery order to exercise identity preservation independent of first-seen view.
- [x] Assert transitive object-table offsets, nested BOS pointer identity, nested self-cycle, capacity-tail detachment, and source isolation.
- [x] Update development plan/status/log and mark only implemented checks complete.
- [ ] Inspect CI for the prior test commit and the new test commit; do not claim execution unless a job actually runs and reports a result.
- [ ] Run gofmt, focused Parser test, and `go test ./...` when a runner is available.
- **Test organization:** append to `parser/parser_test.go` near BOS snapshot identity/capacity-tail tests.
- **Production scope:** no production change unless the regression demonstrates a defect.

- CI snapshot for test commit `6ccde8705604ad2fb10efcfeecc2d45370c3407e`: Go CI run `50537007758` is pending with no jobs reported; Runner Diagnostic run `50537007807` is queued with job `155936069025` queued and not started. Prior Go CI run `50536823338` for Increment 1136 completed as cancelled. No source test result is available; runner queue/cancellation is not evidence of a test failure or pass.
