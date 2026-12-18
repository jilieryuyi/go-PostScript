# BOS identical, contained, and reverse character ranges — Increment 181

Date: 2026-12-18
Branch: main

## Goal
Exercise exact duplicate references, contained subranges, reverse/non-monotonic offsets, and mixed name kinds in a single real BOS-to-AST parse.

| ID | Work item | Status | Acceptance |
|---|---|---|---|
| P181-01 | Audit prior overlap and mixed-name tests | Completed | Prior increments cover partial overlaps and mixed empty/non-empty objects; exact duplicate plus contained range matrix was missing |
| P181-02 | Add exact duplicate String references | Completed (written) | Two String records reference `[44,48)` |
| P181-03 | Add contained and reverse-order references | Completed (written) | LiteralName `[45,47)`, ImmediatelyEvaluatedName `[46,48)`, followed by executable Name `[48,50)` |
| P181-04 | Assert AST values and execution attributes | Completed (written) | `abcd`, `abcd`, `bc`, `cd`, `ef`; executable Name remains executable |
| P181-05 | Exercise all four BOS encodings | Completed (written) | Token variants 128–131 |
| P181-06 | Archive plan and update tracking docs | In progress | Roadmap, status and log must be committed |
| P181-07 | Execute formatting and Go tests | Pending | Must be run in a Go environment; no unsupported pass claims |

## Implementation
- Added `TestParseBOSIdenticalContainedAndReverseCharacterRangesEndToEnd` to `parser/parser_test.go`.
- Two identical String references share `[44,48)`; a LiteralName references contained `[45,47)`; an ImmediatelyEvaluatedName references `[46,48)`; an executable Name references adjacent `[48,50)`.
- Object record order intentionally differs from increasing character offsets.
- Character data is `abcdef`, and all four BOS token variants are exercised.
- Reuses `bosParserObject`; no new test file and no production code changes.
- Test commits: `5fcdb48c327aa752202f258ed7c114764cc43993`, `dec1301b74301185069a1ebac550afeeb7209a38`, `4c3f11dec6f18bab3a0de0ca25ff7cb6cdb2d4f5`, `b5bed477c88a68a4e822003478363ff8931872eb`.

## Verification
Source was re-read after edits. gofmt, focused Parser tests, `go test ./...`, race, vet and coverage remain unexecuted; do not claim success.
