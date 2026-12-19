# Increment 696 — Four-node cycle entry and traversal-order parity

Date: 2026-12-19
Branch: main
Status: Implemented; Go validation pending

## Objective
Extend cycle-depth coverage from three to four linked nodes. Exercise four wrapper paths entering the same X→Y→Z→W→X cycle at different nodes, with a scalar sibling on X. Validate exact depth boundaries, finite closure shape, retry isolation, and root child traversal order.

## Completed work
- [x] Added bounded `FuzzBinaryObjectNodeFourNodeCycleEntryOrderParity` to existing `parser/parser_test.go`.
- [x] Built a valid contiguous BOS graph: root→A/B/C/D; A→X; B→P→Y; C→Q→Z; D→R→W; X→[Y, scalar]→Z→W→X.
- [x] Verified fail/pass boundaries: root 7/8; A 5/6; B/C/D 6/7; X/Y/Z/W each 4/5.
- [x] Checked finite four-node cycle closure and scalar payload/source positions from each cycle-node entry.
- [x] Reused one caller-owned path map across failures, successful retries, and alternate traversal orders; checked all flags and sentinels after each call.
- [x] Verified nested wrapper structure (including the intermediate P/Q/R arrays) from root and direct wrapper entries.
- [x] Kept tests in `parser/parser_test.go`; no production changes or extra test files.
- [ ] Run gofmt, `go test ./parser`, `go test ./...`, and focused fuzzing; not executed through GitHub file operations.
- [x] Initial test commit workflow lookup returned two failed runs (Go CI and Runner Diagnostic); their job metadata had no steps/log URLs, so failure causes are unknown.
- [x] Follow-up correction commit `11ca32ce7c69bb1f32ed4c5bf0c53fa40dee22b2` workflow lookup: [{"id":50448415938,"name":"Runner Diagnostic","status":"completed","conclusion":"failure","run_number":2124,"jobs_url":"https://api.github.com/repos/jilieryuyi/go-PostScript/actions/runs/50448415938/jobs","logs_url":"https://api.github.com/repos/jilieryuyi/go-PostScript/actions/runs/50448415938/logs","workflow_id":457456224},{"id":50448416106,"name":"Go CI","status":"completed","conclusion":"failure","run_number":2510,"jobs_url":"https://api.github.com/repos/jilieryuyi/go-PostScript/actions/runs/50448416106/jobs","logs_url":"https://api.github.com/repos/jilieryuyi/go-PostScript/actions/runs/50448416106/logs","workflow_id":457398910}]; no passing CI is claimed.

## Commits
- Plan archive: `badfe659aa69fd0dac7a16dcc4ed84773f664e8a`
- Plan index: `cff63df1243b7af50867017a0152d15d04d87446`
- Initial test implementation: `6b63484cd83b119775e3279feaa8648b17fd8467`
- Branch assertion correction: `11ca32ce7c69bb1f32ed4c5bf0c53fa40dee22b2`
