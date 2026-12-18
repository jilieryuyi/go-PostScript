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

## CI result — increment 119

- Test commit: `eb444a0f0d1a926897c8b352f1fb1a344995eca4`.
- Runner Diagnostic Run `50294784295` (#1260), Job `155133650517`: completed / failure; `steps=null`.
- Go CI Run `50294783762` (#1646), Job `155133648440`: completed / failure; `steps=null`.
- No step output was exposed; workflow failure does not establish whether Go tests ran or whether the code passed.
- Focused Parser test, gofmt, `go test ./...`, and Lexer / Parser coverage remain unexecuted; 100.0% remains unmeasured.
