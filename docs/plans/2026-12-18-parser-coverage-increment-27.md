# Binary object sequence decoder fuzz increment 27 — 2026-12-18

> Target branch: `main`
> Scope: direct fuzzing of `decodeBinaryObjectSequence` metadata, byte-order, malformed payload, and successful-result invariants.
> Test organization: extend existing `lexer/lexer_test.go`; no additional test file.

## Work items

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| B27-01 | Audit decoder entry validation and successful result shape | Completed (static) | Identify type, endian, header, count, and array-reference invariants |
| B27-02 | Add fixed seeds for valid record types and malformed metadata | Completed (code added) | Seed normal/extended headers, type/endian mismatch, and malformed object bytes |
| B27-03 | Fuzz decoder directly with arbitrary payloads | Completed (code added) | Decoder returns either an error or a non-nil validated sequence |
| B27-04 | Assert decoded metadata and array-reference bounds | Completed (code added) | Successful results preserve metadata and contain in-range array references |
| B27-05 | Keep Lexer tests consolidated | Completed | Fuzz target remains in `lexer/lexer_test.go` |
| B27-06 | Execute Lexer tests and decoder fuzz campaign; generate coverprofile | Not completed | Requires actual Go execution |
| B27-07 | Archive plan and rolling records | Completed | Increment is recorded in project docs |

## Change

Added `FuzzDecodeBinaryObjectSequenceRejectsMalformedPayloadsSafely` to the existing Lexer test file. It calls the decoder directly with fuzzed token type, top-level count, header-size metadata, payload bytes, and byte-order flag.

The seed corpus includes normal and extended header sizes, valid null/integer/real/boolean object records, invalid token types, and endian combinations. Any successful decode is checked for non-nil result, exact metadata preservation, sufficient object count, and in-range array references.

No production code changed and no extra test file was created.

## Verification boundary

The fuzz target and seeds are committed, but no Go execution is implied. Lexer / Parser unit tests, fuzz campaigns, Race, Vet, and coverprofiles remain pending. 100% Lexer / Parser statement coverage remains unmeasured and unaccepted.

### Increment 27 runner check

- Go CI #1412 (Run `50252458702`) and Runner Diagnostic #769 (Run `50252458824`) both failed with no job steps and no job logs (`steps=null`, `logs_url=null`).
- No checkout, Go setup, unit test, fuzz seed, fuzz campaign, or coverage command is evidenced. This is a runner startup failure, not a source test result.
- No retry was issued for these no-step jobs. B27-06 remains pending.
