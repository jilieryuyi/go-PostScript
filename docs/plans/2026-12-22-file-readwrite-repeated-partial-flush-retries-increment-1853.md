# Increment 1853 — repeated partial shared Flush retries

## Goal
Exercise multiple consecutive partial Flush failures on one shared ReadWrite endpoint and ensure each retry exposes only the next staged suffix, without duplicate or lost bytes.

## Coverage
- Reuse the sharedFlushAppendStream helper and object/object_test.go.
- Repeatedly publish one byte per failed Flush, reading each published byte and observing EOF between attempts.
- Finish with a successful Flush and verify the stream consumed the exact sequence `oldnew` once, with no staged or readable bytes remaining.
- Preserve existing helper defaults and production behavior.

## Progress
- [x] Add regression for two consecutive partial failures followed by a successful retry.
- [x] Track bytes consumed by the shared test stream and assert exact-once delivery.
- [ ] Run gofmt and focused/full Go tests.
- [ ] Run Race, configured Fuzz, Vet, coverage gates, and hosted CI.

Status: regression coverage committed; validation pending.
