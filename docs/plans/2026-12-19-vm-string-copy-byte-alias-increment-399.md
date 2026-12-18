# Increment 399 — VM String copy 字节语义与别名边界

## Goal
Lock down byte-oriented String copy semantics and alias/empty boundaries without changing unrelated copy paths.

## Scope
- Verify multibyte UTF-8 data is copied as raw bytes, not rune counts.
- Verify self-copy returns the original destination and preserves bytes.
- Verify empty-to-empty and empty-to-nonempty copies succeed without changing destination bytes.
- Verify zero-length copy still enforces destination write access and source read access.
- Reuse the existing copy test in vm/vm_test.go; no new test file.

## Checklist
- [x] Inspect String storage and copy dispatch; String.Len is byte length and Bytes returns a detached snapshot.
- [ ] Add UTF-8 byte-copy and self-copy cases.
- [ ] Add empty source/destination and zero-length permission cases.
- [ ] Assert returned destination identity, stack behavior, and unchanged bytes on failure.
- [ ] Update plan, status, and development log.
- [ ] Run gofmt, focused VM tests, and go test ./...; record actual execution.
- [ ] Inspect push CI and classify infrastructure failures without blocking development.
