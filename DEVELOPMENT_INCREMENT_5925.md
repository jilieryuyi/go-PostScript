# Increment 5925 — Windows corpus checkout diagnostics

## Test results supplied

The root `debug.log` shows:

- **PASS:** focused VM image-source execution-budget and planar premature-end regressions, `go test ./vm ...` (2.936s).
- **FAIL:** parser corpus fixture checks. The worktree sizes are 195/139796/306/370 bytes for `test-simple.eps`, `doretree.ps`, `multipage.ps`, and `affine-dashed-stroke.eps`, while the manifest expects 183/137311/293/348 bytes. All four worktree-computed Git blob IDs differ too.

## Root cause and verification

The log executes `git checkout .` before `git pull`. That checkout cannot apply the `.gitattributes` rule newly fetched by the subsequent pull, and it does not force already-present files to be rewritten. Inspection of the repository's GitHub blobs confirms that all four committed fixtures have exactly the manifest's expected sizes and SHA-1 values. The committed source data and manifest are therefore consistent; the failing bytes are in the Windows worktree checkout.

The parser tests now include a CRLF counter in fixture mismatch diagnostics and print the targeted repair command when CRLF expansion is detected. Assertions remain byte-exact; no expected size, hash, or fixture content was relaxed.

## Required local validation

After pulling this increment, force Git to rewrite the fixture files using the checked-in attributes, then rerun the focused parser tests:

```sh
git checkout-index --force -- testdata/postscript/
go test ./parser -run '^(TestParseSourcePublicDomainSimpleEPSCorpus|TestPostScriptCorpusManifestMatchesFixtureBytesAndGitBlobIDs)$' -count=1
```

Parser validation remains pending until this command is run. The VM regression group passed in the supplied log.
