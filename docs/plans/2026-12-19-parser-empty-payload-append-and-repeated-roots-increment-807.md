# Increment 807 — Append isolation and repeated BOS roots

- Branch: `main`
- Focus: verify zero-capacity cloned payloads remain detached when callers append to them, and repeated token roots referencing the same BOS pointer resolve to one cloned sequence within a Parser.
- Cover `[]any`, `[]byte`, and BOS `Objects` headers; include nil versus allocated-empty controls.
- Verify appending to one Parser's cloned empty payload does not mutate source data or a second Parser snapshot.
- Verify duplicate root tokens and nested references to the same BOS sequence share one cloned pointer, not multiple copies.
- Keep regression in existing `parser/parser_test.go`; no new test file.
- Production changes only if a concrete defect is exposed.

## Checklist

- [x] Archive plan before implementation.
- [x] Add append-isolation and repeated-root identity regression.
- [x] Exercise both root orders and verify source/other-parser isolation.
- [ ] Run gofmt, focused/parser/full tests, race, and vet when source checkout is available.
- [x] Check CI for test commit `cd6c2fe`; no push workflow runs were returned.
- [x] Mark implementation complete separately from runtime validation.
