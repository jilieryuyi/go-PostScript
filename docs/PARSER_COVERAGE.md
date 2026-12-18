

### Increment 97 — nested empty BOS boundary reference

- Added a nested zero-length array reference with offset exactly equal to the object-table length, followed by a sibling integer in the parent range.
- Asserted that the nested node is empty and the following integer (73) is preserved.
- Test commit: `131fdd503b047b291d8bbf11f047e4701f36ae64`; plan: `docs/plans/2026-12-18-parser-coverage-increment-97.md`.
- Test execution and Lexer/Parser coverprofiles remain pending; 100.0% statement coverage is not measured or accepted.


### Increment 97 — exact CI evidence

- Go CI Run `50288226051` (#1611), Job `155111486061`: failure; Jobs API returned `steps=null`, `logs_url=null`; separate steps query returned an empty list.
- Runner Diagnostic Run `50288226007` (#1225), Job `155111485104`: failure; Jobs API returned `steps=null`, `logs_url=null`; separate steps query returned an empty list.
- No Go test output or coverage artifact is available. The regression remains execution-unverified; Parser/Lexer 100.0% statement coverage remains unmeasured and unaccepted.
