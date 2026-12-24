# Increment 3618 — Exhaustive homogeneous-array truncated-prefix boundaries

## Goal
Ensure the file-token frame classifier never reports a supported Binary Token type 149 frame complete before every count and payload byte has arrived.

## Findings
- Increment 3617 cross-checks all 256 representation values at their definitive complete/invalid boundary.
- A single final-byte truncation check is weaker than checking every possible prefix: it can miss premature completion at an earlier count or payload boundary.

## Changes
- Added TestHomogeneousArrayFrameClassifierRejectsEveryTruncatedValidPrefix to existing vm/vm_test.go.
- Iterate every supported representation and every prefix length from zero through one byte short of the complete frame.
- Assert every truncated prefix remains incomplete and the full frame is recognized.
- Use a two-element array so both count-byte orderings and multi-value payload boundaries are exercised.
- No production-code change and no new test file.

## Acceptance / status
- [x] Keep regression tests grouped in vm/vm_test.go.
- [x] Cover every prefix for every supported representation.
- [ ] Await local focused/full Go test validation for this revision.
- [x] Ignore hosted CI results.

## Progress
IMPLEMENTED / 90% — test committed to main; validation pending.
