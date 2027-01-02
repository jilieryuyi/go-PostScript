# Development Plan Increment 6071

Make same-name EPS/PDF reference extraction identify stream filters from actual top-level PDF dictionary entries. Ignore misleading `/Filter` text in strings, comments, and nested dictionaries, and preserve strict handling of duplicate or unsupported filter entries.
