---
title: Portfolio Growth History - Plan
type: feat
date: 2026-12-31
artifact_contract: ce-unified-plan/v1
product_contract_source: ce-plan-bootstrap
execution: code
---

# Portfolio Growth History - Plan

## Goal Capsule

- **Objective:** You can open a Growth page in the Plutus TUI and see how your portfolio has grown over a chosen period, with the change split into money you put in and what your assets earned.
- **Means:** The API records one daily snapshot per user of portfolio value and net contributions (KTD1, KTD2), serves it from a history endpoint (KTD5), and the TUI charts it on a new screen (KTD6).
- **Authority:** The Product Contract requirements win on behavior. Key Technical Decisions win on mechanism within those requirements. Units add only file-level detail.
- **Execution profile:** One pull request containing every unit. No part needs to reach production ahead of the rest.
- **Stop conditions:** Stop and ask if a snapshot cannot be valued with the same price rule the TUI uses today, or if the migration would need to change an existing table.
- **Finishing:** `ce-work` implements and verifies the units locally. The user reviews the change and decides when to commit and push.

---

## Product Contract

### Summary

Add a daily history of each user's portfolio value and net contributions, recorded by the API and exposed through a new endpoint. Add a Growth screen to the TUI that charts value against contributions and, for a chosen range, splits the change into new investment and asset growth.

### Problem Frame

Plutus only shows the portfolio as it is right now. The overview reports total value, invested amount and gain, but nothing about the past, so there is no way to tell whether the portfolio grew this month or this year. A growing total alone is also misleading for someone who contributes monthly. Most of the increase may be their own deposits, not returns. To judge "how am I doing", the user needs history, and the history must keep contributions apart from market performance.

The backend already stores transactions with timestamps and daily close prices. Prices exist only for days the API happened to run, so history cannot be rebuilt reliably from the past. It has to be recorded from now on.

### Requirements

**History recording**

- R1. The API stores at most one history point per user per calendar day, holding the portfolio's total value and net contributions as of that moment. A later recording on the same day replaces the earlier one.
- R2. A history point is recorded for every user when the API starts and for the affected user after every successful asset edit.
- R3. Net contributions count actual cash moved: a buy adds what it cost including fees, a sale subtracts its proceeds, and an invested-amount or average-price correction adds its adjustment amount. Dividends, standalone fees, splits and fixed-income price updates do not change contributions.
- R4. Total value uses the same rule the TUI overview uses today: latest stored price times quantity, falling back to average cost, then total cost.
- R5. A failure to record a history point never fails the API start or the asset edit that triggered it. It is logged.

**History API**

- R6. `GET /history?user=<id>` returns that user's history points in date order. It resolves the user like the other endpoints do, including the empty-user default and a 404 for an unknown user.

**Growth screen**

- R7. The TUI has a Growth entry in the sidebar that opens a Growth screen, in both English and Brazilian Portuguese.
- R8. The screen offers four ranges: 1 month, 6 months, 1 year and all. The selected range is changed with the keyboard, and the default is all.
- R9. For the selected range, the screen shows the change in value, split into new investment (change in net contributions) and asset growth (change in value minus new investment), each in reais. Asset growth also shows a percentage.
- R10. The screen charts total value and net contributions over the range as two series. A day without a history point carries the previous point's values forward.
- R11. The screen fits and stays readable at 80x24 and follows the visual system in `DESIGN.md`.
- R12. With no history the screen says history starts being recorded today. With one point it shows the summary and no chart.

### Acceptance Examples

- AE1. **Covers R3, R9.**
  - **Given:** At the start of a range, value is R$ 10.000 and contributions are R$ 9.000.
  - **When:** The user buys R$ 1.000 more, and the market adds R$ 500.
  - **Then:** New investment shows R$ 1.000, asset growth shows R$ 500, and the value change shows R$ 1.500.
- AE2. **Covers R3, R9.**
  - **Given:** A holding is worth R$ 2.000, and the user sells all of it.
  - **When:** The proceeds are R$ 2.000.
  - **Then:** Contributions and value both drop by R$ 2.000, and asset growth for that day is zero. The sale does not show up as a loss.
- AE3. **Covers R8, R9.**
  - **Given:** The selected range is all.
  - **Then:** The baseline is zero value and zero contributions. New investment equals current net contributions, and asset growth equals value minus contributions.
- AE4. **Covers R10.**
  - **Given:** Points exist on Dec 1 and Dec 4 only.
  - **Then:** The chart shows Dec 2 and Dec 3 at Dec 1's values.

### Scope Boundaries

