## Increment 1085 — BOS depth-overflow metadata precedence matrix

- [x] Inspect BOS array-reference validation order and existing depth-overflow regression coverage.
- [x] Confirm array payload/type/length/range metadata is validated before the recursive depth guard.
- [ ] Extend the existing `TestBinaryObjectNodeDepthCounterOverflow` with malformed reference variants at the overflow boundary.
- [ ] Assert exact diagnostic precedence for invalid payload type, negative length, mismatched length metadata, and out-of-range end-exclusive slices.
- [ ] Keep tests in `parser/parser_test.go`; do not create another test file.
- [ ] Run focused and full Go tests when a runner is available; record only observed results.
- [ ] Inspect Actions jobs/logs and repair any concrete failure.