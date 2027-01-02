# Development Status Increment 6075

- Updated the PDF reference-test direct stream `/Length` parser to treat PDF comments as trivia both between the key and integer and between the integer and following dictionary token.
- Kept strict direct non-negative integer parsing; an indirect reference remains rejected even when its trailing tokens are separated by a comment.
- Added regressions for comments before, after, and around the integer, plus a commented indirect-reference rejection case.
- Source/test commit: `d1d976d1b65035a4023aeb45e0d4fd46798a1f94`.
- Local Go tests have not been executed through the GitHub editing connection; no test pass is claimed.
- Focused validation command:

```sh
go test ./render -run '^TestPDFDirectStreamLengthForReferenceTest$' -count=1
```

## Repository and push diagnostics

- The current remote `main` tree has `.gitignore` entries excluding both reported oversized SVG paths.
- Direct lookups for both `eps/ps-samples/00dingens__Postscript__Postscript-master__Kantorschwamm.svg` and `eps/ps-samples/00dingens__Postscript__Postscript-master__Kantorschwamm sechseck.svg` return 404 on current remote `main`; neither is present in the current tree.
- This does not establish whether the local checkout still tracks them or whether their blobs occur in commits being pushed. Do not remove or rewrite corpus history without checking local `git ls-files`, `git status`, and the complete push rejection.
- The current conversation's file library contains only historical `debug.log` (2026-12-25) and `test-results.log` (2026-12-26), not the requested 2027-01-02 root `debug*.log`; no current test outcome is inferred.
