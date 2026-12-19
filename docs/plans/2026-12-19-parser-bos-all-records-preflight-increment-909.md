# Increment 909 — Validate every BOS object record before AST construction

Date: 2026-12-19
Branch: main
Module: parser

## Goal
Close a Parser validation gap where malformed records outside the top-level reachable object graph can remain unchecked in externally constructed BinaryObjectSequence payloads.

## Scope
- Preflight every object record before invoking Resolver callbacks or constructing AST nodes.
- Validate atomic records using the existing record materializer in resolver-free mode.
- Validate array-reference payload type, declared length, non-negative offset/length, and bounds without recursively expanding every orphan array.
- Retain the existing recursive preflight for top-level reachable arrays, including cycle and depth handling.
- Add grouped regressions for malformed unreachable atom and malformed unreachable array records; assert Resolver callbacks are not invoked.
- Update plan and DEVELOPMENT_STATUS.md.

## Acceptance
- [x] Plan archived before implementation.
- [ ] Every BOS record receives resolver-free direct validation before AST construction.
- [ ] Unreachable malformed atom and array records are rejected.
- [ ] Tests remain grouped in parser/parser_test.go.
- [ ] Go formatting/tests/race status recorded honestly.
- [ ] CI outcome recorded; infrastructure failures do not block development.

## Completion
- Production implementation: pending.
- Regression source: pending.
- Runtime validation: pending.
