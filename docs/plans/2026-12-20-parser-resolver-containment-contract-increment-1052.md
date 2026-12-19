# Increment 1052 — Resolver panic containment helper contract

Date: 2026-12-20
Branch: `main`
Base: `7909df39185ad32a3090be411c28d90661572fcc`

## Goal

Test the private `resolveSystemName` boundary directly so its return-value contract is explicit for successful resolution, misses, callback panics, and a nil resolver. Existing Parser integration tests remain authoritative for Parse caching and caller-visible behavior.

## Checklist

- [x] Archive this plan before implementation.
- [ ] Add one consolidated test to the existing `parser/parser_test.go`; do not create another test file.
- [ ] Verify successful hits return the canonical name and found=true with nil error.
- [ ] Verify misses discard candidate names and return found=false with nil error.
- [ ] Verify callback panics become `*ResolverPanicError`, preserve the panic value, and return empty name/false.
- [ ] Verify a nil resolver panic is contained rather than escaping the helper.
- [ ] Inspect the queued Go CI and Runner Diagnostic again; capture any available job steps/logs.
- [ ] Update the plan, development plan, status, and log with exact implementation and CI evidence.

## Guardrails

- No production-code change unless a test exposes a real contract defect.
- Keep all Parser tests consolidated in `parser/parser_test.go`.
- Do not claim tests, race, fuzz, vet, formatting, or coverage passed without executable CI evidence.
