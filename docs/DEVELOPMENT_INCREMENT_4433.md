# Increment 4433 — scope PDF Flate lengths to the stream dictionary

- **Status:** IMPLEMENTED; runtime verification pending.
- **Baseline validation:** the user reports `go test ./... -json -timeout=300s` passed on Increment 4432 HEAD `01ec463fd6532cdb2eb7dd5e33c08f40abc385b5`. This result predates the changes in this increment.
- **Audit finding:** Increment 4432 made `/Length` lookup syntax-aware, but syntax visibility alone does not establish that a name is a key in the stream dictionary. A `/Length` inside a nested Metadata dictionary could still be counted as a stream length or selected by the Flate decoder.
- Changed `findPDFLengthIndex` to accept an occurrence only when the top-level dictionary-key parser observes the key count increase at that exact token. This excludes nested dictionary keys and name-value occurrences while preserving comment/string filtering.
- Changed stream-length validation to require exactly one top-level `/Length` key and to use the same top-level key locator as Flate decoding.
- Added a positive regression where a valid top-level image `/Length` coexists with a nested Metadata `/Length` decoy.
- Added a negative regression where the nested Metadata `/Length` is the only occurrence; it must not satisfy the stream dictionary requirement.
- No compatibility relaxation was introduced. Direct integer length parsing, exact payload boundaries, endstream token checks, and trailing Flate-byte rejection remain in place.
- **Commits:** `3975f82a601ac019c74a0172d4fd92587cb7466d` (production parser), `fe882707954aa4dab41ce74b7c914a8122581dc9` (nested-key positive regression), `c2066e3b424f134f945ef674b3fd107a4826011d` (nested-only negative regression).
- **Validation:** no local Go tests were run in this environment; repository cloning remains blocked by DNS resolution for github.com. Run `go test ./render -run '^TestValidatePDFResourceObjectTypes$' -count=1` followed by `go test ./... -json -timeout=300s` on the latest main.
- **Next:** after the focused and full-suite checks pass, continue auditing PDF stream dictionary key/value parsing, especially indirect lengths and malformed nested structures, without accepting unsupported forms.
