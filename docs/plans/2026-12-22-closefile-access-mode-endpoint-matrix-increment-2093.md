# Increment 2093 — closefile access-mode and optional endpoint matrix

## Scope
Cover the VM closefile contract across access modes and optional host endpoint capabilities.

## Changes
- Add table-driven cases to `vm/vm_test.go` for read-only, write-only, and read-write files.
- Use ordinary reader/writer endpoints that do not implement `Flush()`.
- Include a read-only case with no optional `io.Closer`.
- Verify initial capabilities, successful closefile, preserved lower stack sentinel, revoked read/write capabilities, and host close call counts.
- Verify an empty-stack closefile attempt cannot touch the host closer.
- No production changes and no new test file.

## Validation
- [x] Regression assertions authored.
- [ ] Focused/full Go tests, Race, configured Fuzz, Vet, coverage, and hosted CI terminal validation pending.
- Source commit: `deb7880ab2520dd9eb9a0028beaa17199bc99cb6`.

## Status
Regression authoring complete; runtime and hosted CI validation pending.
