# Increment 691 — BOS cycle max-depth boundary and retry parity

Date: 2026-12-19
Branch: main
Status: Planned

## Objective
Verify that maxDepth is enforced before cycle termination, including a cycle-closing array reference, and that failures restore caller-owned recursion-path marks so a higher-depth retry and alternate entry roots remain valid.

## Planned work
- [ ] Add bounded `FuzzBinaryObjectNodeCycleDepthBoundaryRetryParity` to `parser/parser_test.go`.
- [ ] Use a minimal root → A → B → A cycle with a scalar sibling on B.
- [ ] Check exact failure/success thresholds from root, A, and B entry points.
- [ ] Verify depth errors carry the supplied source position and do not mutate caller path marks.
- [ ] Retry each failed traversal with the next sufficient maxDepth using the same path map.
- [ ] Compare finite AST cycle-closure shape and scalar payload across entry orders.
- [ ] Keep tests consolidated in `parser/parser_test.go`; no extra test file or production change unless a reproducible defect is exposed.
- [ ] Update plan/status incrementally and record CI independently.

## Depth model
The implementation checks `depth > maxDepth` before checking whether the current array index is already on the active path. Therefore the cycle-closing array node consumes depth. With initial depth 1:
- Root entry (0 → 1 → 2 → 1): maxDepth 3 fails; 4 succeeds.
- A entry (1 → 2 → 1): maxDepth 2 fails; 3 succeeds.
- B entry (2 → 1 → 2): maxDepth 2 fails; 3 succeeds.

## Validation
- Intended: `gofmt -w parser/parser_test.go`, `go test ./parser`, `go test ./...`, focused fuzzing.
- Limitation: GitHub file operations do not execute Go commands; no pass is claimed without observed execution.
