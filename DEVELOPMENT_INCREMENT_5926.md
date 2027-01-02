# Increment 5926 — disable Git EOL conversion for byte-pinned fixtures

## Latest test evidence

The root `debug.log` still reports CRLF-expanded worktree bytes for the four parser fixtures:

- `test-simple.eps`: 195 bytes, 12 CRLF sequences (expected 183 bytes).
- `doretree.ps`: 139796 bytes, 2485 CRLF sequences (expected 137311 bytes).
- `multipage.ps`: 306 bytes, 13 CRLF sequences (expected 293 bytes).
- `affine-dashed-stroke.eps`: 370 bytes, 22 CRLF sequences (expected 348 bytes).

The command sequence in the log contains `git checkout .` followed by `git pull`, but does not contain the requested `git checkout-index --force -- testdata/postscript/`. The parser test therefore ran against the unchanged Windows worktree. No parser pass is claimed.

## Change

The previous `.gitattributes` rule used `text eol=lf`. The corpus fixtures are verified against exact Git blob IDs and should not undergo any text conversion. Replace that rule with:

```gitattributes
testdata/postscript/** -text
```

This disables Git text/EOL conversion for the byte-pinned fixture corpus, including the public-domain EPS parser sample. It protects future checkouts from `core.autocrlf` rewriting fixture bytes.

Changing the attribute does not automatically rewrite files already present in an existing worktree. One forced index checkout remains necessary after pulling this commit.

## Validation

**Pending local validation.** Run:

```sh
git checkout-index --force -- testdata/postscript/
go test ./parser -run '^(TestParseSourcePublicDomainSimpleEPSCorpus|TestPostScriptCorpusManifestMatchesFixtureBytesAndGitBlobIDs)$' -count=1
```

The tests retain their exact byte-count and Git blob SHA-1 assertions; no fixture contents or manifest expectations were relaxed.
