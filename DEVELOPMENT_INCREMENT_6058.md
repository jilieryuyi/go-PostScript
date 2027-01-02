# Development Increment 6058

Added PDF literal-string lexical regressions for an octal-escaped closing parenthesis, an unterminated literal string, and a trailing/dangling backslash escape. The valid octal case verifies that the encoded closing parenthesis does not terminate the string; malformed cases must return ErrInvalidOptions rather than scanning into the stream dictionary as if the string had ended.

Focused validation:
`go test ./render -run '^TestPDFStreamKeywordIgnoresDictionaryPayloadDelimiters$' -count=1`

Local validation is pending. The root `debug.log` still contains the historical Increment 6005 output and does not validate this increment.
