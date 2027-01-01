---
title: Allocation By Asset View - Plan
type: feat
date: 2027-01-01
topic: allocation-by-asset
artifact_contract: ce-unified-plan/v1
product_contract_source: ce-brainstorm
execution: code
---

# Allocation By Asset View - Plan

## Goal Capsule

- **Objective:** From the Allocation screen, you can see at a glance whether any single holding has grown too large, and which holdings made or lost the most money.
- **Product authority:** The requirements below came from the brainstorm dialogue. Other views raised in the same session (By currency, a rebalance plan, and views needing new data) are not in scope.
- **Open blockers:** None.

## Product Contract

### Summary

The Allocation screen gets a third mode, **By asset**, after By group and By type. It lists every holding in the portfolio. Inside the mode, `s` switches between two sorts: by share, to show concentration, and by gain in R$, to show winners and losers.

### Problem Frame

The Allocation screen answers "are my groups on target?" (By group) and "how do ETFs compare with stocks and FIIs?" (By type). It does not answer two questions about single holdings:

- Has one position grown to dominate the portfolio?
- Which positions actually produced the result?

Today you answer these by opening each group's detail and adding up shares and gains across screens. The Holdings screen lists assets, but it shows neither portfolio share nor a ranking by gain.

### Key Decisions

- **One By asset mode with a sort key, instead of two new modes.** Concentration and winners/losers are both per-asset lists, so they share one mode, and `t` stays a three-step cycle. Governs R1, R4. (session-settled: user-approved — chosen over two separate modes or a return column only: it adds one mode and keeps the toggle short.)
- **Fixed 10% concentration limit.** It is the same for every profile. Governs R7. (session-settled: user-approved — chosen over no flag or a limit per profile: simple, with no second hardcoded table next to the targets.)
- **Gain ranks by R$, not %.** A small position up 80% should not outrank a large one up 15%, because R$ is what moved the total. Governs R8.
- **`enter` opens the asset's edit screen, as in Holdings.** You usually look at a single holding to act on it, and the edit screen already exists. Governs R12.

### Requirements

**Mode and navigation**

- R1. `t` on the Allocation screen cycles By group → By type → By asset → By group. The mode lasts for the session, as By type does today.
- R2. The mode line at the top of the panel names all three modes and marks the active one. The key help shows `t` with the name of the mode it opens next.
- R3. By group and By type keep their current behavior.

**By asset rows**

- R4. By asset has two sorts, **share** and **gain**, and `s` switches between them. The sort lasts for the session. Share is the default the first time the mode opens. The key help shows `s` with the name of the sort it switches to. `s` does nothing in the other modes.
- R5. Each held asset gets one row. Assets with quantity 0 are hidden. Each row shows the asset name, a bar, its value in R$, its share of the portfolio, its gain in R$ and its return %. Gain and return are signed, in green or red.
- R6. Values, gains and shares use the same valuation as the other Allocation modes and Holdings, so the rows add up to the portfolio total.
- R7. In the share sort, rows go largest first. Each bar is drawn in the banknote ink of the asset's allocation group, against one scale for the whole list. An asset over 10% of the portfolio gets a `▲` marker after its share.
- R8. In the gain sort, rows go from largest gain to largest loss in R$. Bars extend right of a center line in green for gains and left in red for losses, on one scale set by the largest absolute gain.
- R9. When the list is taller than the panel, it scrolls with the cursor and keeps the focused row visible, as the group detail does.

**Summary line**

- R10. In the share sort, the line under the rule names the focused asset with its value and share. It then says how many assets are over the 10% limit, or that none are.
- R11. In the gain sort, the line under the rule names the focused asset with its gain. It then says what share of the total gain the top three gainers produced.

**Actions**

- R12. `↑/↓` move the cursor, and `enter` opens the focused asset's edit screen, the same one Holdings opens. Back returns to where it came from.
- R13. Every new label is available in English and Portuguese.

