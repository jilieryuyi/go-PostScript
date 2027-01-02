# Increment 390 — 字典别名 put/undef 连续生命周期

## Goal
Exercise repeated `put` overwrites through EncodedName literal/executable and canonical LiteralName aliases, followed by multiple `undef`/reinsert cycles in a capacity-one dictionary.

## Audit
- Existing tests cover one canonical alias overwrite and a single delete/reinsert lifecycle.
- This increment extends the sequence coverage by alternating all supported key representations repeatedly and checking every alias after each mutation.
- No production changes are planned unless a defect is exposed.

## Scope
- Add one test to existing `vm/vm_test.go`; do not create another test file.
- Use a capacity-one dictionary to make duplicate logical entries observable immediately as capacity failures.
- Perform four successive puts using alternating aliases and assert all aliases read the latest value while length remains one.
- Delete through encoded executable form; verify aliases report absent; reinsert through encoded literal form.
- Repeat deletion through canonical spelling and reinsert through canonical spelling; verify capacity and alias reads again.

## Checklist
- [x] Inspect latest main and existing alias lifecycle / failure atomicity coverage.
- [x] Add repeated alias overwrite and delete/reinsert sequence test in vm/vm_test.go.
- [x] Verify encoded literal, encoded executable, and canonical LiteralName all resolve to one logical key.
- [x] Verify repeated overwrite never increases dictionary length beyond one.
- [x] Verify two undef/reinsert cycles reuse capacity and preserve alias visibility.
- [x] No new test file and no production code changes.
- [ ] Run gofmt, focused VM tests, and go test ./...; not executed through the current GitHub editing workflow.
- [x] Update cumulative plan, status, log, and standalone plan archive.
- [ ] Inspect push CI; CI failures remain non-blocking.

## Validation targets
- Every alias-based put overwrites the same logical key.
- The dictionary remains at length 1/capacity 1 while the key exists.
- undef removes the logical key for all aliases.
- Reinsertion succeeds after each deletion and is visible through all aliases.
