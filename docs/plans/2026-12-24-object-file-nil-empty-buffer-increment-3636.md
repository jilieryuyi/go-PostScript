# Increment 3636 — File nil-receiver empty-buffer operation completeness

- [x] Inspect the existing File nil-receiver public API regression test.
- [x] Cover nil File Read(nil), ensuring the nil receiver is rejected even for an empty buffer.
- [x] Cover nil File Write(nil), ensuring the nil receiver is rejected even for an empty buffer.
- [x] Cover nil File WriteDiscardingUnread(nil), ensuring the nil receiver is rejected even for an empty buffer.
- [x] Keep all assertions in TestFileNilReceiverPublicAPISafety in object/object_test.go; no new test file.
- [x] User-reported validation: `go test ./... -json -timeout=300s` — all tests passed.
- **Status: COMPLETE / 100%.**
- CI results are intentionally ignored.
