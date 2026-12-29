# Coding Standards

Rules that code in this repository follows. Code review checks every change against them.

## Portfolio data

### Assets without a symbol are skipped before symbol-based work

Fixed-income and other holdings can have an empty or whitespace-only symbol. Any code that fetches quotes, looks up prices, or otherwise keys on an asset's symbol must skip such assets first, and should compare symbols through the normalized form `portfolio.Asset` provides rather than trimming and upper-casing ad hoc at each call site.

### The TUI gets portfolio data only through the API

The terminal UI reads assets, users, and quotes by calling the API. It never loads portfolio data from local files such as JSON on disk, so the API stays the single source of truth.

## API

### Handlers respond through the shared response helper

HTTP handlers write JSON responses with `internal/api/response` rather than encoding JSON to the `http.ResponseWriter` themselves, so content type and encode-error handling stay consistent across endpoints.

### A cache outage never fails a request or startup

Redis is an optimization, not a dependency. When the cache cannot be reached or returns an error, reads fall back to the database and the error is only logged; the server still starts without a cache connection.

## Maintaining this file

A rule belongs here only when it covers a mistake that actually happened in this repository, such as a fix commit, a review finding the author fixed, or a cleanup that removed the pattern, and no linter, type check, or CI job already catches it. When a new case of an existing rule turns up, widen that rule instead of adding one beside it. Once a check enforces a rule, remove the rule from this file.
