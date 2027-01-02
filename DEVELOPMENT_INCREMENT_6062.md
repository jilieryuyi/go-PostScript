# Development Increment 6062

Hardened PDF stream-dictionary lexical scanning by tracking the array nesting depth at each dictionary opening. A dictionary may close only at the same array depth at which it opened. This rejects malformed nested dictionaries that close while an array opened inside them remains unclosed, while preserving valid nested dictionaries contained in an outer array.

Regression coverage was added to `render/pdf_devicen_test.go` for the malformed nested-array/dictionary sequence. Existing valid nested-dictionary-in-array coverage remains in place.

- Production commit: `6b7fcb79dc6029f1e74a8c99bcec2a6bde94cf3f`
- Test commit: `f9dbef58b15f0fe1a1c85632cf61d55a756a9af4`
- Focused test command: `go test ./render -run '^TestPDFStreamKeywordIgnoresDictionaryPayloadDelimiters$' -count=1`
- Tests were not run in this environment. The root `debug.log` still contains Increment 6005 output and is not evidence for this change.
