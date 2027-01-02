# Development Increment 6065

## PDF dictionary validation

Fixed a fail-open path in the shared PDF dictionary key lookup helpers. Previously, `countPDFDictionaryKeys` and `findUniquePDFDictionaryValueStart` discarded the scanner's validity result and could expose keys found before a malformed trailing token or unclosed container. Key counts now return zero for malformed dictionaries, and unique-value lookup fails unless the complete scan is valid.

Added focused regression coverage for valid explicit dictionaries, valid extracted dictionary bodies, unterminated outer dictionaries, unterminated literal strings, invalid hexadecimal strings, and unmatched array closes.

The root `debug.log` was inspected but is stale (Increment 6005), so it does not verify this change. Local Go tests were not run in this environment.
