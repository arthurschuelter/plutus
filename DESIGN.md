---
name: Plutus
description: A calm two-pane terminal workspace for one owner's portfolio, with allocation in banknote inks.
colors:
  plutus-magenta: "#ff5faf"
  ink-on-accent: "#080808"
  text: "#d0d0d0"
  muted: "#808080"
  faint: "#585858"
  border: "#444444"
  track: "#3a3a3a"
  row-focus: "#303030"
  tick-white: "#eeeeee"
  gain-green: "#87d787"
  loss-red: "#ff5f5f"
  note-blue-stocks: "#3d7cc9"
  note-orange-fiis: "#d9772e"
  note-teal-fixed-income: "#3e9a8a"
  note-yellow-treasure: "#d9a62e"
  note-purple-international: "#9b6bc2"
  note-sepia-crypto: "#a88c6a"
typography:
  title:
    fontFamily: "terminal monospace"
    fontWeight: 700
  body:
    fontFamily: "terminal monospace"
    fontWeight: 400
  label:
    fontFamily: "terminal monospace"
    fontWeight: 400
spacing:
  cell: "1ch"
  panel-padding: "1ch"
  sidebar: "20ch"
  sidebar-wide: "24ch"
  allocation-name: "15ch"
  allocation-numbers: "17ch"
components:
  panel:
    textColor: "{colors.border}"
    padding: "0 1ch"
  panel-focused:
    textColor: "{colors.plutus-magenta}"
    padding: "0 1ch"
  sidebar-item-active:
    backgroundColor: "{colors.plutus-magenta}"
    textColor: "{colors.ink-on-accent}"
  table-row-focus:
    backgroundColor: "{colors.row-focus}"
    textColor: "{colors.text}"
  allocation-bar-track:
    textColor: "{colors.track}"
    width: "6ch-44ch"
  allocation-target-tick:
    textColor: "{colors.tick-white}"
  key-help:
    textColor: "{colors.muted}"
    height: "1 line"
---

# Design System: Plutus

## Overview

**Creative North Star: "The Banknote Ledger"**

Plutus is a lazygit-style workspace: navigation in a left sidebar, one focused panel on the right, key help on the last line. Everything is drawn in terminal cells with ANSI 256 colors and box-drawing characters; nothing depends on images, nerd-font glyphs or mouse input. The home screen answers the two product questions at once: an Overview panel (total, invested, gain) above an Allocation panel that shows each class against its profile target and names the next contribution.

Color is spent with intent. A grey ramp carries all structure and text, magenta 205 marks focus and selection, green and red mean gain and loss (and which way an allocation should move), and the six Real banknote inks identify allocation classes. The result should read as calm and exact at 80x24, like lazygit and gh-dash, never busy or decorative.

**Key Characteristics:**
- Rounded box-drawing panels with the title set into the top border.
- Exactly one focused panel; its border and title turn magenta.
- Allocation bars in banknote inks on a dotted track, with a white tick at the target.
- Right-aligned, locale-formatted numbers (EN and PT-BR) as the main content.
- A single line of key help at the bottom of every screen.

## Colors

A grey ramp for structure, one magenta for focus, two signal colors for money moving, and six banknote inks for asset classes. Values are ANSI 256 indices except the banknote inks, which are truecolor hex; the hex in the frontmatter is the xterm rendering of each index.

### Primary
- **Plutus Magenta** (ANSI 205): focused panel border and title, the `›` selection marker, the Δ of the class chosen as next contribution, the "Next contribution →" lead, and the keys in key help.

### Neutral
- **Text** (252): names, values, ordinary rows.
- **Muted** (244): labels, unfocused panel titles (bold), target percentages, key-help descriptions, loading text, the "Other" class.
- **Faint** (240): the `─` rules between table and total, key-help separators.
- **Border** (238): unfocused panel borders.
- **Track** (242): the empty part of an allocation bar, a dotted checker of braille `⢕` cells (real dots in every terminal, unlike `░`, which many terminals draw as a flat fill).
- **Row Focus** (236): background of the selected holdings row.
- **Tick White** (255): the target tick on allocation bars.

