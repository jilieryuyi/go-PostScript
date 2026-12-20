# Increment 1232 — CI lexer/parser regression repair

Date: 2026-12-20
Branch: `main`

## Evidence
Go CI #3335 (run `50556459351`, source `11af5b7a5d0b8ff0b1a932bcac2fed524672a7ec`) allocated a hosted runner. The formatting gate failed on `vm/vm_test.go` and `lexer/lexer_test.go`; the VM test formatting was corrected in commit `61e696f7cefe4db296aedb2dcd461cc6a50da0d2`. Lexer coverage execution then reported multiple failing lexer tests. Parser coverage execution reported multiple parser test failures and a 0.0% coverage total because the package test process failed. The race step also reported extensive test failures; its run was cancelled by later pushes before the full workflow completed.

## Tasks
- [ ] Apply gofmt-only alignment fixes to `lexer/lexer_test.go` without changing assertions.
- [ ] Re-run current-main CI after formatting is clean to obtain an unskipped full `go test ./...` result.
- [ ] Classify lexer failures into source defects vs invalid test fixtures/expectations; repair the implementation or fixtures with behavior-preserving tests.
- [ ] Classify parser failures, fix underlying materialization/validation defects, and restore parser tests plus 100.0% statement coverage.
- [ ] Re-run race and fuzz gates; fix reproducible defects rather than weakening or deleting tests.
- [ ] Keep module tests grouped in existing test files.
- [ ] Update plan/status with measured outcomes and commit references.

## Status
Plan archived before the next source change. No CI pass is claimed; failures are being triaged from the runner output.