- History per asset class or per asset.
- Dividend and income tracking. Dividends are excluded from contributions and are not yet counted as growth.
- Time-weighted, money-weighted or annualized return metrics. The asset-growth percentage is a simple ratio (KTD4).
- Rebuilding history before this ships from past transactions and prices.
- A scheduler that records a point on days the API does not run. Considered and not built: the gap is visible on the chart as a flat stretch, and the user runs the API whenever they use the app. A user running Plutus as a long-lived service would change this call.
- Recording history on profile changes. A profile change does not move value or contributions.

#### Deferred to Follow-Up Work

- Counting dividends as asset growth once the dividend tracking item in `todo.md` lands.

---

## Planning Contract

### Key Technical Decisions

- KTD1. **Daily snapshots, not reconstruction.** A new `portfolio_snapshots` table keyed by user and date stores value and net contributions, upserted on each recording. Rebuilding value history from transactions would need prices for every past day, and `asset_prices` only has rows for days the API ran. (session-settled: user-approved — chosen over rebuilding past history from transactions: stored prices exist only for days the API happened to run.)
- KTD2. **Contributions as cash flows, computed from the full transaction history.** Each recording recomputes net contributions by folding all of the user's transactions per R3, rather than adding deltas to the previous snapshot. A recomputation cannot drift, and the transaction list per user is small. Cost basis (`TotalCost`) is not used, because it drops by cost on a sale, which would hide realized gains (AE2). (session-settled: user-approved — chosen over reusing the existing Invested cost-basis figure: a profitable sale would look like a loss.)
- KTD3. **One valuation rule in `internal/portfolio`.** The value-per-asset rule that the TUI's `portfolioAssetValue` applies today moves into the `portfolio` package as a pure function over assets and a symbol-to-price map. The TUI and the snapshot recorder both call it, so the overview total and the latest history point always agree (R4).
- KTD4. **Growth math lives in the TUI as a pure function.** The baseline for a range is the last point on or before the range start. When no point is that old, the first point is the baseline. For "all" the baseline is zero value and zero contributions (AE3). New investment is the change in contributions. Asset growth is the change in value minus new investment. The percentage is asset growth divided by baseline value plus new investment, and it is hidden when that base is zero.
- KTD5. **The endpoint returns the full history; the TUI filters ranges.** At one row per day, years of history stay small. Server-side range parameters would add API surface with no payoff, and switching ranges stays instant with no refetch.
- KTD6. **A hand-rolled braille line chart, not a chart library.** The README frames Plutus as practice with Go and its standard library, and `DESIGN.md` already uses braille glyphs and the banknote ink palette. A small renderer of two series on a braille grid fits that and avoids a new dependency. The value series uses the accent color, contributions use the muted color, and the gap between them reads as asset growth.
- KTD7. **Recording is a store method called from `cmd/api` startup and the asset edit handler.** The store owns the SQL. Callers own logging. This keeps R5's "log, don't fail" policy in the layer that already logs, which is the handlers and `cmd/api/main.go`.

### High-Level Technical Design

```mermaid
flowchart TB
  Start[API start: syncDailyPrices] --> RecAll[Record snapshot for every user]
  Edit[PATCH /assets succeeds] --> RecOne[Record snapshot for that user]
  RecAll --> Calc
  RecOne --> Calc
  Calc[Load holdings + latest prices -> value via portfolio valuation rule Fold transactions -> net contributions] --> Upsert[(portfolio_snapshots user_id, snapshot_date, value, contributed)]
  Upsert --> GetHist[GET /history?user=id]
  GetHist --> TUI[TUI Growth screen]
  TUI --> Range[Pick range: 1M / 6M / 1Y / All]
  Range --> Math[Baseline point -> new investment, asset growth, %]
  Range --> Chart[Resample per column, carry forward gaps -> braille chart]
```

Directional sketch of the contribution fold (R3):

```text
for each transaction of the user, in any order:
  buy     -> contributed += quantity * price + fee
  sell    -> contributed -= |quantity| * price - fee
  adjust  -> contributed += amount
  dividend, fee, split -> no change
```

### Assumptions

- Dates follow the existing daily-price convention: the local calendar day, stored as a `DATE`.
- A user's portfolio is the first `portfolios` row for that user, matching `holdingIDs` in `internal/api/store/update.go`.

### Sources / Research

- `internal/api/store/store.go`: `Assets` and `applyTransaction` fold transactions into holdings, and `Symbols` returns latest prices.
- `internal/api/store/update.go`: edits write `buy`, `sell` and `adjust` transactions at the latest price, and liquidation writes a `sell` at the latest price. These are the cash flows R3 counts.
- `internal/tui/allocation.go`: `portfolioAssetValue` and `portfolioTotals` hold the valuation rule that KTD3 moves.
- `cmd/api/main.go`: `syncDailyPrices` is the startup hook for R2.
- `migrations/`: goose SQL files embedded by `migrations/migrations.go` and applied by `api.Migrate` on start.

---

## Implementation Units

### U1. Shared valuation rule

