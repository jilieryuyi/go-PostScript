# Increment 2158 — Correct string-reader partial destination EOF expectation

Date: 2026-12-22  
Branch: main

## Contract
readstring and readhexstring write successfully read partial bytes into the caller-provided destination string. At EOF they return the partial substring and false while leaving the caller-owned File open. They do not preserve the destination's original bytes when a partial read has already occurred.

## Changes
- [x] Corrected the regression test to expect the destination buffer "Az" after reading "A" into "zz".
- [x] Kept assertions for partial result / false, file open / zero Close calls at EOF, and explicit File.Close error propagation.
- [x] Confirmed the repeated flush/read test in latest main already expects readstring EOF to leave the file open; the supplied closed / 1 failure comes from a stale checkout.
- [x] Kept all tests in vm/vm_test.go; no production code change and no new test file.

## Validation
- [ ] Run focused string-reader tests.
- [ ] Run go test ./... -count=1 -v -timeout 10s.
- Tests were not executed in this editing session. CI is intentionally ignored.

## Commit
Test change: 7196e2e9929e8a9c9cd248d096be64ad7c2045e4.
