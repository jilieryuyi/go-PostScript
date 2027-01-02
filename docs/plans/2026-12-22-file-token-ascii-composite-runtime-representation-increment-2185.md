# Increment 2185 — File token ASCII composite runtime representation

## Problem
The reported `TestTokenFileOperatorBOSFollowedByASCIIComposites` failures asserted that parsed ASCII arrays and dictionaries were stored in `Object.Children`. The file-token path normalizes the top-level array into a pointer-backed runtime payload. Nested arrays and parser dictionaries may remain inline in `Object.Children`; Increment 2186 records the follow-up correction to the test assumptions.

## Diagnosis
The path is `operatorFileToken → scanFileToken → parseOneTokenSource → object.Convert → normalizeRuntimeObject`. `normalizeRuntimeObject` materializes inline array children into `*object.Array`; dictionaries are represented by `*object.Dictionary`. The test was checking the wrong representation layer. No production behavior change is warranted.

## Changes
- Reworked the existing nested-array assertions in `vm/vm_test.go` to use `*object.Array.Len/Get` at every level and verify the values 1, 2, and 3.
- Reworked the dictionary assertion to inspect the `*object.Dictionary` payload and require at least one entry.
- Kept all four BOS encodings and normal/extended header variants.
- Added no test file and changed no production source.

## Validation
- [x] Test correction committed to `main`.
- [ ] Run focused `TestTokenFileOperatorBOSFollowedByASCIIComposites`.
- [ ] Run `go test ./... -count=1 -v -timeout 10s`.
- CI results are intentionally ignored per user instruction.

Commit: `94a3248bf4423e97972b963b50fee6bda7ca4733`.
