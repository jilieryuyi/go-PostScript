# Increment 1685 — Mixed token/readline CR pushback continuity

Date: 2026-12-21
Branch: `main`
Base: `65435d2d4e2eaa8a52c0d7116007bc736d649d8d`

## Goal
Verify that `token` and `readline` preserve the shared file position when CR handling requires one-byte pushback or consumes a token delimiter.

## Scope
- Cover `readline` seeing bare CR and pushing its lookahead byte back for the next `token`.
- Cover `token` consuming CR as an atomic-token delimiter before the next `readline`.
- Assert exact returned names/strings, success flags, and open-file lifecycle.

## Checklist
- [x] Add both operation orders to `vm/vm_test.go`.
- [x] Reuse existing VM test file; no standalone test file.
- [ ] Run gofmt and focused VM tests.
- [ ] Run full tests, race, configured fuzz jobs, Vet, and Lexer/Parser coverage gates.
- [ ] Reconcile hosted CI and repair evidenced failures.

## Guardrails
- Preserve one-byte pushback semantics in `object.File`.
- Do not consume bytes beyond the operator's documented delimiter rules.
- Do not mark test gates complete without execution evidence.
