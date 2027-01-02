---
title: Custom investor profile
type: feat
artifact_contract: ce-unified-plan/v1
product_contract_source: ce-plan-bootstrap
execution: code
date: 2027-01-02
---

# Custom investor profile

## Goal Capsule

- **Objective:** A user can set their own allocation targets, one per group, and Plutus then measures their portfolio and suggests the next contribution against those targets, exactly as it does for the three fixed profiles.
- **Product authority:** The user's request ("a screen that lets the user create their own custom investor profile") and the three answers in this session: one custom profile per user, it starts from the current profile, and it can't be saved until it adds up to 100%.
- **Open blockers:** None.

---

## Product Contract

### Summary

Switch profile gets a fourth option, "Custom" ("Personalizado"). Opening it shows an editor with one target per allocation group and a live preview of the portfolio against those targets. Saving makes Custom the active profile. The targets are stored per user, so they survive restarts and switching away to a fixed profile and back.

### Key Decisions

- **One custom profile per user.** Governs R1, R7. (session-settled: user-directed — chosen over several named profiles.)
- **The first edit starts from the current profile's targets.** Governs R3. (session-settled: user-directed — chosen over an even split or all zero.)
- **The targets must add up to exactly 100% before saving.** Governs R5. (session-settled: user-directed — chosen over scaling to 100% on save.)
- **Targets are whole percentages,** like the fixed profiles. Governs R4.

### Requirements

**Choosing and editing**

- **R1.** Switch profile lists Conservative, Balanced, Aggressive and Custom, and the active one keeps its `· current` suffix. On Custom the preview shows the stored custom targets, or the current profile's targets when none exist yet.
- **R2.** `enter` on Custom opens the editor. `e` on Custom also opens the editor, and the key help names it. `enter` on a fixed profile switches to it, as today.
- **R3.** The editor opens with the stored custom targets, or the current profile's targets the first time.

**The editor**

- **R4.** It shows the six groups in allocation order, each with a whole-number target from 0 to 100. `↑/↓` moves between groups, `←/→` changes the focused target by 1, and typing digits replaces the focused target (backspace deletes a digit).
- **R5.** A total line shows the sum. At exactly 100% it is plain text. Otherwise it is red and says how much is missing or over, and `enter` does not save.
- **R6.** Below the targets, the allocation bars preview the portfolio against the targets being edited, with the ▲/▼ markers and the Next contribution line, as on the Switch profile preview.
- **R7.** `enter` at 100% saves the targets and makes Custom the active profile, then returns home. `esc` leaves without saving. An API error shows in red under the editor and keeps the edits.

**Everywhere else**

- **R8.** With Custom active, home, Allocation and the profile preview use the custom targets, and the sidebar footer and titles name the profile "Custom" / "Personalizado".
- **R9.** Switching to a fixed profile keeps the stored custom targets, so switching back to Custom restores them without editing.
- **R10.** The API rejects custom targets that are not six known groups with whole values from 0 to 100 adding up to 100, and it rejects "custom" as a profile when there are no targets.
- **R11.** All new labels exist in Portuguese and English, and the screen follows DESIGN.md (one focused panel, magenta `›` on the focused group, red only for the total error).

### Acceptance Examples

- **AE1.** Covers R3. A Balanced user opens Custom for the first time: the editor shows 29/20/17/17/14/3.
- **AE2.** Covers R4, R5. The user sets Stocks to 35: the total reads 106%, in red, with "6% over", and `enter` does nothing. Lowering FIIs to 14 brings it to 100% and `enter` saves.
- **AE3.** Covers R7, R8. After saving, home's sidebar reads "Personalizado", and the allocation bars and Next contribution use the custom targets.
- **AE4.** Covers R9. The user switches to Aggressive, then back to Custom with `enter`: the saved custom targets are active again without opening the editor.
- **AE5.** Covers R10. PATCH with targets that add up to 99 returns 400, and so does `{"profile":"custom"}` for a user with no stored targets.

### Scope Boundaries

