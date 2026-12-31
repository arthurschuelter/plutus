# Plutus To-Do

## Next Up
- [ ] Privacy stuff *(original item)*
  - [ ] Decide on the access model: single local user vs. multi-user with authentication
  - [ ] Protect user data so `?user=<id>` cannot be used to read or edit someone else's portfolio
  - [ ] Avoid storing personal assets/users in committed files (keep demo data separate)
- [ ] Remove assets from the TUI/API (adding works: `POST /assets`, Holdings `a`)
- [ ] Create users from the API (today: SQL)
- [ ] Transaction history: `GET /transactions?user=<id>` and a TUI screen showing buy/sell/adjust entries
- [ ] Validation and error UX: consistent API error payloads/status codes, inline TUI validation, clear server error messages
- [ ] Fetch brapi.dev prices once a day while the API keeps running (today: at startup, for assets not fetched in the last 24h, and with `make refresh`)

## Later / Ideas
- [ ] Rebalancing suggestions: show how much to buy/sell per asset to match profile targets
- [ ] Performance tracking: portfolio value over time, returns, and contribution history
  - [x] Daily value and contribution history with a TUI Growth screen
  - [ ] Time-weighted or annualized returns
  - [ ] Count dividends as asset growth once dividend tracking lands
- [ ] Dividends and income tracking (FIIs, stocks, fixed income), including taxes
- [ ] Import/export assets and transactions (CSV, JSON) and database backup/restore
- [ ] Search, sort, and filtering on asset and transaction lists
- [ ] Integration tests against a real PostgreSQL instance in CI
- [ ] Documentation: README setup/run instructions, API reference, and architecture notes
- [ ] Observability: structured logging and request logging for the API
