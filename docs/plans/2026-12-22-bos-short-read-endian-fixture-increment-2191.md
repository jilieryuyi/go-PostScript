# Increment 2191 — BOS short-read endian fixture correction

Date: 2026-12-22

## Root cause
The failing test `TestTokenFileOperatorShortReadsDeferReaderErrorUntilFollowingASCIIToken` built every encoding with a big-endian BOS header and big-endian integer record. For type 131 (little-endian native-real encoding), the decoder correctly interpreted those bytes as little-endian, producing an implausibly large declared frame size; parsing then reported `extended sequence length exceeds input size`. The same fixture was also incorrect for type 129.

## Changes
- [x] Build normal BOS headers according to the encoding byte order: big-endian `type,1,0,12`; little-endian `type,1,12,0`.
- [x] Build extended BOS headers according to byte order: big-endian `type,0,0,1,0,0,0,16`; little-endian `type,0,1,0,16,0,0,0`.
- [x] Encode the integer record in the same byte order as the BOS stream.
- [x] Keep all existing chunk sizes (1 and 3), all four BOS types, and normal/extended coverage in the existing `vm/vm_test.go`; no new test file and no production code changes.

## Validation
- [ ] Run `go test ./vm -run '^TestTokenFileOperatorShortReadsDeferReaderErrorUntilFollowingASCIIToken$' -count=1 -v`.
- [ ] Run `go test ./... -count=1 -v -timeout 10s`.
- CI results are intentionally ignored per project instruction.

## Status
Fixture correction committed; local test execution/verification remains pending because this GitHub workflow does not provide a local Go test runner.
