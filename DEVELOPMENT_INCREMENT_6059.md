# Development Increment 6059

Fixed a PDF color-space lookup stream boundary bug: the decoder previously accepted payload bytes immediately followed by `endstream`, despite the existing boundary regression expecting an EOL separator. It now requires LF, CR, or CRLF between the exact `/Length` payload and `endstream`; the separator remains outside the payload length.

Added `TestPDFColorSpaceLookupStreamEndstreamBoundaries` for LF/CR/CRLF separators, missing separator, an `endstreamX` token suffix, trailing non-trivia bytes, and a valid trailing comment.

Focused validation:
`go test ./render -run '^(TestPDFColorSpaceLookupStreamBoundaries|TestPDFColorSpaceLookupStreamEndstreamBoundaries)$' -count=1`

Local validation is pending. The inspected root `debug.log` is stale Increment 6005 output and does not validate this change.

The endstream boundary table uses actual LF/CR/CRLF bytes in its Go string fixtures (not literal backslash sequences). The decoder also now propagates context cancellation returned while scanning trailing trivia instead of converting it to ErrInvalidOptions.
