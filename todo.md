# Plutus To-Do

## Next Up
- [ ] Privacy stuff *(original item)*
  - [ ] Decide on the access model: single local user vs. multi-user with authentication
  - [ ] Protect user data so `?user=<id>` cannot be used to read or edit someone else's portfolio
  - [ ] Avoid storing personal assets/users in committed files (keep demo data separate)
- [ ] Assets from the TUI/API
  - [x] Add a purchase: `POST /assets`, Holdings `a`, with suggestions from known assets
  - [x] Known assets: `GET /assets/known`
  - [ ] Remove assets
- [ ] Create users from the API (today: SQL)
- [ ] Allocation
  - [x] ETFs count toward what they hold (exposure per asset; the ETF group and target are gone)
  - [x] Navigate the assets of a group, with quantity × price = value for the focused one
  - [x] A Treasure group of its own, split out of Fixed Income, with its own profile target (government-bond ETFs count toward it)
  - [x] Still show how much is in ETFs in total: Allocation `t` toggles to By type, comparing ETFs with stocks, FIIs and the rest
  - [ ] Change an existing ETF's exposure from the TUI/API (today: SQL)
- [ ] Transaction history: `GET /transactions?user=<id>` and a TUI screen showing buy/sell/adjust entries
- [ ] Validation and error UX
  - [x] Friendly TUI message when the API is not running, with `r` to retry
  - [x] Inline validation on the add asset form
  - [ ] Consistent API error payloads and status codes
- [ ] Prices from brapi.dev
  - [x] At startup, fetch only assets not fetched in the last 24h; `make refresh` forces all
  - [x] Redis is the only price cache; startup log shows the last fetch date and hour
  - [ ] Fetch once a day while the API keeps running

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
- [ ] Documentation
  - [x] README: setup and how to run
  - [x] API guides (PDF) for growth tracking and adding a stock, in `docs/guides/`
  - [ ] Full API reference and architecture notes
- [ ] Observability: structured logging and request logging for the API
