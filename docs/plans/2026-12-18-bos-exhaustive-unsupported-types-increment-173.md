# Exhaustive BOS unsupported object type coverage — Increment 173

Date: 2026-12-18
Branch: main

## Goal
Close gaps left by the sampled unsupported-type checks in Increment 172 by exhaustively testing every byte-valued BOS object type that the parser does not currently implement.

| ID | Work item | Status | Acceptance |
|---|---|---|---|
| P173-01 | Audit parser type dispatch | Completed | Supported cases are exactly 0–6, 9, and 10; all other byte values reach unsupported-type error |
| P173-02 | Expand unsupported type regression matrix | Completed (written) | Cover 7, 8, and every value from 11 through 255 |
| P173-03 | Assert diagnostic and state invariants | Completed (written) | Exact type-specific message, source position, and unchanged caller path map |
| P173-04 | Keep tests colocated | Completed | Reuse parser/parser_test.go; no new test file |
| P173-05 | Archive plan, roadmap, status, and log | Completed | Plan, roadmap, status, and development log committed |
| P173-06 | Run formatting and Go verification | Pending | Record actual results only; CI failure does not block next increment |

## Implementation record
- Expanded `TestBinaryObjectNodeRejectsReservedObjectTypes` to generate a matrix for type codes 7, 8, and 11–255 (247 unsupported codes).
- Each case supplies opaque payload and maximal length metadata, then checks exact unsupported-type diagnostic, source position, and unchanged caller-owned path map.
- The implemented type codes 0–6, 9, and 10 are deliberately excluded from the unsupported matrix.
- Reused `parser/parser_test.go`; no production code changes and no additional test file.
- Test implementation commit: `8e5b640457cb5350b10f6ce12839c08aad4310f2`.
- Post-write review found escaped newline text in the test block; corrected in `5850ed0ef3d7828eeba4a084b7fdb68fbcc45ca1` and `ebc79c19bdbf0195bffbdc0c7c5fa8ff953e37a3`. A subsequent repository read confirms normal source line breaks.
- Plan/status/log archive commits: `84d3118b9511f0c555ed7881fbfbd688e1320220`, `774d29c8ae0233287e87292a13cf812da35ee7e7`, `beba479df9812493c6dde67d57b9e49a7229fcaa`, and `feb44e4862bf738745c81ff2c92f4d6fc776cce7`.

## Verification
Go execution is not available through the GitHub file-editing connector in this session. Formatting, focused/full tests, race/vet, and coverage remain unverified; no passing result is claimed.
