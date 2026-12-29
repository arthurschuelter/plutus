# Product

<!-- impeccable:product-schema 1 -->

## Platform

terminal (Go, Bubble Tea TUI backed by the Plutus HTTP API). Not one of web/ios/android/adaptive.

## Users

One person managing their own investment portfolio. They open the TUI in two situations:
- **Quick check-ins:** a short look at how the portfolio is doing.
- **Monthly rebalancing:** deciding where the next contribution should go.

The data model supports multiple users and investor profiles, but the primary user is a single owner.

## Product Purpose

Plutus tracks a Brazilian investment portfolio (stocks, BDRs, ETFs, FIIs, fixed income such as CDB/LCA/LCI/Treasury, and crypto) and helps with future decisions. Success is answering two questions fast:
1. **Where should my next money go?** Actual versus target allocation for the chosen investor profile.
2. **How am I doing?** Total value, gain or loss against cost, and which holdings moved.

Keeping holdings accurate (editing quantity, invested value, price, and average price, and liquidating fixed income) is a supporting job.

## Positioning

A personal, keyboard-first tool tied to the owner's own investor profile (conservative, balanced, aggressive) and its allocation targets. It is not a brokerage dashboard.

## Operating Context

The user runs `make tui` in a terminal alongside the local API (`make server`, Postgres and Redis through Docker Compose). Quotes come from the API (Redis-cached, Postgres fallback). Amounts are in BRL.

## Capabilities and Constraints

- Screens today: user select, investor profile, main menu, stocks/holdings table, allocation (actual vs target bars), allocation detail with target share, and asset edit/liquidation.
- The TUI reads all data through the API and never from local files.
- Asset classes: STK, BDR, ETF, FII, CDB, LCA, LCI, TRS, CRY. Fixed-income assets have no symbol and no live quote.
- Must stay on Bubble Tea, Bubbles, and Lip Gloss.
- Must keep working at the default 80x24 terminal size.
- Not built yet: adding or removing assets, transaction history, manual price refresh.

## Brand Commitments

- Product name **Plutus**.
- **Magenta accent** (ANSI 256 color 205) is part of the identity.
- Keyboard conventions: `j`/`k` and arrows to move, `enter` to open or edit, `esc` back, `r` reload, `q` quit.
- English and Brazilian Portuguese localization (EN / PT-BR), with locale-aware number formatting.

## Evidence on Hand

Seeded demo users and portfolio in the database. There are no screenshots, testimonials, or external brand assets.

## Product Principles

1. Answer "where does the next money go" and "how am I doing" with as few keystrokes as possible.
2. The keyboard is the interface; every action is reachable without a mouse.
3. Numbers are the content: precise, aligned, and locale-correct.
4. Personal and private: built for one owner's own portfolio.
