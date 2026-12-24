# Reproducible PostScript Lexer / Parser fuzz campaign

Status: procedure defined; campaign execution and result recording pending.

## Environment and reproducibility

- Module declares Go 1.22 (`go.mod`).
- Run from repository root on the exact `main` commit under test.
- Record `git rev-parse HEAD`, `go version`, `go env GOOS GOARCH`, and UTC start/end times.
- Use `-parallel=1` and a fixed 30-second fuzz budget per target to make resource use and campaign scope explicit. Go's fuzz engine is mutation-driven; the exact generated cases are not deterministic across Go versions or runs, so record the Go version and preserve any minimized corpus files.
- Run each command separately and sequentially. A successful ordinary `go test ./...` runs fuzz seed corpora but does not substitute for these campaigns.

## Tier-1 campaign

Each command has a 30-second budget; total target fuzz time is 180 seconds, excluding compilation and startup.

```sh
go test ./lexer -run='^$' -fuzz='^FuzzLexerArbitraryByteInputDoesNotPanic$' -fuzztime=30s -parallel=1
go test ./lexer -run='^$' -fuzz='^FuzzLexerBinaryTokenTruncationAndBounds$' -fuzztime=30s -parallel=1
go test ./lexer -run='^$' -fuzz='^FuzzDecodeBinaryObjectSequenceBounds$' -fuzztime=30s -parallel=1
go test ./parser -run='^$' -fuzz='^FuzzParserArbitraryTokenStreams$' -fuzztime=30s -parallel=1
go test ./parser -run='^$' -fuzz='^FuzzParserSharedCyclicBOSRootsAcrossTokens$' -fuzztime=30s -parallel=1
go test ./parser -run='^$' -fuzz='^FuzzParseSourcePublicAPIParity$' -fuzztime=30s -parallel=1
```

## Required result record

Record for every target:

- exact commit SHA, Go version, GOOS/GOARCH;
- command line and actual elapsed duration;
- executions/sec and total executions reported by `go test`;
- whether the seed corpus and mutation campaign completed without crash, hang, timeout or invariant failure;
- every new minimized corpus file path and its semantic category;
- every crash/timeout as a regression test before marking the target clean.

## Failure handling

- Do not discard or overwrite minimized corpus files under `testdata/fuzz/`.
- Reproduce each finding with the exact failing input and add a focused deterministic regression in the existing module test file (`lexer/lexer_test.go` or `parser/parser_test.go`).
- Fix the root cause, rerun the focused regression and the affected fuzz target, then request the user's normal full-suite validation.
- Never report `ROBUST-01` as closed from a unit-test pass alone. Close it only after all six campaigns have recorded clean outcomes on the same revision and all findings have regression coverage.

## Scope

This tier targets arbitrary byte scanning, Binary Token/BOS framing and bounds, arbitrary parser token streams, cyclic BOS graph expansion, and public ParseSource parity. It is a bounded first campaign, not proof that all possible inputs are safe; longer-duration and corpus-guided campaigns may still be required.
## Target declaration audit — Increment 3577

All six Tier-1 fuzz target names below were checked against current `main` declarations in the consolidated test files; each exact name exists in the stated package:

| Package | Fuzz target | Declaration |
|---|---|---|
| `lexer` | `FuzzLexerArbitraryByteInputDoesNotPanic` | `lexer/lexer_test.go` |
| `lexer` | `FuzzLexerBinaryTokenTruncationAndBounds` | `lexer/lexer_test.go` |
| `lexer` | `FuzzDecodeBinaryObjectSequenceBounds` | `lexer/lexer_test.go` |
| `parser` | `FuzzParserArbitraryTokenStreams` | `parser/parser_test.go` |
| `parser` | `FuzzParserSharedCyclicBOSRootsAcrossTokens` | `parser/parser_test.go` |
| `parser` | `FuzzParseSourcePublicAPIParity` | `parser/parser_test.go` |

This is a command/declaration consistency check only. It does not constitute execution of the mutation campaign; the status at the top remains pending until all six commands have actual local result records.

## BOS root reserved-byte invariant — Increment 3589

`FuzzDecodeBinaryObjectSequenceBounds` now includes a two-record multi-object-root malformed seed for each BOS token type 128, 129, 130 and 131. In each seed, record 0's second byte is nonzero. For valid BOS token types and a top-level count that fits the supplied record area, the target explicitly requires the decoder to return the `object 0 has non-zero unused tag byte` diagnostic. This supplements the existing single-object tag and subsidiary-record seeds. The mutation campaign remains pending; these seeds execute during ordinary `go test`, but do not substitute for the six Tier-1 fuzz runs.

## Lexer bulk/incremental parity — Increment 3590

The `FuzzLexerArbitraryByteInputDoesNotPanic` target now runs each arbitrary byte input through both `Lexer.All()` and repeated `Lexer.Next()` calls. It requires structurally identical first `*LexError` values on malformed input, or identical complete token sequences including EOF on valid input. The existing byte-length and iteration bounds remain. This is a seed-level invariant exercised by ordinary tests; the six Tier-1 mutation campaigns are still required for ROBUST-01 closure.


## Binary Token truncation error-origin invariant — Increment 3592

