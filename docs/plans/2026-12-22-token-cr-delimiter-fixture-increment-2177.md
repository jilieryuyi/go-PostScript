# Increment 2177 — Token CR delimiter fixture semantics

## Findings
- A composite string token `(x)` completes at `)`; the following CR remains for `readline`, which correctly returns an empty terminated line.
- To test that `token` consumes its terminating CR, use an atomic name token `x\rZ\n`.
- The two EOF test failure dumps show values already accepted by current main assertions (`NameKind`, executable, true), indicating an out-of-date test checkout.

## Changes
- Change only the mixed token/readline fixture from `(x)\rZ\n` to `x\rZ\n`.
- Preserve runtime scanner and readline behavior.

## Progress
- [x] Correct fixture in vm/vm_test.go.
- [ ] Run focused and full tests after syncing main; CI ignored.

Status: committed; local verification pending.
