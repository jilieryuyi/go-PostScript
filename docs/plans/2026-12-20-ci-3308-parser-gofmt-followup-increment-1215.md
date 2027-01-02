# Increment 1215 — CI #3308 follow-up and Parser formatting closure

- Branch: `main`
- Status: Parser formatting fixes committed; latest CI #3323 pending
- Scope: Close the last known gofmt blockers found in the completed CI run and carry forward the corrected module tests for fresh validation.

## Plan
- [x] Retrieve completed CI #3308 job details and full logs.
- [x] Confirm CI #3308 was blocked at formatting by exactly two remaining lines in `parser/parser_test.go`.
- [x] Confirm CI #3308's package test step was skipped due the formatting gate.
- [x] Record available diagnostics: Lexer coverage 100.0%; Parser coverage 0.0% because Parser tests failed before profile generation.
- [x] Record that all three fuzz targets and `go vet ./...` passed in #3308; race detector failed on test cases that have since been corrected or are being revalidated.
- [x] Remove the two remaining gofmt alignment deviations in the Parser suite.
- [x] Commit directly to `main`.
- [ ] Verify latest CI #3323 formatting gate and full tests.
- [ ] Inspect fresh Lexer and Parser coverage reports; retain 100.0% requirement.
- [ ] Verify Object/VM test corrections, race, all fuzz targets, and vet.
- [ ] Continue fixing any remaining real decoder/runtime defects from the latest logs.

## CI #3308 findings
- Run: `50552853404`, commit `f65f10411afa3364422782c913b1b792f3d1b58f`, conclusion Failure.
- `gofmt` identified exactly two alignment changes in `parser/parser_test.go`; both have been applied.
- The normal test step was skipped by workflow dependency after formatting failed.
- Lexer statement coverage was 100.0%; its tests still had failures in this older run.
- Parser coverage was reported as 0.0% because Parser tests failed before a usable profile was generated.
- Lexer Fuzz, Parser source Fuzz, Parser arbitrary-token Fuzz, and `go vet ./...` all passed.
- Race tests failed on known older test cases in Lexer, Parser, Object, and VM; those cases have been corrected in increments 1213–1214 and require a fresh run.

## Current source state
- Lexer: textual Boolean support; corrected UTF-8/ASCII85/BOS recovery and extended-header fixtures.
- Parser: valid clone-helper test, corrected cycle AST assertions, canonical precondition messages, and final gofmt fixes.
- Object: non-zero-sized identity token and corrected access/alias test expectations.
- VM: callback context-stack replacement detection and corrected bind/alias/stopped tests.
- Test files remain consolidated by module; no new test files.

## Validation
- [x] Remaining known Parser gofmt diffs fixed.
- [ ] CI #3323 pending; no fresh full-suite or coverage pass claimed.
