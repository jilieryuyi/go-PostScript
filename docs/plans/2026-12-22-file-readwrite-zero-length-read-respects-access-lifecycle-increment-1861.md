# Increment 1861 — zero-length Read preserves access and lifecycle errors

## Goal
Ensure the zero-length Read fast path remains a no-op only after normal File validation. Empty buffers must not bypass closed-file or directional-access errors.

## Coverage
- Extend the existing directional-access test in object/object_test.go: Read(nil) on FileWriteOnly must still return the not-readable error.
- Extend the existing lifecycle test: Read(nil) after Close must still return the closed-file error.
- Keep assertions on the established error text and avoid adding a new test file or fixture.

## Progress
- [x] Extend `TestFileObjectEnforcesDirectionalAccess` to assert `Read(nil)` still rejects FileWriteOnly.
- [x] Extend `TestFileObjectAccessAndLifecycle` to assert `Read(nil)` after Close still reports the closed-file error.
- [ ] Run gofmt, focused/full tests, Race, configured Fuzz, Vet, coverage gates, and hosted CI; repair failures.

Status: planned; implementation pending.
