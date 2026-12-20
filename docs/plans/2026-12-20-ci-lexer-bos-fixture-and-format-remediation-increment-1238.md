# Increment 1238 — CI-driven Lexer BOS fixture and test-format remediation

Date: 2026-12-20
Branch: `main`

## Evidence
- CI #3347 (run `50558056861`) checked out commit `59a11388731b01600ca08e9c42ed24b015c3e80c`.
- The formatting gate failed in the existing `parser/parser_test.go` and `vm/vm_test.go`.
- Lexer coverage reached 100.0%, but several BOS tests failed because fixtures/assertions contradicted the decoder's validation precedence or encoded incorrect record/string offsets.
- Race-enabled VM tests exposed multiple behavioral failures in nested Loop/Repeat/Stopped control-flow tests.
- Three fuzz targets and `go vet ./...` passed in that run; ordinary tests were skipped after the formatting gate failed. Parser coverage reported 0.0% and is not accepted.

## Tasks
- [x] Correct the malformed short normal-header recovery fixture to expect EOF after the consumed header.
- [x] Align BOS boundary assertions with the decoder's observed validation precedence.
- [x] Move overlapping/contained character-data offsets beyond the four-record region.
- [x] Apply the two exact gofmt alignment corrections in the existing Parser and VM test files.
- [x] Keep tests consolidated in `lexer/lexer_test.go`, `parser/parser_test.go`, and `vm/vm_test.go`; add no test files.
- [ ] Inspect fresh CI for commit `63cc0286c9a0c0da7512925d938fed2140722703`; fix any remaining Lexer/Parser/VM failures.
- [ ] Restore ordinary test execution and establish real Parser coverage; target 100.0% Lexer and Parser statement coverage.
- [ ] Resolve remaining VM nested-control-flow failures from CI #3347.
- [ ] Re-run race, all three fuzz targets, and vet on the latest source.

## Status
Implementation and plan archive committed. Fresh Go CI #3350 is queued; validation is pending. No new test pass or Parser coverage claim is made.
