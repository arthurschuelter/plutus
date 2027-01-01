---
title: Allocation Type Toggle - Plan
type: feat
date: 2027-01-01
artifact_contract: ce-unified-plan/v1
product_contract_source: session (impeccable mock, option A)
execution: code
---

# Allocation Type Toggle - Plan

## Goal Capsule

- **Objective:** On the Allocation screen, you press `t` to switch from the allocation by group (with targets) to a comparison by asset type: ETFs, stocks, FIIs, fixed income, Tesouro, BDRs and crypto side by side. It answers "how much do I have in ETFs compared with the rest?"
- **Means:** The TUI already has each asset's class and exposure. The screen gets a second mode that groups holdings by type (KTD1), draws each type's bar in the inks of the groups its money counts toward (KTD2), and opens a type's assets on `enter` (KTD4). No API change.
- **Authority:** The Product Contract wins on behavior, the Key Technical Decisions on mechanism, and units add only file-level detail.
- **Execution profile:** One change on the current branch, with every unit.
- **Stop conditions:** Stop and ask if a type comparison would need data the TUI does not receive today, or if it would change the group view's numbers.
- **Finishing:** `ce-work` implements and verifies locally. The user decides when to merge and push.

---

## Product Contract

### Summary

The Allocation screen gains a toggle. **By group** is the screen as it is today: allocation groups, the current share against the profile target, and the next-contribution suggestion. **By type** compares what you bought: one row per asset type with its value, share of the portfolio, number of assets and return. The toggle is the way to see ETFs next to stocks, FIIs and the others, now that ETFs no longer have their own allocation group.

### Problem Frame

Since ETFs count toward the group of what they hold, the allocation screen no longer shows how much is in ETFs. The user still wants that number and wants to compare it with the other kinds of asset. It belongs beside the allocation because it is the same money cut another way, so it is a mode of the same screen, not a new sidebar entry.

### Requirements

**Toggle**

- R1. On the Allocation screen, `t` switches between By group and By type. The mode survives leaving the screen and coming back during the session; a new session starts on By group.
- R2. The first line of the panel shows both modes with the active one marked, `‹ By group ›   By type`, so the mode is never ambiguous. The key help line shows `t` with the mode it switches to.
- R3. By group keeps every current behavior and number: bars with target ticks, the `now` and `goal` columns, the `◀` marker and the next-contribution line.

**By type**

- R4. One row per asset type that has held assets, largest value first: ETFs, Stocks, FIIs, Fixed income (CDB, LCA, LCI and other fixed income), Tesouro, BDRs, Crypto, and Other for an asset whose class is none of these. A type with nothing held is not shown.
- R5. Each row shows the type's bar, its value in R$, its share of the portfolio, how many assets it holds, and its return on cost, signed and in green or red.
- R6. A type's bar is split into segments in the ink of each allocation group its money counts toward, biggest segment first, so the ETF bar shows at a glance what the ETFs hold. An ETF without a known exposure contributes a segment in the Other grey.
- R7. There is no target, tick or next-contribution suggestion in By type; targets stay per group.
- R8. Under the rows, a line describes the focused type: for a type that spans more than one group, its name and the R$ amount per group in each group's ink (for ETFs: "ETFs → International R$ 8.950,00 · Stocks R$ 7.130,00 · Tesouro R$ 2.340,00"); otherwise its name, value and asset count, as By group does.
- R9. `↑/↓` moves the focus between types, and `enter` opens the detail screen listing that type's assets, with the same columns and per-asset breakdown as the group detail.

**Values**

- R10. A type's value and share use exactly the valuation the group view uses, so the By type total equals the By group total for the same data.
- R11. Labels exist in English and Portuguese.

### Acceptance Examples

- AE1. With BOVA11 (stocks exposure), IVVB11 (international) and PETR4 held, By type shows an ETFs row with both ETFs and a Stocks row with PETR4, and the ETFs bar has a blue and a purple segment.
- AE2. Pressing `t`, then `esc` to the menu, then opening Allocation again shows By type; pressing `t` again shows By group with the same numbers as before the toggle.
- AE3. On the ETFs row, `enter` opens a detail titled "Allocation › ETFs" listing only ETFs.
- AE4. A portfolio with no FIIs shows no FIIs row in By type.

### Scope Boundaries

- No targets per type.
- No new sidebar entry and no API change.
- The single all-types bar (mock option B) is not part of this change.

---

## Planning Contract

### Key Technical Decisions

- KTD1. **Types are a TUI concept.** A fixed list maps classes to types in the TUI, next to the allocation groups. Assets are read from `ctx.assets`, the same slice the group view uses.
- KTD2. **Segment inks come from `groupForAsset`.** Each asset's value goes to the segment of the group it counts toward, so the Banknote Rule holds: ink still means allocation group, and ETFs get no colour of their own.
- KTD3. **One scale per view.** By type scales bars so the largest type share, rounded up to ten, fills the bar, like `allocationScale` does for groups.
- KTD4. **The detail screen takes a selection, not just a group.** The navigation message carries a kind of selection (group or type) and an index; the detail screen filters by whichever it receives. Existing group navigation keeps working unchanged.
- KTD5. **The mode lives on the Allocation screen.** Screens are created once per session, so a field on the screen survives navigation without touching the shared context.

### Implementation Units

### U1. Group holdings by type

- **Goal:** A pure function that returns the type rows for a set of assets and quotes: name, value, cost, count, per-group amounts, sorted by value, empty types dropped.
- **Files:** `internal/tui/allocation_types.go` (new), `internal/tui/allocation_types_test.go` (new).
- **Patterns to follow:** `allocationRows` and `portfolioAssetValue` in `allocation.go`.
- **Verification:** Tests cover AE1 and AE4, sorting, the Other type, an ETF without exposure, and that the type total equals the group total (R10).

### U2. Render By type and the toggle

- **Goal:** The Allocation screen gets a mode, the `t` binding, the mode line, the type bars with segments, the focused-type line and the help entry (R1 to R9 except `enter`).
- **Files:** `internal/tui/allocation.go`, `internal/tui/allocation_types.go`, `internal/i18n/i18n.go`, tests.
- **Patterns to follow:** `renderAllocationBars`, `allocationBar`, `focusRow`; the DESIGN.md Allocation component.
- **Verification:** A test drives the screen: `t` switches modes and back with unchanged group numbers (AE2), the mode line marks the active mode, By type shows no target column.

### U3. Open a type's assets

- **Goal:** `enter` in By type opens the detail screen filtered to that type (R9, AE3).
- **Files:** `internal/tui/navigation.go`, `internal/tui/model.go`, `internal/tui/allocation_detail.go`, tests.
- **Verification:** A test opens the ETFs detail and sees only ETFs; the existing group detail tests still pass.

### U4. Document the component

- **Goal:** DESIGN.md describes the toggle, the mode line and the segmented type bars; the todo item for seeing ETF totals is checked.
- **Files:** `DESIGN.md`, `todo.md`.

---

## Verification Contract

- `go test -race ./...`, `go vet ./...` and `golangci-lint run ./...` pass.
- A rendered capture of both modes at 112×22 shows aligned columns and the mode line.

## Definition of Done

Every requirement above is met, the checks pass, and the change is committed on the branch without Claude attribution.
