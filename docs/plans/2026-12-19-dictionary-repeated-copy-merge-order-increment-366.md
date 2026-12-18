# Increment 366 — Dictionary repeated CopyFrom merge order and snapshot stability

## Goal
Verify that successive CopyFrom operations consistently merge into the destination without moving existing keys, remove destination-only keys, or coupling source and destination scalar storage.

## Checklist
- [x] Audit existing CopyFrom insertion-order, source/destination independence, and snapshot tests to avoid duplicating single-pass coverage.
- [x] Add one grouped regression test to existing object/object_test.go; create no new test file.
- [x] Cover three successive merge rounds with overlapping keys and new source keys.
- [x] Verify source-side deletion does not remove the corresponding destination-only entry on the next merge.
- [x] Verify replacements retain destination positions and newly introduced keys append in source order.
- [x] Verify snapshots captured after earlier rounds remain unchanged after later merges.
- [x] Verify subsequent scalar updates in each source/destination remain independent.
- [ ] Run gofmt, focused Dictionary tests, and go test ./...; runtime validation remains unverified until execution.
- [ ] Record CI outcome and any runner diagnosis.

## Scope
Test-only increment. No production behavior change is indicated by the current source audit. CI runner failures remain non-blocking.