The existing `FuzzLexerBinaryTokenTruncationAndBounds` now checks all 32 introducer values and every prefix of the bounded payload. Whenever scanning fails, the returned `LexError.Position` must equal the introducer origin (offset 0, line 1, column 1); merely being in-range is insufficient. Successful tokens must consume at least the introducer, and retain exact consumed-source text and cursor agreement. This is a deterministic fuzz invariant; the mutation campaign still requires a separate recorded 30-second run.


## Latest-source diagnostic fingerprint — Increment 3595

The current `main` version of `FuzzDecodeBinaryObjectSequenceBounds` reports failures using the diagnostic prefix `multi-object root reserved-byte invariant:` and includes `type`, `topCount`, `headerSize`, `payloadLen`, `firstReservedByte`, `sequence`, and `error`. A run that still reports the older text `multi-object root with nonzero first-record reserved byte:` is not executing the Increment 3594 test source. Before any further decoder edits, capture the local HEAD and verify the checked-out test file contains the new diagnostic and direct regression `TestDecodeBinaryObjectSequenceRejectsMultiObjectFirstRecordReservedByte`.


## Full-suite checkpoint — Increment 3598

The user reports `go test ./... -json -timeout=300s` passed on current `main`. This confirms the ordinary test suite and all registered fuzz seeds, including the four BOS reserved-byte cases. It is not evidence that the mutation-driven Tier-1 campaigns have run.

## Next execution — Increment 3599

Run the six Tier-1 fuzz commands above sequentially on one exact main revision. Record the exact commit, Go version, GOOS/GOARCH, elapsed time, executions/sec, total executions and corpus findings for each target. Keep ROBUST-01 open until all six results are clean on that same revision and every discovered failure has a deterministic regression. CI is not an acceptance signal.


## Full-suite checkpoint — Increment 3601

The user reports `go test ./... -json -timeout=300s` passed on latest `main`. Accept this as validation of all ordinary tests, registered fuzz seeds, and manifest-integrity checks on the tested revision. Do not rerun the command solely for confirmation.

The six mutation-driven Tier-1 campaigns remain separate. Their 30-second runs must be executed sequentially on one exact revision and recorded with commit, Go version, platform, elapsed time, executions and corpus discoveries. ROBUST-01 remains open until all six records are clean and every finding has deterministic regression coverage.



## Current-main target manifest re-audit — Increment 3662

Re-fetched the current `lexer/lexer_test.go` and `parser/parser_test.go` and confirmed that all six Tier-1 command target names declared above still exist exactly:
- `FuzzLexerArbitraryByteInputDoesNotPanic`
- `FuzzLexerBinaryTokenTruncationAndBounds`
- `FuzzDecodeBinaryObjectSequenceBounds`
- `FuzzParserArbitraryTokenStreams`
- `FuzzParserSharedCyclicBOSRootsAcrossTokens`
- `FuzzParseSourcePublicAPIParity`

The declarations remain in the existing consolidated module test files. No new test file was added. This re-audit verifies command/declaration consistency only; no mutation campaign was executed. ROBUST-01 remains open pending six actual sequential 30-second runs on one exact revision.

## User full-suite checkpoint — current main after Increment 3663
The user reports `go test ./... -json -timeout=300s` passed. Accept this as validation of the ordinary suite and registered fuzz seed corpora on the tested revision. This does not count as any of the six mutation-driven 30-second Tier-1 campaigns above. Keep all six campaign records pending until actual sequential runs record commit, Go version, platform, elapsed time, execution counts and corpus findings. CI results are ignored.
## Full-suite checkpoint — Increment 3665
The user again reports `go test ./... -json -timeout=300s` passed. This is accepted as the ordinary suite/seed-corpus checkpoint only. It is not evidence that mutation fuzzing has run and does not close any of the six Tier-1 campaign records. CI results remain excluded.

## Reproducible Tier-1 runner — Increment 3667
A repository-root script `./fuzz-tier1.sh` now runs the six listed Tier-1 targets sequentially, each with `-fuzztime=30s -parallel=1` (Go fuzz mode does not accept `-count=1`). It requires a clean `main` working tree, prints the exact commit, Go version and GOOS/GOARCH, reports per-target elapsed seconds, and verifies HEAD remains unchanged between campaigns. The Go fuzz output supplies executions/sec, total executions and new interesting corpus entries. The script stops on the first failing campaign; therefore a successful script completion is the six-campaign clean-run signal. This runner has been added but has not been executed in this environment. Record its output verbatim against the printed commit before closing ROBUST-01.


## Increment 3669 — UTC campaign timestamps
The Tier-1 runner now prints UTC start/end timestamps for the overall campaign and each individual target, in addition to the exact revision, Go version, platform, and elapsed seconds. This aligns the executable runner with the campaign record requirements above. No mutation campaign was executed as part of this source-only update.

## Corpus-preserving runner guard — Increment 3677
The runner requires a clean checkout before the sequence begins. Between campaigns, it permits only newly generated untracked corpus files under `lexer/testdata/fuzz/` or `parser/testdata/fuzz/`; these files are printed and preserved so Go's discovery of an interesting input does not prevent the remaining targets from running. Tracked/staged changes, unexpected untracked files, branch changes, and HEAD changes still abort the sequence. The six campaign results remain pending until the runner is executed and its output is recorded.
