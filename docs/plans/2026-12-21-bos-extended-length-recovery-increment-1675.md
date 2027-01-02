# Increment 1675 — BOS extended-length recovery parity

## Scope
Ensure extended-length boundary errors recover identically through incremental `Next()` and aggregate `All()`, including stable EOF and exact token spans.

## Checklist
- [x] Reuse the existing extended-length integer boundary matrix across endian and BOS type variants.
- [x] Assert resumed `All()` recovers the trailing name with exact offset/line/column and stable EOF.
- [ ] Run gofmt and focused extended-length recovery tests.
- [ ] Run full tests, race, fuzz, vet, and configured Lexer/Parser coverage gates.
- [ ] Inspect hosted CI and repair evidenced failures.

## Status
Test changes committed directly to `main` in `887b3d7`. Hosted validation pending; local Go execution unavailable in this session.
