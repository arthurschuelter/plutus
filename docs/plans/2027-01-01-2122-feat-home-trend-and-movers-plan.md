---
title: Home dashboard trend and best/worst holding
type: feat
artifact_contract: ce-unified-plan/v1
product_contract_source: ce-brainstorm
execution: code
date: 2027-01-01
---

# Home dashboard trend and best/worst holding

## Goal Capsule

- **Objective:** On opening Plutus, the owner sees at a glance whether the portfolio is moving up, how much of the last 30 days and of the last day was market growth rather than new money, and which holding is doing best and worst.
- **Product authority:** The sketches the user chose ("Recommended, 1 + 2") in the home ideas sheet, and the two answers in this session. Ideas 3 (concentration and price freshness) and 4 (rebalance split) are not active scope.
- **Open blockers:** None.

## Product Contract

### Summary

The home Overview panel gains a trend block on its right: a 30-day sparkline, the last 30 days' growth and the growth since the previous day, both without deposits. The home Allocation panel gains one line naming the best and worst holding by % gain.

### Key Decisions

- **Growth excludes deposits.** A deposit must not read as a gain; this is the "asset growth" the Growth screen already shows. Governs R2, R3. (session-settled: user-directed — chosen over including deposits or showing both: a R$ 1.000 deposit would look like a gain.)
- **The period is the last 30 days, not the calendar month.** It matches the 30-day sparkline beside it and never resets to zero on the 1st. Governs R1, R2. (session-settled: user-directed — chosen over calendar month.)
- **"Since yesterday" means since the previous snapshot.** Snapshots are only recorded on days the server starts or the portfolio changes, so the previous one may be older than yesterday. The label names its date then. Governs R3.
- **Home only.** The profile preview reuses the allocation bars but does not get these lines.

### Requirements

**Trend block (Overview panel)**

- **R1.** The Overview panel shows, right-aligned beside its three numbers, a sparkline of portfolio value over the last 30 days in magenta, labelled "30 dias" / "30 days".
- **R2.** Under the sparkline, the asset growth over the last 30 days in R$, green with ▲ or red with ▼, labelled "últimos 30 dias" / "last 30 days".
- **R3.** Under that, the asset growth since the previous snapshot, in R$ and %, signed the same way. It reads "desde ontem" / "since yesterday" when that snapshot is from yesterday, and "desde DD/MM" / "since MM/DD" otherwise.
- **R4.** For the same window, the trend numbers agree with what the Growth screen shows.
- **R5.** When fewer than two snapshots exist, or the history fails to load, the trend block is left out and the Overview shows only its three numbers, with no error text in the panel.
- **R6.** At 80 columns the block uses shorter labels and a narrower sparkline (as in the 80-column sketch). When it still cannot fit beside the numbers, it is left out rather than overlapping them.

**Best and worst holding (Allocation panel)**

- **R7.** The home Allocation panel shows one line, above the Next contribution line: `Melhor <asset> <% gain> · Pior <asset> <% gain>` (EN "Best … · Worst …"). Each asset name is in its group's ink and each % is green or red.
- **R8.** Best and worst are picked by % gain among holdings with a quantity above zero and a price, leaving out CDBs. Ties go to the name that sorts first.
- **R9.** With fewer than two such holdings the line is left out.

**Both**

- **R10.** All new labels exist in Portuguese and English, and the new colors follow DESIGN.md: magenta for the value line, green and red for gain and loss, banknote ink for group names.

### Acceptance Examples

- **AE1.** Covers R2, R3. On day 30 the owner deposits R$ 1.000 and the market adds R$ 85: the block shows `▲ R$ 85` since yesterday, not `▲ R$ 1.085`.
- **AE2.** Covers R3. The previous snapshot is from 28/12 and today is 01/01: the line reads `desde 28/12 ▲ R$ …`.
- **AE3.** Covers R5. A new user with a single snapshot opens home: Overview shows total, invested and gain only.
- **AE4.** Covers R7, R8. EGIE3 is up 72,41% and KNRI11 up 2,56%, the lowest: the line reads `Melhor EGIE3 +72,41% · Pior KNRI11 +2,56%`, with both % in green.
- **AE5.** Covers R6. At 80 columns the block reads `⣀⣀⣤⣤⣶⣶⣶⣿⣿⣿ 30 dias` / `▲ R$ 1.240 30d` / `ontem ▲ R$ 85` and stays inside the panel.

### Scope Boundaries

- Not in scope: the concentration check, price freshness, the rebalance split, dividends and a net-worth goal (ideas 3, 4 and the deferred list in the ideas sheet).
- No new stored data. The trend comes from the existing daily snapshots, and best/worst from holdings and quotes.
- No change to the Growth screen.

