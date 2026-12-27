# Plutus To-Do

## Done

### Portfolio & Data
- [x] Portfolio categories: BR Stocks, ETFs, FIIs, International Stocks, Crypto
- [x] PostgreSQL persistence with goose migrations and Docker Compose dev database
- [x] Seeded users and demo portfolio
- [x] Investor profiles with allocation targets (conservative, balanced, aggressive) persisted per user

### API
- [x] `GET /assets`, `PATCH /assets`, `GET /users`, `PATCH /users`, `GET /symbols`
- [x] Asset editing: quantity, invested value (`totalCost`), price, average price
- [x] Transactional edits recorded as `buy`, `sell`, and `adjust` transactions
- [x] Fixed-income liquidation via `PATCH /assets` with `{"liquidate":true}`
- [x] Shared JSON response helper (`internal/api/response`) with unit tests
- [x] CI: golangci-lint, `go test -race ./...`, `go build ./...`

### TUI
- [x] Bubble Tea TUI (`tui.New`) with main menu, stocks, allocation, and user screens
- [x] Allocation screen with actual vs. target percentages
- [x] Allocation detail screen with a Target Share column (`100% / number of assets`)
- [x] Asset edit screen for quantity, invested value, price, and average price (`Tab` to switch fields)
- [x] Fixed-income liquidation flow (`l`, confirm with `Enter`, cancel with `Esc`)
- [x] Investor profile display and selection per user
- [x] English and Brazilian Portuguese localization (EN / PT-BR)

## Next Up
- [ ] Privacy stuff *(original item)*
  - [ ] Decide on the access model: single local user vs. multi-user with authentication
  - [ ] Protect user data so `?user=<id>` cannot be used to read or edit someone else's portfolio
  - [ ] Avoid storing personal assets/users in committed files (keep demo data separate)
- [ ] Add and remove assets from the TUI/API, not just edit existing holdings
- [ ] Transaction history: `GET /transactions?user=<id>` and a TUI screen showing buy/sell/adjust entries
- [ ] Validation and error UX: consistent API error payloads/status codes, inline TUI validation, clear server error messages
- [ ] Price and symbol refresh: manual refresh key in the TUI, cache invalidation, graceful fallback when the price provider fails
- [ ] Replace `cache.json` with an actual cache (Redis)
  - [x] Add Redis service and cache symbol quotes for `GET /symbols` with a Postgres fallback
  - [ ] Remove the `cache.json` dependency from daily price sync once quotes come from a provider

## Later / Ideas
- [ ] Rebalancing suggestions: show how much to buy/sell per asset to match profile targets
- [ ] Performance tracking: portfolio value over time, returns, and contribution history
- [ ] Dividends and income tracking (FIIs, stocks, fixed income), including taxes
- [ ] Import/export assets and transactions (CSV, JSON) and database backup/restore
- [ ] Search, sort, and filtering on asset and transaction lists
- [ ] Integration tests against a real PostgreSQL instance in CI
- [ ] Documentation: README setup/run instructions, API reference, and architecture notes
- [ ] Observability: structured logging and request logging for the API
