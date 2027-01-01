# Increment 5921 — stabilize parser corpus bytes and trace PNG reference I/O

## Latest local test findings

- `go vet ./...` completed successfully.
- The full `go test ./... -timeout=300s` failed.
- Parser failures show fixture working-tree sizes larger than their manifest sizes, while GitHub's committed blob SHA values for the same fixtures match the manifest. The reported byte deltas are consistent with Windows CRLF checkout conversion. This is a checkout-configuration issue, not evidence that the fixture source documents changed.
- The full render package timed out in `TestEPSRepositoryCorpusPNGReferenceCoverage`; the active stack was in Windows `CloseHandle` at the explicit PNG file close, after `png.DecodeConfig`. The prior test log did not print the active path because it used `t.Logf` without verbose mode.
- The separate outline EPS/PNG render test completed successfully in 429.284s.
- VM failures remain independent: packed DeviceN PNG opacity, image dictionary source validation, procedure-source truncation/budget behavior, and DeviceN color-space validation.

## Changes committed on main

1. Added `.gitattributes` with `testdata/postscript/** text eol=lf` so byte-verified parser fixtures check out identically on Windows and Unix.
2. Replaced buffered test logging with immediate `fmt.Printf` progress markers before decode, after decode, and after close for every EPS corpus PNG reference. This will identify whether the stall is in open, PNG header decode, or Windows handle close, and will print the exact path even when `go test` is not run with `-v`.

## Validation

- Changes are committed; no Go execution environment is available through the repository connector, so this increment does not claim the tests have passed.
- Run the parser manifest checks and the isolated PNG coverage check separately:

```sh
go test ./parser -run '^(TestParseSourcePublicDomainSimpleEPSCorpus|TestPostScriptCorpusManifestMatchesFixtureBytesAndGitBlobIDs)$' -count=1
go test ./render -run '^TestEPSRepositoryCorpusPNGReferenceCoverage$' -count=1 -timeout=600s
```

## Next

- Confirm parser fixture byte sizes and Git blob IDs now pass after pulling the attributes change. If the checkout is already present, a fresh checkout of the affected fixtures may be needed for Git to reapply the new attributes.
- Inspect the final flushed PNG progress marker to localize the slow Windows file operation.
- Keep the remaining VM failures isolated by behavior; do not broaden or weaken their assertions.
