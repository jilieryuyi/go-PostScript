# Increment 3662 — Tier-1 fuzz target manifest re-audit

## Goal
Ensure the six required Tier-1 mutation campaigns still refer to real fuzz targets in the current main-branch source before treating their execution records as meaningful.

## Audit
Re-fetched the current `lexer/lexer_test.go` and `parser/parser_test.go` from `main` and verified the exact declarations:

| Package | Required target | Current declaration |
|---|---|---|
| lexer | `FuzzLexerArbitraryByteInputDoesNotPanic` | present |
| lexer | `FuzzLexerBinaryTokenTruncationAndBounds` | present |
| lexer | `FuzzDecodeBinaryObjectSequenceBounds` | present |
| parser | `FuzzParserArbitraryTokenStreams` | present |
| parser | `FuzzParserSharedCyclicBOSRootsAcrossTokens` | present |
| parser | `FuzzParseSourcePublicAPIParity` | present |

All six names in `docs/POSTSCRIPT_FUZZING_PLAN.md` match current declarations. The targets remain consolidated in the existing module test files; no new test file was added.

## Validation boundary
- This is a source/declaration audit only.
- No mutation-driven fuzz command was executed in this environment.
- Ordinary `go test ./...` success does not substitute for the six 30-second mutation campaigns.
- Run the six commands sequentially on one exact main revision and record commit SHA, Go version, GOOS/GOARCH, elapsed time, executions, and corpus findings.
- CI results are ignored.

## Status
**TARGET MANIFEST VERIFIED / FUZZ EXECUTION PENDING / 70%.**

The increment is complete for its manifest-audit scope. ROBUST-01 remains open until all six actual campaigns are recorded cleanly on the same revision and every finding has a deterministic regression.
