# Increment 4426 — exercise top-level PDF stream filter detection

- **Status:** PARTIAL; regression tests committed, execution pending.
- The user reports `go test ./... -json -timeout=300s` passes on the preceding main revision (`de26037a3efc5cf0a56615d900bee5cb1929e70f)), validating the Increment 4425 production fix in their working tree.
- Added two cases to `TestValidatePDFResourceObjectTypes`:
  - An unfiltered content stream whose `/Length` includes its terminal EOL remains accepted when a nested metadata dictionary contains a `/Filter` key. This protects the intended compatibility path from false positives in nested dictionaries.
  - A stream with a top-level `/Filter` key and the same EOL-inclusive length is rejected. This proves the compatibility exception is disabled for genuinely filtered streams.
- The test helper updates subsequent object offsets when the mutated object dictionary changes size, keeping the fixture's object table coherent.
- No production code changed in this increment.
- **Verification:** The full-suite pass is user-reported for the preceding revision. The two newly added regression cases have not yet been executed in this environment; local Go execution remains unavailable.
- **Next:** run the focused resource-object test and full suite on this commit. If green, continue with stream EOL variants and strict decoded Flate payload boundary checks.
