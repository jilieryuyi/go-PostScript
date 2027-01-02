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
- [x] Add UTF-8 byte-copy and self-copy cases.
- [x] Add empty source/destination and zero-length permission cases.
- [x] Assert returned destination identity, stack behavior, and unchanged bytes on failure.
- [x] Update plan, status, and development log.
- [ ] Run gofmt, focused VM tests, and go test ./...; record actual execution.
- [x] Inspect push CI: Go CI run 50385831902 and Runner Diagnostic run 50385831885 failed with `steps=null`; no validation steps ran. Classified as recurring CI/Runner infrastructure failure and non-blocking.
