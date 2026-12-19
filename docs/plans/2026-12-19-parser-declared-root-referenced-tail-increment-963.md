# Parser declared-root referenced-tail fixture alignment — Increment 963

## Evidence

- Increment 909 deliberately added resolver-free validation for every decoded BOS object record, including records not reachable from declared roots.
- The current Parser implementation still validates orphan atomic records with `binaryObjectNodeWithResolverBudget(..., nil, ...)` before materializing declared roots.
- `FuzzParseBOSDeclaredRootReferencedTailIsolation` currently appends a reserved Type 7 record after the referenced range and expects the parse to succeed. That fixture conflicts with the all-record preflight contract: the record is unreachable from the declared root but is still required to be structurally valid.
- Increment 962 CI is green on formatting, all three fuzz jobs, and Vet; the full test step, 100% Lexer/Parser coverage gate, and Race detector still fail. The available workflow metadata does not expose the exact failure output, so this increment is scoped to the deterministic fixture/contract mismatch established by source inspection.

## Scope

- Continue directly on `main`.
- Update only the existing `parser/parser_test.go` fixture and its explanatory comment.
- Replace the unreachable reserved/malformed atomic record with a valid atomic record while keeping it outside the declared root's referenced range.
- Preserve the assertion that unreachable records are not added to the returned AST.
- Do not change production code and do not add a test file.

## Checklist

- [x] Archive this plan before implementation.
- [x] Aligned the unreachable-tail fixture with the all-record structural preflight contract by using a valid integer record outside the referenced range.
- [x] Kept the regression in `parser/parser_test.go`.
- [x] Updated the plan, status, and development log incrementally.
- [ ] Observe fresh CI; report test, coverage, fuzz, race, and Vet results independently.

## Implementation

- Test-only change committed as `ed27044` (`test(parser): align referenced tail with BOS preflight`).
- No production code changed and no new test file added.
- Runtime behavior remains to be checked by fresh CI; no test-pass claim is made.

## Acceptance

- The fuzz seed for the valid referenced-tail case uses a structurally valid unreachable record.
- The declared root still materializes only its referenced payload.
- Invalid references continue to report the existing range/metadata diagnostics.
- No new test file is introduced.
