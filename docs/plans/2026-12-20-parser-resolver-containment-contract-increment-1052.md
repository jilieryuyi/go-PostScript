# Increment 1052 — Resolver panic containment helper contract

Date: 2026-12-20
Branch: `main`
Base: `7909df39185ad32a3090be411c28d90661572fcc`

## Goal

Test the private `resolveSystemName` boundary directly so its return-value contract is explicit for successful resolution, misses, callback panics, and a nil resolver. Existing Parser integration tests remain authoritative for Parse caching and caller-visible behavior.

## Checklist

- [x] Archive this plan before implementation.
- [x] Add one consolidated test to the existing `parser/parser_test.go`; no new test file.
- [x] Verify successful hits return the canonical name and found=true with nil error.
- [x] Verify the helper preserves the Resolver's candidate name and found=false status on misses; higher-level Parser miss behavior remains covered by existing integration tests.
- [x] Verify callback panics become `*ResolverPanicError`, preserve the panic value, and return empty name/false.
- [x] Verify a nil resolver panic is contained rather than escaping the helper.
- [x] Re-inspect Go CI #3145 and Runner Diagnostic #2759: Go CI still exposes no allocated jobs; Runner Diagnostic remains queued with no steps/logs.
- [x] Update the plan, development plan, status, and log with implementation commits and exact pending CI state.

## Guardrails

- No production-code change unless a test exposes a real contract defect.
- Keep all Parser tests consolidated in `parser/parser_test.go`.
- Do not claim tests, race, fuzz, vet, formatting, or coverage passed without executable CI evidence.
