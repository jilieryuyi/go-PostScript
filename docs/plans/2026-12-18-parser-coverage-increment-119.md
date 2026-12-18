# Malformed atom parser integration contract — increment 119 — 2026-12-18

Branch: main
Baseline: increment 118 documentation commit `52b066790b3f7a78869bb2ef5b6c452dc6eb2ec9`

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| P119-01 | Audit atom payload helper and Parser integration coverage | Completed | Helper table covers each payload family; parser-level error conversion/location needs direct assertion |
| P119-02 | Add malformed atom token-stream integration cases | Completed | Assert SyntaxError type, source position, and exact payload diagnostic for representative families |
| P119-03 | Reuse parser/parser_test.go | Completed | No new test file or top-level test proliferation beyond one focused table test |
| P119-04 | Run gofmt and focused Parser test | Pending | Requires actual Go command output |
| P119-05 | Run full suite and coverage gate | Pending | Record actual results only |

## Rationale

`TestValidateAtomPayload` already exercises valid and invalid values for every atom payload family. The missing contract is the caller path: `parseAtom` must convert validation failures into a positioned `*SyntaxError`. Add a compact table-driven Parser test for representative payload families instead of duplicating helper-level assertions.

## Implementation

Added `TestParseRejectsMalformedAtomPayloads` to `parser/parser_test.go`. Eight table cases cover malformed Integer, Real, Name, String, Boolean, EncodedName, Null and Mark payloads through `New(...).Parse()`. Each asserts nil Program, positioned `*SyntaxError`, and exact diagnostic. Existing helper-level payload tests remain the source of exhaustive direct validation; this test focuses on caller integration.

## Verification boundary

Do not claim Go tests or coverage passed without actual execution output.