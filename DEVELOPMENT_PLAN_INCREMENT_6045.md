# Development plan delta — Increment 6045

The next PDF reference-parser hardening increment decodes hexadecimal escapes in PDF name tokens before matching /Length and recognizes all six PDF whitespace bytes (NUL, HT, LF, FF, CR, SP). Regression coverage includes escaped names, escaped duplicate keys, and whitespace handling.

Validation remains pending locally; run the focused command recorded in DEVELOPMENT_INCREMENT_6045.md.
