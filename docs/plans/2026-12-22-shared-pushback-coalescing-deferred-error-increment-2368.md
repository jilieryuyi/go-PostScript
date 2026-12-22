# Increment 2368 — Shared Pushback Coalescing Deferred Error

## Scope
Cover the remaining error-ordering boundary after a transient `0, nil` during shared pushback coalescing: the retrying underlying read returns appended bytes together with a non-EOF error.

## Test change
Extended the existing `sharedWriteTransientEmptyReadStream` fixture with a one-shot `readErr`, then added `TestReadWriteFileSharedPushbackCoalescingDefersReadError` to `object/object_test.go`.

## Expected sequence
1. Read `old` with data-bearing EOF, push back `d`, then append `new` through the shared endpoint.
2. First coalescing attempt returns `0, nil`; only pushed-back `d` is delivered and coalescing remains enabled.
3. Retry returns `new` together with the configured non-EOF error. File delivers `new` first, clears coalescing, and defers the original error.
4. The following Read returns that error; the next Read observes EOF.

## Acceptance
- [x] Assert pushed-back and appended bytes are delivered once and in order.
- [x] Assert original non-EOF error is deferred until after returned data.
- [x] Assert `coalescePending` clears after progress and endpoint data is empty.
- [x] Keep tests in `object/object_test.go`; no production changes or new test files.
- [ ] Focused/full local Go tests pending; GitHub file interface has no local Go shell. CI results ignored.

Test commit: `766bd1e469ca47ead7259f7eb487573b987ea765`.

Estimated completion: 80% (test and static review complete; runtime validation pending).
