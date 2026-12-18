

### Increment 98 — repeated empty BOS end-boundary references

- Added two distinct array records that reference the same zero-length boundary at the object-table end.
- Asserted both nodes materialize empty, the following sibling integer 73 is preserved, and mutating one node's child slice does not affect the other.
- Test commit: `9e3fb9eedc52f4919502642fbfbcd863da186aee`; plan: `docs/plans/2026-12-18-parser-coverage-increment-98.md`.
- Test execution and Lexer/Parser coverprofiles remain pending; 100.0% statement coverage is not measured or accepted.
