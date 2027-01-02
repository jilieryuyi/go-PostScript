## Increment 5355 — correct ImageType 1 regression dictionary construction

- [x] Read the latest root `debug.log`: the new regression failed before decoding samples with `image requires a valid image dictionary`.
- [x] Compare with existing VM ImageType 1 tests and identify the fixture's unsupported `<< >>` dictionary-literal construction.
- [x] Rewrite the regression fixture using the established `12 dict`, `dup`, and `put` construction.
- [ ] Re-run `go test ./render -run '^TestRenderEPSImageType1MultipleDataSourcesAcrossBackends$' -count=1 -timeout=60s` on this exact revision.
- **Status: FIXTURE CORRECTED / VALIDATION PENDING.**
