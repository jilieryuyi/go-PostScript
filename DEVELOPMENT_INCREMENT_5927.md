# Development Increment 5927 — byte-exact corpus checkout validation

## Result reviewed

The repository-root `debug.log` was read from the latest repository commit. It shows:

- `git checkout .` reported `Updated 0 paths from the index`.
- `git pull` reported `Already up to date.`.
- The required forced index checkout of `testdata/postscript/` was not run.
- The focused parser tests were run anyway and failed on the known CRLF-expanded working-tree fixtures.

The reported CRLF counts are unchanged:

| Fixture | Worktree bytes | Expected bytes | CRLF pairs |
| --- | ---: | ---: | ---: |
| `test-simple.eps` | 195 | 183 | 12 |
| `doretree.ps` | 139796 | 137311 | 2485 |
| `multipage.ps` | 306 | 293 | 13 |
| `affine-dashed-stroke.eps` | 370 | 348 | 22 |

## Assessment

This run does not test the effect of the `-text` attribute or the forced checkout procedure. It repeats the prior test against the same expanded worktree bytes. The committed fixture blobs and manifest expectations must remain byte-exact; do not normalize fixture data, update expected hashes, or weaken the assertions.

No parser production code or fixture data was changed in this increment. The result is recorded so the repeated local failure is not mistaken for a new parser regression.

## Next local validation

Run these commands in order from the repository root:

```sh
git checkout-index --force -- testdata/postscript/
go test ./parser -run '^(TestParseSourcePublicDomainSimpleEPSCorpus|TestPostScriptCorpusManifestMatchesFixtureBytesAndGitBlobIDs)$' -count=1
```

The first command is essential. The parser tests remain pending until the second command passes.