### Outstanding Questions

- **Deferred to Planning:** whether the end point of the trend is today's snapshot or the live total on screen, as long as R4 holds.
- **Deferred to Planning:** when home loads the history, and whether it reuses what the Growth screen fetched.

### Sources

- Ideas sheet: `/private/tmp/claude-501/s/540744590222/scratchpad/mock/home_ideas.html` (scratch, not in the repo).
- Growth math this reuses: `internal/tui/growth_math.go` (`summarize`: asset growth = value change − new investment).
- Home layout: `internal/tui/main_menu.go` (`frame`, `summaryBody`, `allocationBody`) and DESIGN.md "Home".

---

## Planning Contract

**Product Contract preservation:** Product Contract unchanged. Both Deferred to Planning questions are answered by KTD2 and KTD1.

### Problem Frame

Home answers "what do I own and where should the next deposit go", but not "is it working". The Growth screen answers that, one key press away and only when opened. The trend and the best/worst line bring the answer to the screen that is always open first.

### Key Technical Decisions

- **KTD1. The root model owns the history for home.** Today `historyMsg` only reaches the active screen (`Model.updateCurrent`), so a fetch started for home would be lost after navigating. The root `Model.Update` handles `historyMsg`: it stores the parsed points for the active user in `appContext`, then broadcasts the message so the Growth screen keeps handling it as it does now. The history is fetched alongside assets in `Model.reload`, in `userScreen` when a user is picked, and again after `assetUpdatedMsg` / `assetAddedMsg` (each records a snapshot). The history fetch does not count toward `ctx.pending` and never sets `ctx.err`, so a failure cannot replace home with an error (R5).
- **KTD2. The trend is measured on snapshots only, never on the live total.** The window ends at the latest snapshot. That keeps R4 true by construction, because Growth uses the same points. The API records today's snapshot at startup and after every edit, so the latest snapshot is normally today's.
- **KTD3. One summary function for both screens.** `summarize` in `internal/tui/growth_math.go` is split so the base point can be picked by a start date: Growth passes its range start, and home passes today − 30 days. Home's "since the previous snapshot" uses the second-to-last point as the base. The asset-growth formula (value change − new investment) stays in one place. Governs R2, R3, R4.
- **KTD4. The sparkline is one braille row built from the existing chart pieces.** `resample` and `plotSeries` / `chartScale` in `internal/tui/growth_chart.go` already turn points into braille dots, and a one-row, value-only render reuses them instead of using a second glyph scheme.
- **KTD5. Best/worst reuses Holdings' gain.** `stockRows` and `stockRow.gain()` in `internal/tui/stocks.go` already give % gain per holding, with the same rules Holdings shows, so the two screens cannot disagree. Governs R8.

### Implementation Units

### U1. History in the shared context

**Goal:** Home can read the active user's history at any time, and stale or failed fetches are ignored.
**Requirements:** R5 (failure path); enables R1–R4.
**Dependencies:** none.
**Files:** `internal/tui/model.go`, `internal/tui/user.go`, `internal/tui/home_trend_test.go` (new).
**Approach:**
1. Add the parsed history and the user ID it belongs to on `appContext`.
2. Handle `historyMsg` in `Model.Update`: keep it only when its user matches the active user and there is no error, then broadcast it.
3. Fetch history with assets on reload and when a user is picked. Refetch after a successful edit or purchase.
4. Clear the stored history when the user changes, so one user's trend never shows for another.
**Patterns to follow:** the `assetsMsg` / `symbolsMsg` branches in `Model.Update`; `growthScreen.Update`'s user-ID check.
**Test scenarios:**
- A `historyMsg` for the active user fills the context; one for another user is ignored.
- A `historyMsg` with an error leaves the context empty and does not set `ctx.err` or change `ctx.loading`.
- Switching user clears the previous user's history.
- The Growth screen still shows its history when opened (existing growth tests pass unchanged).
**Verification:** home can render from `ctx` history, and Growth is unchanged.

### U2. Trend math and sparkline

