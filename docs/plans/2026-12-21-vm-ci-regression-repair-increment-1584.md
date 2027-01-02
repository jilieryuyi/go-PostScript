# Increment 1584 — CI regression repair and operator boundary test correction

## Scope
Repair the failures found in hosted CI #4120 while preserving the consolidated test layout and continuing PostScript VM conformance work.

## Findings
- The formatting gate identified only formatting drift in `object/dictionary_test.go` and `vm/vm_test.go`.
- The roll test labeled “count exceeds available” actually supplied three data operands and requested `n=3`, which is valid PostScript behavior.
- `putinterval` takes destination, start, and source; the count is inferred from the source length. Its “count extreme” cases incorrectly used start zero and therefore correctly succeeded.
- The ReadOnly `astore` test used an inverted success condition and failed even when the array remained unchanged.
- Forward overlapping string-view copy of `abcd` to offset 1 in `abcdef` yields `aabcdf`; the prior expected value was incorrect. `String.Bytes` already returns a detached snapshot, and `PutRange` uses overlap-safe copying, so no production change is warranted.

## Changes
- Applied the CI-reported gofmt changes to the existing test files.
- Changed the invalid roll fixture to request four elements while only three are available.
- Retained extreme start coverage for `putinterval`; skipped its invalid count-operand matrix.
- Fixed the ReadOnly `astore` assertion and corrected the overlapping string expected value.
- No production source changes and no new test files.

## Validation
- CI #4120: failed formatting and VM tests; Lexer/Parser coverage both 100.0%, fuzz jobs and Vet passed. Race job repeated the failing VM tests; no independent race detector report was present.
- [ ] New commit hosted CI: pending.
