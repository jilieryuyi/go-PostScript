
### Increment 1374 implementation update
- [x] Added overflow-safe ASCII85 output capacity calculation using division-first arithmetic and MaxInt checks.
- [x] Decoder returns a positioned LexError for an unrepresentable output capacity.
- [x] Added synthetic MaxInt boundary and positioned-error tests in existing `lexer/lexer_test.go`; no new test file.
- [ ] Final source CI validation pending; intermediate run(s) were cancelled by subsequent pushes. See the increment plan for commit SHAs and final validation state.