**Goal:** Pure functions for the 30-day growth, the since-previous-snapshot growth with its base date, and a one-row sparkline.
**Requirements:** R1, R2, R3, R4.
**Dependencies:** none (parallel with U1).
**Files:** `internal/tui/growth_math.go`, `internal/tui/growth_chart.go`, `internal/tui/growth_test.go`, `internal/tui/home_trend_test.go`.
**Approach:** per KTD3 and KTD4. The 30-day window's base is the last point on or before today − 30 days, or the first point when the history is shorter. The since-previous value compares the last two points and reports the base point's date.
**Test scenarios:**
- Covers AE1. Points day 29 (value 50.000, contributed 48.000) and day 30 (value 51.085, contributed 49.000): since-previous growth is +85, not +1.085.
- The 30-day growth with a deposit inside the window excludes the deposit.
- History shorter than 30 days measures from the first point.
- The sparkline for a rising series ends higher than it starts and is exactly the requested width.
- The sparkline for a flat series renders a mid-height line, not an empty row.
- Growth's existing 1M/6M/1Y/All summaries are unchanged after the split.
**Verification:** the math tests pass and the Growth screen tests pass untouched.

### U3. Trend block in the Overview panel

**Goal:** The right-aligned trend block in the home Overview panel.
**Requirements:** R1, R2, R3, R5, R6, R10.
**Dependencies:** U1, U2.
**Files:** `internal/tui/main_menu.go`, `internal/tui/home_trend.go` (new), `internal/i18n/i18n.go`, `internal/tui/home_trend_test.go`.
**Approach:**
1. `summaryBody` takes the inner width and places the three trend lines to the right of the three number lines, with at least two spaces between them.
2. There are two label sets, wide ("30 dias", "últimos 30 dias", "desde ontem") and short ("30d", "ontem"), plus a narrower sparkline. Use the wide set when it fits, then the short set, else leave the block out (R6).
3. The since-previous label reads "desde ontem" when the base date is yesterday and "desde DD/MM" otherwise, with the day/month order from the locale (R3).
4. Fewer than two points, or no history, leaves the block out (R5).
**Patterns to follow:** `holdingsColumns` (choosing what fits by width); `signedStyle` / `arrow` for the ▲/▼ amounts.
**Test scenarios:**
- At 100 columns with a month of rising history, Overview shows the sparkline, "30 dias", a green ▲ 30-day amount and "desde ontem ▲ …".
- Covers AE2. The previous snapshot from 28/12 and today 01/01: the line reads "desde 28/12"; in English "since 12/28".
- Covers AE3. One snapshot: Overview shows only total, invested and gain.
- No history yet, or the fetch failed: same as AE3, with no error text in the panel.
- Covers AE5. At 80 columns the short labels are used and every Overview line fits inside the panel.
- A falling month shows a red ▼ amount.
**Verification:** the captures at 100 and 80 columns match the chosen sketches.

### U4. Best and worst line in the home Allocation panel

**Goal:** `Melhor … · Pior …` above Next contribution.
**Requirements:** R7, R8, R9, R10.
**Dependencies:** none (parallel with U1–U3).
**Files:** `internal/tui/main_menu.go`, `internal/tui/home_trend.go`, `internal/i18n/i18n.go`, `internal/tui/home_trend_test.go`.
**Approach:** per KTD5. Pass the line to `pinBottom` as a second footer above `nextContributionLine`, and take it into account in `allocationBody`'s spread-rows height check so the bars never overlap it. The profile preview's call to `nextContributionLine` is left untouched.
**Test scenarios:**
- Covers AE4. EGIE3 +72,41% and KNRI11 +2,56% as the extremes: the line names them in that order, with both % in green.
- A holding at a loss as the worst shows its % in red with a minus sign.
- A sold-out holding and one without a price are never picked.
- Two holdings tied on % pick the one whose name sorts first.
- Only one priced holding: the line is left out.
- With the line present, all six allocation bars and Next contribution still show at 80×24.
**Verification:** the 100- and 80-column captures show the line above Next contribution.

### U5. Design doc

**Goal:** DESIGN.md describes the new home lines.
**Requirements:** R10.
**Dependencies:** U3, U4.
**Files:** `DESIGN.md`.
**Approach:** extend the Home layout note and the Overview description: the trend block, its colors, when it is left out, and the best/worst line.
**Test expectation:** none (documentation).

### Scope Boundaries (planning)

- Considered and not built: caching the history across app restarts. The API already serves it in one request, so there is nothing to save.
- Considered and not built: a loading placeholder for the trend block. It is left out until the history arrives, which is usually under a second.

### Verification Contract

- `go test -race ./...`, `go vet ./...` and `golangci-lint run ./...` pass (0 issues; the 500-line file limit holds, which is why the new rendering goes in `home_trend.go`).
- Captures of home at 100 and 80 columns in Portuguese and English, with a month of sample history, are checked against the chosen sketches: the trend block is right-aligned, no line overflows the panel, and the colors follow R10.

### Definition of Done

- U1–U5 are complete and AE1–AE5 pass as tests.
- The Growth screen behaves exactly as before.
- Work ships as one PR (one branch, merged after review), per this repo's single-branch habit.
