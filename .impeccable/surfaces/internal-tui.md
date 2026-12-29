---
version: 1
slug: "internal-tui"
primary_target: "internal/tui"
related_targets: []
---

# Surface: Plutus TUI (all screens)

- Scope: internal/tui, every screen (home/overview, holdings, allocation, allocation detail, edit asset, investor profile, user picker).
- Mode: operate. Terminal, Bubble Tea + Lip Gloss, must work at 80x24.
- Audience/job: one owner; quick check-ins ("how am I doing") and monthly rebalancing ("where does the next money go").
- Constraints: Plutus name, magenta 205 accent, j/k/enter/esc/r/q keys, EN + PT-BR. Feels wrong if busy, gimmicky, or broken at 80x24.
- Craft bar: lazygit, gh-dash.

## Direction contract

THESIS: A calm two-pane workspace like lazygit: navigation on the left, one focused panel on the right, and the allocation question answered on the home screen. Refuses the old full-screen menu-then-page flow.

OWN-WORLD: Rounded-border panels with titles set in the top border; the focused panel's border and title turn magenta 205, others stay grey 238. Allocation bars use Real banknote inks per class (blue, orange, teal, purple, yellow, sepia) with a white tick at the profile target. Green/red only for gain/loss.

STORY: The owner sees total, invested and gain, sees each class against its target, reads "Next contribution → <class> · R$ amount → target%", then opens holdings or allocation to act.

FIRST VIEWPORT: Left sidebar (20 cols, 24 when wide) with menu and user/profile at the bottom; right: Overview panel (5 rows) above the Allocation · <profile> panel with bars and the next-contribution line; key help on the last line.

FORM: canon (the category standard, chosen by the user) with the user's steer to use the banknote bar style; seed:3367aad6676ad6fb.

FINISH: "unreviewed and undocumented is unfinished; this build ends with the finish review, the verdict, DESIGN.md, and every shipping raster carrying its provenance"