**Goal:** Move the per-asset valuation into `internal/portfolio` so the API and the TUI share it.

**Requirements:** R4, KTD3

**Dependencies:** none

**Files:**
- `internal/portfolio/value.go` (new)
- `internal/portfolio/value_test.go` (new)
- `internal/tui/allocation.go`

**Approach:**
1. Add a pure function that values one asset and one that totals a slice, both taking a map from uppercase symbol to price.
2. Have the TUI's `portfolioAssetValue` and `portfolioTotals` delegate to it, keeping their signatures so callers stay untouched.

**Patterns to follow:** `internal/portfolio/profile.go` for pure domain helpers, plus its test file.

**Test scenarios:**
- An asset with a quote is valued at price times quantity.
- An asset without a quote falls back to average cost times quantity.
- An asset with no quote and zero average cost falls back to total cost.
- An asset with quantity zero is worth zero.
- Symbol lookup ignores case and surrounding spaces.

**Verification:** Existing TUI allocation and overview tests pass unchanged.

### U2. Snapshot table and recorder

**Goal:** Persist one history point per user per day with value and net contributions.

**Requirements:** R1, R3, R4, KTD1, KTD2

**Dependencies:** U1

**Files:**
- `migrations/000004_portfolio_snapshots.sql` (new)
- `internal/api/store/history.go` (new)
- `internal/api/store/history_test.go` (new)
- `internal/portfolio/history.go` (new: the history point type shared by API and TUI)

**Approach:**
1. Add the migration for `portfolio_snapshots`, with `user_id` referencing `users` on delete cascade, plus `snapshot_date`, `value`, `contributed`, a primary key on user and date, and a goose Down that drops it.
2. Write a pure function that folds transaction rows into net contributions per R3.
3. Add a store method that records a snapshot for one user. It loads holdings through `Assets`, loads prices through `Symbols`, values them with U1, folds contributions with step 2 from a single transactions query, and upserts the row for today's date.
4. Add a store method that lists one user's points in date order.
5. For the startup recording, iterate the existing `Users` method rather than adding a new query.

**Patterns to follow:** `applyTransaction` and its table test in `internal/api/store/store_test.go`. `SaveDailyPrices` for the upsert style. `resolveUserID` for user handling.

**Test scenarios:**
- A buy of 10 at R$ 5 with R$ 1 fee adds R$ 51 to contributions.
- A sell of 10 at R$ 8 with no fee subtracts R$ 80. Covers AE2.
- A positive adjust of R$ 200 adds R$ 200, and a negative adjust subtracts.
- Dividend, fee and split rows leave contributions unchanged.
- An empty transaction list yields zero.

The fold is tested as a pure function. The repo has no database test harness, so the SQL and upsert behavior are not covered by unit tests and are checked in the smoke run in the Verification Contract.

**Verification:** The migration applies on a fresh database and on one with existing data. After the API starts, `portfolio_snapshots` holds one row per user for today.

### U3. Recording triggers

**Goal:** Record snapshots on API start and after asset edits without letting failures break either.

**Requirements:** R2, R5, KTD7

**Dependencies:** U2

**Files:**
- `cmd/api/main.go`
- `internal/api/handlers/assets/edit.go`
- `internal/api/handlers/assets/edit_test.go`
- `internal/api/handlers.go`
- `internal/api/api_test.go`

**Approach:**
1. In `cmd/api/main.go`, after `syncDailyPrices`, record a snapshot for every user and log each failure.
2. Extend the edit handler's store interface with the record method. After a successful update, record for that user, log on error, and still write the success response.
3. Extend the API `Store` interface and the `fakeStore` in `internal/api/api_test.go`.

**Patterns to follow:** The log-and-continue style of `syncDailyPrices` and `connectRedis`.

**Test scenarios:**
- A successful edit calls the recorder once with the request's user.
- A recorder error still returns 200 with the updated assets.
- A failed edit, whether an unknown asset or an invalid update, does not call the recorder.

**Verification:** Edit handler tests cover all three paths.

### U4. History endpoint

**Goal:** Serve a user's history to the TUI.

**Requirements:** R6, KTD5

**Dependencies:** U2

**Files:**
- `internal/api/handlers/history/handler.go` (new)
- `internal/api/handlers/history/handler_test.go` (new)
- `internal/api/handlers.go`
- `internal/api/api_test.go`

**Approach:** Add a handler shaped like the assets handler, returning `{"history": [...]}` with ISO dates, and register it as `GET /history`.

**Patterns to follow:** `internal/api/handlers/assets/handler.go` and its test, and `internal/api/response`.

**Test scenarios:**
- A known user gets their points in date order as JSON.
- A user with no points gets an empty array, not null.
- An unknown user gets 404.
- A store error gets 500 and is logged.
- Through the router in `api_test.go`, `GET /history` is routed and `POST /history` is rejected.

