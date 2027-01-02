# Increment 5929 — planar procedure EOF regression alignment

## Test-log review

The latest root `debug.log` contains only `debug.log`. It shows:
- `git checkout .` reported no paths updated.
- `git pull` advanced the worktree to the Increment 5928 commits.
- The parser corpus tests were then run without `git checkout-index --force -- testdata/postscript/`.
- The four previously identified fixtures still contain CRLF-expanded worktree bytes, so exact byte-size and Git blob SHA-1 validation fails.

The parser failures remain a checkout-byte issue, not evidence of a parser implementation regression. No fixture or manifest expectation was changed.

## VM regression correction

The current `resumeImageSource` implementation rejects a planar component procedure that reaches EOF before supplying its complete plane, returning `ErrRangeCheck`. This avoids interpreting an incomplete component plane as valid independently byte-aligned scanlines.

The prior mixed-source EOF test still asserted that partial common rows would be painted, and it also called an all-procedure helper with that obsolete expectation. That test contradicted the current strict implementation.

Replaced the stale success expectation with `TestColorImageOperatorPlanar12BitMixedSourcesRejectPartialPlaneEOF`. It exercises all seven non-empty procedure masks:
- red, green, or blue procedure independently;
- each of the three two-procedure combinations;
- all three procedure sources.

Every case requires `ErrRangeCheck`, restored empty operand/execution stacks, no recorded image operation, and an unchanged transparent surface.

## Validation

The latest root `debug.log` confirms the focused VM regression passed after syncing `b42393690dd5c44458c9cc1718519ce328d9cb94` (`vm 0.723s`, exit 0). All seven procedure-source masks passed the `ErrRangeCheck`, stack-restoration, no-image-operation, and no-paint assertions.

The VM regression is complete. Run:

```sh
go test ./vm -run '^TestColorImageOperatorPlanar12BitMixedSourcesRejectPartialPlaneEOF$' -count=1
```

The parser corpus byte-identity issue remains pending. After pulling the latest commits, force the pinned fixtures to be checked out before running their tests:

```sh
git checkout-index --force -- testdata/postscript/
go test ./parser -run '^(TestCorpusFixtureLineEndingHint|TestParseSourcePublicDomainSimpleEPSCorpus|TestPostScriptCorpusManifestMatchesFixtureBytesAndGitBlobIDs)$' -count=1
```

## Follow-up cleanup

Removed the unreferenced `vm/colorimage_planar_12bit_all_procedure_eof_test.go` helper. It contained only the obsolete partial-row-success helper and was called solely by the replaced mixed-source test. The replacement test's all-three-procedure mask preserves coverage without retaining contradictory dead test code.
