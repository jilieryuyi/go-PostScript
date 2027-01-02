# Development Plan Increment 6060

Continue hardening PDF stream parsing with bounded, cancellation-aware lexical scanning. Increment 6060 closes the short-input cancellation gap in `skipPDFTriviaContext`. Next validation should run the focused scanner tests locally and continue exercising real `/eps` source files against same-name PDF/SVG/PNG references where applicable. Do not remove large PostScript sample assets merely because GitHub recommends files remain below 50 MB.
