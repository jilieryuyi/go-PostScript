# Increment 2305 — Restricted nested Identity PutRange extreme offsets

## Goal
Ensure restricted nested Identity-backed views reject PutRange for both permission and range violations, including extreme integer offsets, without mutating shared backing storage.

## Coverage
- Extend the existing restricted-access subtests in `TestNestedIdentityArrayPutRangeSelfAliasEmptyRangesAndAccess`.
- For ReadOnly, ExecuteOnly, and NoAccess, test -1, minimum int, and maximum int with nil and non-empty sources.
- Verify all attempts fail and backing storage remains unchanged.
- Keep coverage in existing `object/object_test.go`; no new test file.

## Acceptance
- [x] Add restricted-access extreme-offset matrix.
- [x] Check nil and non-empty source for each offset and access mode.
- [x] Preserve storage atomicity assertions.
- [x] Review Identity API usage and avoid assuming Identity exposes an Access method.
- [ ] Run focused and full Go tests locally.
- [x] Ignore CI results.

## Progress
- Test committed on `main`: `be0a5ca288ffe731afc5f27c758da62b9abac95e`.
- Corrected Increment 2304 test to inspect access through Array views (Identity is an opaque token and does not expose Access).
- Local Go execution remains pending.
