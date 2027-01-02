# Increment 5928 — corpus checkout diagnostic regression coverage

## Test-log review

The latest repository-root `debug.log` was read in full. It contains only `git checkout .`, `git pull`, and the two focused parser corpus tests. It does not contain the required post-pull forced checkout command.

The tests consequently read the same CRLF-expanded working-tree files:

| Fixture | Worktree bytes | Expected bytes | CRLF count |
|---|---:|---:|---:|
| `test-simple.eps` | 195 | 183 | 12 |
| `doretree.ps` | 139796 | 137311 | 2485 |
| `multipage.ps` | 306 | 293 | 13 |
| `affine-dashed-stroke.eps` | 370 | 348 | 22 |

Both focused parser tests fail on exact fixture byte-size and Git blob-ID checks. This does not establish a parser implementation defect. Fixture bytes and manifest expectations remain unchanged.

## Change

Added `TestCorpusFixtureLineEndingHint` in `parser/parser_test.go`. It checks:
- LF-only input produces no warning.
- CRLF input reports the exact number of CRLF sequences and the corrective command.
- Mixed LF/CRLF input counts only CRLF sequences.

The test protects the existing actionable diagnostic. It does not normalize fixtures, mutate the working tree, or weaken byte-exact validation.

## Validation

The new test has not yet been run locally. No test pass is claimed.

After pulling the latest commit, run:

```sh
git checkout-index --force -- testdata/postscript/
go test ./parser -run '^(TestCorpusFixtureLineEndingHint|TestParseSourcePublicDomainSimpleEPSCorpus|TestPostScriptCorpusManifestMatchesFixtureBytesAndGitBlobIDs)$' -count=1
```

Parser corpus byte identity remains pending until the forced checkout and focused test both complete successfully.
