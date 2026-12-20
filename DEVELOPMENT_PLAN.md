
### Increment 1374 implementation update
- [x] Added overflow-safe ASCII85 output capacity calculation using division-first arithmetic and MaxInt checks.
- [x] Decoder returns a positioned LexError for an unrepresentable output capacity.
- [x] Added synthetic MaxInt boundary and positioned-error tests in existing `lexer/lexer_test.go`; no new test file.
- [ ] Final source CI validation pending; intermediate run(s) were cancelled by subsequent pushes. See the increment plan for commit SHAs and final validation state.

### Increment 1375 CI reconciliation
- [x] #3529 started a hosted Runner; all executed validation steps succeeded, including tests, gofmt, both 100.0% coverage gates, Race, three Fuzz jobs and Vet.
- [x] Recorded that the overall #3529 workflow conclusion is nevertheless `cancelled`; do not label it a successful workflow run.
- [ ] Increment 1374 source commit `a76429f` awaits #3539; its job remains queued with no Runner steps.
- [ ] PLRM production-by-production audit and real mixed-encoding sample validation remain open.