- No names, several custom profiles or deleting the custom profile.
- The fixed profiles' targets stay in code and cannot be edited.
- No change to how the allocation math works, only to where the targets come from.

---

## Planning Contract

**Product Contract preservation:** new plan, no upstream contract.

### Key Technical Decisions

- **KTD1. Store the targets as a JSONB column on `users`.** A new migration adds `custom_targets JSONB` (nullable) and widens the `profile` check to allow `custom`. It's one row per user and the six values always travel together, so a side table adds nothing. The values stay whole numbers, so JSON cannot lose precision.
- **KTD2. The targets travel on the user.** `portfolio.User` gains `CustomTargets` (group → percent, omitted when empty). `GET /users` returns it, and `PATCH /users?user=` accepts `{"profile": "...", "customTargets": {...}}`. With `customTargets` present, the store validates and saves them. With profile `custom` and no targets in the body, it uses the stored ones, or returns 400 when there are none. Existing clients sending only `profile` keep working.
- **KTD3. One source of targets in `portfolio`.** A `Targets` type and a `TargetsFor(profile, custom)` function replace direct lookups: fixed profiles return their table, and Custom returns the stored set, falling back to Balanced when it's missing. `ValidTargets` holds the R10 rules, shared by the handler, the store and the TUI editor.
- **KTD4. The TUI passes targets, not a profile, to `allocationRows`.** Home, Allocation, the profile preview and the editor preview all call it with a target set, so the editor can preview unsaved targets without another code path. `appContext` keeps the user's custom targets next to `profile`, updated wherever `profile` is.
- **KTD5. The editor is its own screen** (`screenCustomProfile`, `internal/tui/custom_profile.go`), opened from Switch profile. It follows the edit-asset form for focus and typing, and the profile screen for the preview and saving states.

### Implementation Units

### U1. Targets model and validation

**Goal:** Custom is a known profile with its own target set, and there's one rule for what a valid set is.
**Requirements:** R8, R10.
**Dependencies:** none.
**Files:** `internal/portfolio/profile.go`, `internal/portfolio/user.go`, `internal/portfolio/profile_test.go`.
**Approach:** add `ProfileCustom` to `Profiles` after the fixed three. Add the `Targets` type, `TargetsFor` and `ValidTargets` (per KTD3). `ProfileTarget` remains for fixed-profile callers.
**Test scenarios:**
- `TargetsFor(custom, set)` returns the set, and `TargetsFor(custom, nil)` returns Balanced.
- `ValidTargets` accepts each fixed profile's table and a 100/0/0/0/0/0 set.
- `ValidTargets` rejects a sum of 99 or 101, a missing group, an unknown group, a negative value, a value over 100 and a fraction.
- Every fixed profile's table still adds up to 100.

### U2. Storage and API

**Goal:** Custom targets persist per user and round-trip through `/users`.
**Requirements:** R9, R10; AE5.
**Dependencies:** U1.
**Files:** `migrations/000008_custom_profile.sql`, `internal/api/store/store.go`, `internal/api/store/user.go`, `internal/api/handlers/users/edit.go`, `internal/api/handlers/users/edit_test.go`, `internal/api/api_test.go`.
**Approach:**
1. The migration widens the check constraint to include `custom` and adds `custom_targets JSONB`. Its Down step sets custom users back to balanced before restoring the old constraint.
2. `Users` and `UpdateUserProfile` read `custom_targets` into the user.
3. `UpdateUserProfile` takes the optional targets. It saves them when given, and resolves `custom` without targets per KTD2, all in one statement.
4. The handler decodes `customTargets` and returns 400 for invalid targets or a custom profile without any.
**Test scenarios:**
- Covers AE5. Targets that add up to 99 return 400, and the store is not called.
- Covers AE5. `{"profile":"custom"}` for a user with no stored targets returns 400.
- `{"profile":"custom","customTargets":{…100…}}` returns 200 with the targets on the user.
- `{"profile":"aggressive"}` for a user with stored targets returns 200 and keeps the targets.
- The existing profile tests still pass.
- A live check on a scratch database: run the migration up and down, then PATCH and GET a custom user.