**Verification:** Handler and router tests pass.

### U5. Growth math and chart renderer

**Goal:** Pure TUI functions that turn history into range summaries and a braille chart.

**Requirements:** R8, R9, R10, KTD4, KTD6

**Dependencies:** U2 (history point type)

**Files:**
- `internal/tui/growth_math.go` (new)
- `internal/tui/growth_chart.go` (new)
- `internal/tui/growth_test.go` (new)

**Approach:**
1. Range summary: pick the baseline per KTD4, then compute value change, new investment, asset growth and the percentage.
2. Resample: map the range onto N chart columns, taking for each column the last point on or before its date, so gaps carry forward.
3. Render: plot both series on a braille grid of given width and height with a shared vertical scale, color them per KTD6, and label the max and min on the left.

**Patterns to follow:** `allocationBar` and `allocationScale` in `internal/tui/allocation.go` for glyph and scale handling, and `tr.FormatNumber` for amounts.

**Test scenarios:**
- Covers AE1. The split gives new investment R$ 1.000 and asset growth R$ 500.
- Covers AE3. "All" uses a zero baseline.
- A range starting before the first point uses the first point as baseline.
- When the baseline value plus new investment is zero, the percentage is hidden.
- Covers AE4. Resampling Dec 1 and Dec 4 over four columns gives Dec 1 values for columns 2 and 3.
- The rendered chart has exactly the requested width and height in cells.
- A flat series renders without dividing by zero.

**Verification:** Tests pass. The chart output contains only braille and space characters plus ANSI styling.

### U6. Growth screen, navigation and docs

**Goal:** Wire the Growth screen into the TUI and document it.

**Requirements:** R7, R8, R11, R12

**Dependencies:** U4, U5

**Files:**
- `internal/tui/growth.go` (new)
- `internal/tui/commands.go`
- `internal/tui/navigation.go`
- `internal/tui/main_menu.go`
- `internal/tui/model.go`
- `internal/tui/keys.go`
- `internal/i18n/i18n.go`
- `internal/i18n/i18n_test.go`
- `internal/tui/screens_test.go` (or a new `internal/tui/growth_screen_test.go` if `screens_test.go` would pass the 500-line limit)
- `DESIGN.md`
- `todo.md`

**Approach:**
1. Add a `fetchHistory` command and message, mirroring `fetchAssets`. Fetch when the screen opens and again after `assetUpdatedMsg`.
2. Add `screenGrowth` to the screen enum and `screenOrder`, and add a menu option between Allocation and Investor profile.
3. Build the screen. The range bar sits at the top, with `h` and `l` (or the arrow keys) cycling ranges. The three summary figures come next, then the chart filling the remaining height. The empty and single-point states follow R12.
4. Add i18n keys. Suggested Portuguese terms: "Evolução" for the page, "Aportes" for new investment, "Valorização" for asset growth.
5. Add a Growth section to `DESIGN.md` covering the chart glyphs and series colors, and restamp the Impeccable sidecar. Mark the performance-tracking item in `todo.md` as partly done.

**Patterns to follow:** `internal/tui/allocation.go` (`allocationScreen` with `Title`, `View` and `pinBottom`), the help keymap pattern in `internal/tui/keys.go`, and the screen tests that drive `apiStub`.

**Test scenarios:**
- The sidebar shows "Growth" in English and "Evolução" in Portuguese.
- Opening the screen requests `/history` with the selected user.
- `l` moves from "All" to "1M" and wraps around.
- With no points, the screen shows the empty-state text.
- With one point, the summary is shown and the chart is not.
- At 80x24, the View has exactly 24 lines and line 0 contains "Plutus", mirroring `TestViewFitsTerminalHeight`.
- After an asset edit, history is refetched.

**Verification:** Screen tests pass. A manual run at 80x24 and 120x40 shows the chart, the summary and the range switching.

---

## Verification Contract

| Gate | Command or check | Applies to |
|---|---|---|
| Unit tests | `go test -race ./...` (matches CI) | U1–U6 |
| Vet | `go vet ./...` | all |
| Lint | `golangci-lint run ./...`, including the revive 500-line file limit | all |
| Build | `go build ./...` | all |
| Smoke | `make db-up`, `make server`, then `make tui`. Open Growth, edit an asset, and confirm the point updates and the split matches AE1 by hand. | U2, U3, U6 |
| Migration | Start the API on an existing dev database, then run `make migrate-down` and `make migrate-up` once to check the Down path | U2 |

---

## Definition of Done

- Every requirement R1–R12 is met, and AE1–AE4 hold in tests or the smoke run.
- All gates in the Verification Contract pass.
- The TUI overview total and the latest history value agree for the same prices.
- `DESIGN.md` documents the Growth chart, and `todo.md` reflects the shipped item.
- No dead code, debug output or abandoned attempts remain in the diff.
