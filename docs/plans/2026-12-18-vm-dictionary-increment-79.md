# VM dictionary lookup and mutation increment 79

Date: 2026-12-18

## Goal

Complete two core dictionary operators and correct executable-name dispatch so user dictionary definitions shadow built-in operators, as required by PostScript's dictionary-based dynamic lookup.

## Implementation

- Resolve executable names through DictionaryStack before falling back to the built-in OperatorRegistry.
- Add DictionaryStack.Find to return the nearest dictionary containing a key.
- Implement `store`: update the nearest existing definition; if absent, define in the current dictionary.
- Implement `where`: return the nearest containing dictionary and true, or false when absent.
- Keep tests consolidated in `vm/vm_test.go`.

## Increment tasks

- [x] P79-01: Change executable-name resolution to dictionary-first, operator-fallback order.
- [x] P79-02: Add nearest-definition DictionaryStack.Find.
- [x] P79-03: Implement store with existing-definition update and current-dictionary fallback.
- [x] P79-04: Implement where with dictionary/boolean or false result.
- [x] P79-05: Add tests for outer-scope update, missing-key definition, nearest dictionary, and false result.
- [x] P79-06: Add interpreter regression proving a user definition shadows a built-in operator.
- [ ] P79-07: Run gofmt, go test ./..., race, vet, and targeted fuzz tests.
- [ ] P79-08: Inspect Go CI / Runner Diagnostic; infrastructure failures do not block further implementation.
- [ ] P79-09: Generate real Lexer / Parser coverprofiles and reach 100.0% statement coverage before acceptance.

## Validation and limitations

- Changes are committed directly to main.
- Go CI run `50270149860` and Runner Diagnostic `50270149907` failed before job startup (`runner_id: 0`, `steps: []`). This indicates runner infrastructure failure, not a test assertion failure. No local Go execution is available through the current GitHub integration; tests, formatting, race, vet, fuzz, and coverage are not claimed as passed.
- This increment does not yet bootstrap systemdict/userdict, implement bind/access checks, or provide full PLRM dictionary semantics.
- Lexer / Parser 100.0% statement coverage remains pending real profile evidence.

## Completion

Implementation tasks P79-01 through P79-06 are complete. Validation and coverage acceptance remain pending.
