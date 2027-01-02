# Development Increment 6057

Extended the PDF stream-dictionary lexical regression table with three valid boundary cases: a literal string using a backslash followed by a bare CR line continuation, a comment terminated by LF, and a nested array containing a nested dictionary. These complement the existing CR/CRLF comment and string-continuation cases, and the nested-array case ensures inner dictionary delimiters do not terminate the outer stream dictionary.

Focused validation:
`go test ./render -run '^TestPDFStreamKeywordIgnoresDictionaryPayloadDelimiters$' -count=1`

Local validation is pending. The root `debug.log` is still the historical Increment 6005 output and does not validate this increment.
