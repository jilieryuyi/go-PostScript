# Development Plan Delta — Increment 6049

Harden PDF Indexed lookup stream parsing by replacing raw delimiter/keyword substring searches with lexical recognition of the outer stream dictionary and its following `stream` token. Preserve the existing direct `/Length`, EOL, endstream, filter, and decompression validation. Regression coverage includes nested dictionaries, comments, literal strings, hexadecimal strings, and malformed nesting.

Validation remains local-pending. Run:
`go test ./render -run '^(TestPDFColorSpaceLookupStreamBoundaries|TestPDFStreamKeywordIgnoresDictionaryPayloadDelimiters)$' -count=1`
