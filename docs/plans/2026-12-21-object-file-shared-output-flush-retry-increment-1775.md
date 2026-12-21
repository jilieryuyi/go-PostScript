# Increment 1775 — retry shared output Flush before input drain

## Goal
Verify retry semantics for a shared ReadWrite endpoint when its output Flush publishes staged bytes but reports a transient error.

## Coverage
- The first output Flush publishes staged bytes and returns an error.
- The failed Flush must short-circuit before input draining, preserving the input state and readable bytes.
- A later successful Flush publishes additional staged output and drains all readable data through EOF.
- Verify no readable/staged bytes remain, EOF is latched, BytesAvailable returns -1, and subsequent Read returns io.EOF.
- Reuse sharedFlushAppendStream and object/object_test.go.

## Validation
- [ ] gofmt
- [ ] go test ./object
- [ ] go test ./...
- [ ] go test -race ./...
- [ ] configured fuzz, Vet, and coverage gates
- [ ] GitHub Actions CI

## CI
- Source commit: 11d7bfbba96fe1bbf51b524de9a4f286d53f9042.
- Go CI #5138 / run 50834429531 is queued. Earlier runs #5137 and prior were queued at latest inspection.

## File organization
- Test remains in object/object_test.go beside related File Flush state-machine cases.