### Signal
- **Gain Green** (114) and **Loss Red** (203): gain and loss amounts, percentages and the ▲/▼ arrow. The same pair marks allocation direction: a green ▲ on the class to increase, a red ▼ on the class to decrease. Loss red also carries errors and the liquidation prompt.

### Banknote Inks
One per allocation class, in `allocationGroups` order: **Stocks** R$ 2 blue (#3d7cc9), **FIIs** R$ 50 orange (#d9772e), **Fixed Income** R$ 100 teal (#3e9a8a), **Treasure** R$ 20 yellow (#d9a62e), **International** R$ 5 purple (#9b6bc2), **Crypto** R$ 200 sepia (#a88c6a); "Other" falls back to muted 244. ETFs have no group or ink of their own: each counts toward the group of what it holds, and the Holdings class column shows it as `ETF·STK`, `ETF·INT`, `ETF·FIX`, `ETF·TRS` and so on. Treasure (Tesouro Direto) is apart from Fixed Income (CDB, LCA, LCI); government-bond ETFs count toward Treasure. An ETF with no known exposure falls under "Other".

### Named Rules
**The One Focus Rule.** Magenta marks where the keyboard is: one focused panel, one `›` row. If two things on screen are magenta for unrelated reasons, one is wrong (the next-contribution Δ and line are the sole non-focus use).

**The Banknote Rule.** A banknote ink always means an asset class: bar fill, class name in the allocation summary and next-contribution line, the `▌` marker in allocation detail. It never decorates anything else.

**The Money Signal Rule.** Green and red appear only for gain, loss, errors and the direction an allocation should move (▲ increase, ▼ decrease), never for emphasis.

## Typography

**Font:** the user's terminal monospace. Plutus controls only weight (bold or regular) and color, never size or family.

### Hierarchy
- **Title** (bold): panel titles, totals rows, the focused field label, the selected class name.
- **Body** (regular, text 252): names, quantities, prices.
- **Label** (regular, muted 244 or faint 240): field labels, column headers, units and secondary context such as "· assets: 1".

Numbers are right-aligned in fixed-width columns and formatted by the locale (`1,620.00` / `1.620,00`). Percent deltas always carry a sign.

## Layout

- **Frame:** sidebar panel on the left (20 columns, 24 at terminal width ≥ 110), content area takes the rest; panels fill the terminal height minus one line for key help. Minimum frame 40x8; 80x24 is the design target.
- **Panels** are exact `width x height` boxes: 1-cell border plus 1-cell padding each side, so usable width is panel width − 4. Body lines are clipped and padded to fit.
- **Home:** Overview panel (5 rows) above the Allocation · <profile> panel. Beside the Overview numbers, flush right, sits the trend: a one-row braille sparkline of the last 30 days of value in magenta (faint `30 dias`), the asset growth over those 30 days, and the asset growth since the previous snapshot (`desde ontem`, or `desde DD/MM` when there was no snapshot yesterday). Both amounts are green ▲ or red ▼ and leave out new money, as Growth's asset growth does, and they are measured on snapshots only, so they agree with the Growth screen. Narrow panels use `30d` / `1d` and a 10-cell sparkline; when even that does not fit, or there are fewer than two snapshots, the trend is left out. The Allocation panel ends with `Melhor <asset> +x% · Pior <asset> y%` (by % gain, holdings with a quantity and a price, CDBs left out, names in their group ink), a blank row, then Next contribution; with fewer than two such holdings the line is left out.
- **User picker at startup:** one full-width panel titled "Plutus · Choose a user", no sidebar.
- **Sidebar:** one blank line, menu items, empty space, then user name (text) and profile (muted) pinned to the bottom.
- **Vertical rhythm:** allocation bars get a blank line between rows when the panel has room (`spreadRows`) and pack tight when it does not.
- **Responsive tables:** holdings drop the average-price column and shorten the gain column below 78 inner columns; the asset name keeps at least 10. Allocation bars grow from 6 to 44 cells with the panel.

## Elevation & Depth

Flat. No shadows or layered backgrounds; hierarchy comes from border color (238 vs magenta 205), weight, and the grey text ramp. The only filled background is the cursor row (236), used the same way in every list and table.

## Shapes

- **Panels:** rounded corners `╭ ╮ ╰ ╯` with `─ │` edges; the title sits in the top border as `╭─ Title ───╮`, separated from the rule by one space either side.
- **Rules:** a full-width faint `─` line separates a table from its total row and the allocation list from its summary.
- **Bars:** `█` fill, `⢕` dotted track, `│` target tick.
- **Growth chart:** braille line cells from the U+2800 block, two dots wide and four tall per cell.
- **Markers:** `›` for the selected row, `▌` in class ink for allocation-detail rows, `→` in the next-contribution line, `▲/▼` for gain direction (none at break-even, which renders muted) and for allocation direction (green ▲ increase, red ▼ decrease), `·` as the inline separator in titles and summaries.

## Components

### Panel
Quiet frame, loud when focused. Unfocused: border 238, title muted bold. Focused: border and title magenta bold. Only the active content panel is focused; the sidebar is focused only on the home screen.

### Sidebar navigation
Every cursor row looks the same: `›`, magenta bold text and a 236 background across the panel width (sidebar on home, holdings, allocation names, profile and user lists). In the sidebar off home, the active section is marked with magenta `›` text and no fill; other items are text 252 with a two-space indent. The profile list suffixes the active profile with a muted `· current`.

### Lists (user picker, profile picker)
Selected row: magenta bold with `›`; others text 252 indented two spaces. Secondary info (profile in parentheses) is muted on the selected row and faint otherwise.

### Holdings table
Faint header row, text rows, muted class and average-price cells, gain cells in green or red (faint when no price). The selected row gets the 236 background and a magenta `›` name. A faint rule and a bold total row close the table. Asset, class, quantity, total (price × quantity) and % gain always show; the unit price, the R$ gain and the average price join in that order while the asset name keeps 14 cells. `s` cycles the sort: the original order the API lists (the default), then by name and by class A to Z, by total, by gain in R$ and by % gain, each largest first, with rows lacking that number last and ties by name. The panel title names the active sort (`Holdings (27) · by total`, `Holdings (27) · original order`), the key help names the one `s` opens, and the sort lasts for the session.

### Allocation bars (signature)
One row per class: 15-cell name, bar, then `now` (text) and `target` (muted); the class furthest under its target (the next contribution) carries a green `▲`, and the class furthest over its target a red `▼`; a class within 1 point of its target is never flagged. A muted `now / target` header sits above the bars on every view. The signed `Δ` column is hidden for now (commented out in `renderAllocationBars`). The "Next contribution" line is pinned to the bottom row of its panel. The bar scale is the largest share or target rounded up to the next 10%, so bars compare within one view. The white tick sits at the target; where it falls inside the fill it is drawn on the class-ink background. Used on home, the Allocation screen (selectable, with a class summary line) and the profile preview.

### Allocation modes (By group / By type)
The Allocation screen has two modes, toggled with `t`; the key help names the mode `t` opens. The first line of the panel names both, the active one in magenta with chevrons and the other muted: `‹ By group ›    By type`. When they do not fit, only the active mode is named. By group is the Allocation bars above. By type compares what was bought: one row per asset type that has holdings (ETFs, Stocks, FIIs, Fixed income, Treasure, BDRs, Crypto, Other), largest first, with value, share, asset count and signed return in place of `now / target`; there is no target tick or next-contribution line. Each type's bar is split into the banknote inks of the groups its money counts toward, biggest segment first, so an ETF bar shows what the ETFs hold without ETFs getting an ink of their own. The summary line under the rule spells out a type that spans several groups, each amount in its group's ink (`ETFs → International R$ … · Stocks R$ …`). `enter` opens the detail listing that type's assets, each `▌` marker in the ink of its own group. The mode lasts for the session.

The allocation detail (`enter` on a group or type) lists its assets with quantity, value, gain, share and the even-split goal. The gain cell is green or red (faint when nothing was invested), and the total row carries the group's gain. R$ gain and % gain show when the panel is wide; narrower panels keep only the %, and then drop the goal column. The line under the table spells out the focused asset (`qty × price = value · invested … · return`) and is cut with `…` at the panel edge.


### Next contribution line
`Next contribution → <class in its ink, bold> · R$ amount → target%`: lead in magenta bold, amount in muted. When every class is within 1 point of target it shows a single green "on target" line instead.

### Growth chart
The Growth screen opens with a range bar (`1M 6M 1Y All`; the selected range gets the focused-row treatment, others muted) and a legend on the right. Below it, three summary lines: change in value (bold), new investment (text) and asset growth (green or red with `▲/▼` and a percentage). The chart fills the remaining rows. It plots two braille line series on a shared scale: value in magenta, money invested in muted. Where both fall in one cell, magenta wins. The faint scale on the left shows the top and bottom amounts without decimals, and the faint date axis underneath shows the first and last dates as `YYYY-MM-DD`. Days without a snapshot carry the previous value forward, so gaps read as flat steps. With one snapshot the chart is replaced by a muted note, and with none by the empty-state line.

### Custom profile editor
The profile picker lists Conservative, Balanced, Aggressive and Custom; `e` on Custom opens the editor, and so does `enter` before the user has saved custom targets (afterwards `enter` switches to them). The editor lists the six groups with a whole-number target each: the focused row gets the cursor-row treatment with the value in chevrons (`‹ 35% ›`), the others are text. `↑/↓` moves, `←/→` changes the target by 1, digits replace it (backspace drops one) and values stay between 0 and 100. A total row follows: bold at exactly 100%, red with "6% over" / "6% missing" otherwise, and `enter` saves only at 100%. Under a faint rule, the allocation bars preview the portfolio against the targets being edited, with Next contribution pinned to the bottom. `esc` discards the edits. An API error shows in red under the total and keeps them.

### Edit form
Asset name bold with class muted, then fields as `label: value`; the focused field's label is magenta bold with `›`, others muted. The cursor is static (no blink).

### Purchase form
Add asset (`a` on Holdings) reuses the edit form's field style: a focused field gets the magenta `›` and label, the others stay muted. While the Asset field has focus, up to five known assets are listed under it, one per line: symbol, class badge, latest price, and a faint `held N` when the user already owns some. The highlighted suggestion gets the magenta `›`. Assets whose symbol starts with the typed text come first, then those that contain it. A symbol no known asset matches adds a muted "new asset" note and a Type field, shown as `‹ type ›` when focused; choosing `etf` adds an Exposure field picked the same way. Once quantity and total are valid, a line shows the unit price paid beside the latest market price. Errors from the API appear in red under the form.

### Key help
One line under the frame, one space in: keys in magenta, descriptions muted, separated by two spaces. Content comes from each screen's bindings and is localized.

## Do's and Don'ts

### Do:
- **Do** draw every surface inside a `panel()` with its title in the top border.
- **Do** keep exactly one magenta-bordered panel on screen.
- **Do** use the banknote ink for a class wherever that class is named in allocation contexts.
- **Do** right-align numbers in fixed columns and format them through the translator.
- **Do** test every screen at 80x24 in EN and PT-BR.
- **Do** drop secondary columns (average price first) before truncating the asset name.

### Don't:
- **Don't** add colors outside the palette in `styles.go`; new roles map to an existing grey, magenta, signal or banknote token.
- **Don't** use banknote inks for status, emphasis or decoration.
- **Don't** use green or red for anything but gain, loss, errors and allocation direction.
- **Don't** use square or double box-drawing borders, drop shadows or filled panel backgrounds.
- **Don't** depend on nerd-font icons or emoji; markers stay within `› ▌ → ▲ ▼ · █ ⢕ │ ─`, plus braille cells for the growth chart.
- **Don't** show more than one line of key help.