### Key Flows

- F1. Checking concentration: open Allocation → press `t` twice to reach By asset (share sort) → see the largest holdings, with `▲` on any over 10% → move down the list → press `enter` to edit one. Covers R1, R4, R7, R10, R12.
- F2. Finding winners and losers: in By asset, press `s` → the rows re-sort by gain, with green bars right and red bars left → the summary line says how much of the total gain came from the top three. Covers R4, R8, R11.

### Wireframe

By asset, share sort, at 112×22 (not to scale):

```
╭─ Allocation · Balanced ─────────────────────────────────────────────────────────────╮
│   By group    By type    ‹ By asset ›                                    sort: share │
│                                      value    now        gain   return            │
│ › IVVB11        ██████████⢕⢕⢕⢕⢕⢕  R$ 6,000.00   12% ▲  +R$ 1,500.00  +33.33%       │
│   PETR4         ███████⢕⢕⢕⢕⢕⢕⢕⢕⢕  R$ 3,800.00    7%      +R$ 300.00   +8.57%       │
│   HGLG11        ██████⢕⢕⢕⢕⢕⢕⢕⢕⢕⢕  R$ 3,200.00    6%      -R$ 120.00   -3.61%       │
│   ...                                                                             │
│ ───────────────────────────────────────────────────────────────────────────────── │
│ IVVB11  R$ 6,000.00 · 12% · 1 asset over the 10% limit                            │
╰───────────────────────────────────────────────────────────────────────────────────╯
```

In the gain sort the bar area becomes a centered axis: `⢕⢕⢕⢕│████` for a gain and `██⢕⢕│⢕⢕⢕⢕` for a loss. Bars are in the asset's group ink in the share sort and in green or red in the gain sort.

### Acceptance Examples

- AE1. Covers R1, R3. Starting in By group, pressing `t` three times returns to By group, and the view is identical to the starting view.
- AE2. Covers R7, R10. IVVB11 is 12% of the portfolio and nothing else is over 10%. In the share sort, IVVB11 is first with a `▲` marker, and the summary line says 1 asset is over the limit.
- AE3. Covers R7, R10. No asset is over 10%, so no row has a `▲` and the summary line says none are over the limit.
- AE4. Covers R8. BOVA11 has a gain of +R$ 200 at +20%, and PETR4 has +R$ 300 at +8.57%. In the gain sort PETR4 ranks above BOVA11.
- AE5. Covers R8. An asset with a loss sits below every asset with a gain, and its bar is red to the left of the center line.
- AE6. Covers R4. Switching to the gain sort, pressing `t` to leave By asset, then cycling back, still shows the gain sort.
- AE7. Covers R5, R6. A CDB's gain is its recorded value minus its cost, matching the return Holdings and By type show for it. A holding with quantity 0 does not appear.
- AE8. Covers R9, R12. With 30 holdings and room for 14 rows, moving the cursor to the 20th row scrolls the list so that row stays visible. `enter` then opens that asset's edit screen.

### Scope Boundaries

- A configurable concentration limit, or one per profile.
- A By currency view (BRL vs USD).
- A rebalance plan that turns a contribution amount into R$ per group and per asset.
- Views that need new data: sector, dividends and income, fixed income maturity, and allocation over time.
- Looking through ETFs to their underlying holdings. An ETF is one asset row.

### Outstanding Questions

**Deferred to Planning**

- The wording of the two summary lines and the sort label, in EN and PT.
- Whether the gain sort's center line sits mid-bar, or shifts toward the losing side when losses are small compared with gains.
- How the mode line fits three names at the narrowest supported width.

### Sources / Research