### U3. Targets through the TUI

**Goal:** Every allocation view uses the user's active targets.
**Requirements:** R1, R8.
**Dependencies:** U1.
**Files:** `internal/tui/allocation.go`, `internal/tui/main_menu.go`, `internal/tui/profile.go`, `internal/tui/model.go`, `internal/tui/user.go`, `internal/tui/commands.go`, `internal/i18n/i18n.go`, tests in `internal/tui/allocation_test.go` and `internal/tui/screens_test.go`.
**Approach:** `allocationRows` takes a target set (KTD4). `appContext` gains the custom targets, set when a user is picked and when a profile update comes back. `profileLabel` knows Custom. The profile list shows four rows, and the preview for Custom uses the stored set, or the current profile's set before there is one. `updateProfile` can send targets.
**Test scenarios:**
- Covers AE3. With Custom active and stored targets, home's bars show the custom target percentages and the sidebar names "Custom".
- The Switch profile preview on Custom shows the stored custom targets.
- `enter` on a fixed profile still PATCHes only the profile.
- Covers AE4. `enter` on Custom with stored targets PATCHes `profile: custom` and returns home, without opening the editor.

### U4. The editor screen

**Goal:** Edit, check and save the custom targets.
**Requirements:** R2–R7, R11; AE1, AE2.
**Dependencies:** U3.
**Files:** `internal/tui/custom_profile.go` (new), `internal/tui/custom_profile_test.go` (new), `internal/tui/profile.go`, `internal/tui/navigation.go`, `internal/tui/model.go`, `internal/i18n/i18n.go`.
**Approach:**
1. The screen keeps six whole-number targets and a focus index, seeded per R3 when it opens.
2. Keys per R4. Typing replaces the focused target on the first digit, as the edit-asset fields do.
3. The view shows the target rows, the total line (R5), a rule, and the allocation bars for the edited targets with Next contribution pinned to the bottom (R6).
4. `enter` at 100 sends the targets and the custom profile. On success it returns home, and on error it shows the error and keeps the edits (R7).
5. From Switch profile, `enter` on Custom without stored targets and `e` on Custom open this screen.
**Patterns to follow:** `edit_asset.go` (focus, typing, saving and error states), `profile.go` (preview and `pinBottom`).
**Test scenarios:**
- Covers AE1. A Balanced user opens the editor for the first time: the rows show 29, 20, 17, 17, 14 and 3.
- Covers AE2. `→` six times on Stocks: the total reads 106% with "6% over", and `enter` sends nothing. Then 14 typed on FIIs: the total reads 100% and `enter` sends the six targets with profile custom.
- `←` never goes below 0 and `→` never above 100. Typing 250 keeps the target at 100 or lower.
- `esc` returns to Switch profile and sends nothing. Reopening shows the stored targets, not the discarded edits.
- The preview bars' target column follows the edited values.
- An API error shows in red and the edited values stay.
- At 80×24 every line fits inside the panel.

### U5. Design doc

**Goal:** DESIGN.md describes the custom profile editor and the fourth profile option.
**Requirements:** R11.
**Dependencies:** U4.
**Files:** `DESIGN.md`.
**Test expectation:** none (documentation).

### Scope Boundaries (planning)

- Considered and not built: an undo on the editor. `esc` already discards every edit.
- Considered and not built: moving the fixed profiles into the database. Nothing asked for it, and the custom targets don't need it.

### Verification Contract

- `go test -race ./...`, `go vet ./...` and `golangci-lint run ./...` pass with 0 issues.
- The migration runs up and down on a scratch database, and a custom profile round-trips through PATCH and GET on it.
- Captures of Switch profile and the editor at 100 and 80 columns, in Portuguese and English, fit inside the panels.

### Definition of Done

- U1–U5 are complete and AE1–AE5 pass.
- Existing users keep their profiles, and the three fixed profiles behave as before.
