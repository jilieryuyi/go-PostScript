# Development Increment 6055

Hardened PDF stream-dictionary scanning of hexadecimal strings. The scanner now accepts only hexadecimal digits and PDF whitespace between the opening and closing angle brackets, rejecting malformed payload bytes rather than silently treating them as part of a valid hex string.

Regression coverage adds invalid hexadecimal digits and a nested opening angle bracket inside a hex string. Existing valid hex-string delimiter-skipping coverage remains intact.

Focused validation:
`go test ./render -run '^TestPDFStreamKeywordIgnoresDictionaryPayloadDelimiters$' -count=1`

Local validation is pending; the repository's root `debug.log` still contains an older Increment 6005 test run and does not validate this change.
