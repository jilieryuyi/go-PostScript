# Increment 2347 — BytesAvailable with shared partial-write pushback

## Goal
Cover the interaction between a queued wrapper-level pushback byte and bytes committed by a shared ReadWrite endpoint when the write is partial and returns an error.

## Scope
- Module: object.
- Keep regression coverage in the existing object/object_test.go.
- No production change unless the regression exposes a concrete defect.
- CI results are intentionally ignored.

## Implementation
- Extend TestFileBytesAvailableSharedEndpointPartialWriteError.
- Read the original shared stream and queue its last byte with UnreadByte.
- Perform a partial shared write that commits two bytes and returns the configured writer error.
- Verify BytesAvailable reports three bytes (one queued byte plus two committed bytes).
- Verify the next read returns the bytes in order (dne), then availability becomes zero and finally -1 after EOF observation.

## Status
- [x] Regression added to existing object test file.
- [x] Static review of the expected pushback/write/read ordering completed.
- [x] Development plan, status, and log updated.
- [ ] Focused Go test execution pending.
- [ ] go test ./object -count=1 pending.
- [ ] go test ./... -count=1 -v -timeout 10s pending.

## Validation limitation
The connected GitHub repository interface can edit and inspect repository files but does not provide a local Go shell. No runtime test pass is claimed. CI outcomes are ignored per the project instruction.

## Commit
b2ce5a1caa507679d4458b084ddcf22c1a01e44e
