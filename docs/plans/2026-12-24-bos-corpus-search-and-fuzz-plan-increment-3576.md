# Increment 3576 — native BOS corpus search and fuzz campaign definition

Date: 2026-12-24
Repository: jilieryuyi/go-PostScript
Branch: main

## Native BOS corpus search

Performed a second targeted public GitHub code-search pass for:

- `setobjectformat` and `writeobject` in `.ps` files;
- `setobjectformat` in `.eps` files;
- `binary object sequence` references;
- `printobject`/`setobjectformat` combinations.

Results did not produce a qualifying native BOS-bearing PS/EPS document. Search hits included Ghostscript `gs_btokn.ps` interpreter support code, Ghostscript `pcl/pxl/pxasm.ps` which generates binary output at runtime, syntax-highlighting/operator lists, and copied support files. None is an independently authored document containing embedded BOS token bytes with inspectable original bytes and redistributable rights.

Recorded the search follow-up and non-qualifying examples in `testdata/postscript/README.md`. Updated BOS-10 and CORPUS-03 matrix notes. The search does not prove no such file exists; `native_external_bos_documents` remains 0 and both requirements stay open-evidence.

## Reproducible fuzz campaign

Created `docs/POSTSCRIPT_FUZZING_PLAN.md` for Go 1.22 with six sequential fuzz targets, each with `-fuzztime=30s -parallel=1`:

1. `lexer.FuzzLexerArbitraryByteInputDoesNotPanic`
2. `lexer.FuzzLexerBinaryTokenTruncationAndBounds`
3. `lexer.FuzzDecodeBinaryObjectSequenceBounds`
4. `parser.FuzzParserArbitraryTokenStreams`
5. `parser.FuzzParserSharedCyclicBOSRootsAcrossTokens`
6. `parser.FuzzParseSourcePublicAPIParity`

Total planned target time is 180 seconds, excluding compilation/startup. The plan requires recording exact revision, Go version, GOOS/GOARCH, elapsed time, executions/sec, corpus state and all minimized failures.

Campaign execution was not performed in this GitHub-only editing session: no local repository runtime is available here, and CI execution is explicitly outside the project's acceptance policy. Do not mark ROBUST-01 closed until these commands have actually run on the target revision and their results are recorded.

## Validation

- User-reported `go test ./... -count=1 -v -timeout 300s` pass remains accepted for the latest main test changes; no duplicate run.
- No production code or test source changed; no new test file. Added one documentation procedure file and updated corpus/requirements/plan documentation.
- CI ignored.

## Result and remaining gaps

- Second targeted corpus search completed without a qualifying BOS document; CORPUS-03/BOS-10 remain open-evidence.
- ROBUST-01 now has a reproducible six-target campaign specification, but execution remains pending.
- CORPUS-02 still has one mixed Binary Token sample reconstructed from a public hexdump; broader original-byte corpus is desirable.
- Overall LanguageLevel 3 parsing conformance remains incomplete; no requirement row is promoted to conformant.

## Next

Request/await local execution results for the six documented fuzz commands, then fix and regression-test any finding. In parallel, continue searching provenance-/license-qualified external BOS documents or accept a user-supplied candidate for inspection. Do not synthesize evidence to close either gap.