- `docs/plans/2027-01-01-feat-allocation-type-toggle-plan.md`: the By type toggle that this mode extends. It defines the mode line, session persistence and the one-scale-per-view rule.
- `internal/tui/allocation.go`, `internal/tui/allocation_types.go`: the current two-mode toggle, with `byType` and `toggle()`, which becomes a three-way cycle.
- `internal/tui/allocation_detail.go`: the scrolling pattern and per-asset ink markers that R9 and R7 reuse.
- `internal/tui/stocks.go:84`: Holdings opens `screenEditAsset` with `navigateToAsset`, which R12 reuses.
- `internal/portfolio/value.go`: `Asset.Value`, the shared valuation behind R6.
- `DESIGN.md`, "Allocation mode toggle" and Named Rules: banknote inks mean allocation group only, green and red mean only gain and loss, and `▲` is an allowed marker.

---

## Planning Contract

Product Contract unchanged.

- **Execution profile:** One change on `feat/allocation-by-asset`, which branches from `fix/fractional-quantity` because rows show fractional quantities. No API or database change.
- **Stop conditions:** Stop and ask if By asset would need data the TUI does not receive, or if it would change the By group or By type numbers.

### Key Technical Decisions

- KTD1. **The mode becomes one of three values instead of a flag.** The screen stores its mode and a cursor per mode, and `t` moves to the next mode (R1). Each mode keeps its own cursor, so switching back lands where you left off.
- KTD2. **Asset rows use the same valuation helpers as the other modes.** They use `portfolioAssetValue`, skip quantity 0 and take the ink from `groupForAsset` (R6, R7).
- KTD3. **The gain bar is split at its middle.** The left half holds losses and the right half gains, on one scale set by the largest absolute gain (R8). Moving the split toward the smaller side is deferred.
- KTD4. **The edit screen returns to the screen that opened it.** When navigation opens the edit screen, it records the current screen, and `esc` and save go back there. Holdings keeps its behavior because Holdings is what opens it today (R12).
- KTD5. **The mode line drops the inactive names when it does not fit.** Only the active mode remains, still marked (R2).

### Implementation Units

### U1. Build and sort asset rows

- **Goal:** A pure function returns one row per held asset: name, group, value, cost, gain, return and share, sorted by share or by gain in R$ (R4–R8).
- **Files:** `internal/tui/allocation_assets.go` (new), `internal/tui/allocation_assets_test.go` (new).
- **Test scenarios:** AE4 (gain in R$ outranks gain in %), AE5 (losses sort last), AE7 (a CDB's gain, a quantity-0 holding hidden), shares sum to 100%.

### U2. Three modes and the By asset view

- **Goal:** `t` cycles through three modes, the mode line names all three, and By asset renders both sorts with the `s` key, the `▲` marker, the summary lines and scrolling (R1–R5, R7–R11, R13).
- **Files:** `internal/tui/allocation.go`, `internal/tui/allocation_types.go`, `internal/tui/allocation_assets.go`, `internal/i18n/i18n.go`, tests.
- **Test scenarios:** AE1 (three presses return to By group, unchanged), AE2 and AE3 (the marker and the over-limit count), AE6 (the sort persists), AE8 (the focused row stays visible after scrolling).

### U3. Open an asset's edit screen and come back

- **Goal:** `enter` in By asset opens the edit screen, and `esc` or save returns to Allocation (R12, KTD4).
- **Files:** `internal/tui/model.go`, `internal/tui/navigation.go`, `internal/tui/edit_asset.go`, tests.
- **Test scenarios:** From By asset, `enter` then `esc` lands on Allocation in By asset mode. From Holdings, `esc` still lands on Holdings.

### U4. Document the component

- **Goal:** `DESIGN.md` describes the third mode, the two sorts and the split gain bar.
- **Files:** `DESIGN.md`.

---

## Verification Contract

- `go test -race ./...`, `go vet ./...` and `golangci-lint run ./...` pass.
- A capture of By asset in both sorts at 112×22 shows aligned columns and the mode line.

## Definition of Done

Every requirement is met, the checks pass, no experimental code is left behind, and the work is committed on the branch without Claude attribution.
