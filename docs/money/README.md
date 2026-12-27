# Money

The family's budget on the wall, read from whichever budget app the parents use. Today that is YNAB; the budget is moving to Actual Budget ([D-1](../requirements.md)), so nothing past the app's own package may know which app it is.

This is the plan for the money module: what it is for, what it reads and how, the shape every app is said in, the screens and widgets, and the work in phases. Phase 1 is built (section 7).

## 1. What it is for

From the requirements ([FIN-1..7](../requirements.md), [how-we-use-it.md](../how-we-use-it.md)):

| # | Goal | Requirement |
|---|---|---|
| G1 | The budget is read from the parents' budget app on its own, every hour, with no typing | FIN-1, D-1 |
| G2 | The wall shows how the month is going as bars, shares and words, never an amount | FIN-2 |
| G3 | A parent can see the real numbers, behind the PIN, for a few minutes | FIN-3, PRO-6, PRO-7 |
| G4 | Transactions waiting in the budget app are shown, and a parent can approve them from the dashboard | FIN-4 |
| G5 | Spending against the month's plan, and how much flexible money is left | FIN-5 |
| G6 | Savings pots, the emergency fund, debt paid down | FIN-6 |
| G7 | How the year went against what the family said matters (annual priorities) | FIN-7, GOL-4 |
| G8 | A goal can follow the budget instead of being kept by hand (Goals' money plug-in) | GOL-7 |
| G9 | What the family asks to buy, and the parents' answers, live on the server | ADM-19 |
| G10 | A kid can be shown their own category and nothing else | [visibility.md](../visibility.md) |

The rule under all of it: **an amount is kept, to work out shares from, and never sent to a screen** unless a parent has unlocked it (G3). Who sees which part is the server's answer to who is asking (`kit.Sees`), never the screen's.

## 2. What is read, and how

| What | YNAB (`internal/money/ynab`) | Actual (planned) | Kept in |
|---|---|---|---|
| Which budgets | `GET /plans` (YNAB calls a budget a plan since 1.79) | the sidecar's `GET /v1/budgets` | the integration's `budget` setting |
| Months | `GET /plans/{id}/months`, then `/months/{month}` per month: the month's income, and each category's budgeted, activity, balance, goal type, target, percent | `GET /v1/budgets/{id}/months/{month}`: income, and budgeted, spent, balance, carryover; target from `.../categories/{id}/template` | `money_categories`, a row per category per month, a year back; `money_income`, a row per month (migration `00085`), written and forgotten with the month |
| Accounts | `/accounts`, by delta (`last_knowledge_of_server`) | `/accounts` whole | `money_accounts` |
| Payees | `/payees`, by delta | `/payees` whole | `money_payees` |
| Transactions | `/transactions?since_date=`, by delta; a matched transaction that is not kept forces a whole read | `/accounts/{id}/transactions` whole | `money_transactions`, a row per transaction and per line of a split |
| Scheduled | `/scheduled_transactions` whole | `/schedules` whole | `money_scheduled`, with a row per line |
| How far each kind was read | YNAB's server knowledge, as the cursor | none: always whole | `money_reads` (app, budget, cursor, when last whole) |

**YNAB** is OAuth, read-only, one connection for the household, 200 calls an hour per token. A read is about eight calls once the year is kept. Every kind is read whole once a day, so a wrong delta never lasts.

**Actual** has no HTTP API of its own: its server only syncs a SQLite file and CRDT messages, and the budget numbers (spent, balance, carryover) are worked out by its client, not stored. Reading it from Go directly would mean writing Actual's budget engine again. The path is **[actual-http-api](https://github.com/jhonderson/actual-http-api)** as a sidecar container. It is maintained, released monthly with Actual, and is `@actual-app/api` behind REST. Go calls it like any outside system:

- Secrets: `INTEGRATION_ACTUAL_API_KEY` (the sidecar's own key, sent as `x-api-key`). The sidecar holds the Actual server password or a budget-scoped API key, and, if the budget is end-to-end encrypted, its password.
- Settings: the sidecar's address, and which budget (its sync id).
- It reads whole every time (`source.Batch.Whole`), which Money already handles. It is one more container (Node 22) beside the server; our own image stays distroless.
- Amounts are cents; the adapter multiplies by ten to milli. Dates are `YYYY-MM-DD`. Accounts have no type, only on or off budget, so the adapter says `other_asset`, or `other_liability` for an off-budget account below zero. A parent can correct the kind later if Goals needs it.

**Moving from one app to the other.** Each app is its own integration (`ynab`, `actual`), so both can be connected while the family moves. Only one is read: a Money setting names it. Switching empties the tables and reads the new app whole. A visibility rule names a category by the app's own id, so a rule given in YNAB does not carry to Actual. The switch should offer to carry each rule to the category of the same name (phase 6).

## 3. The seam

```
internal/money/source   Money's words: Category, Account, Payee, Transaction, Scheduled,
                        Target, AccountKind, Frequency, Cleared; the App and Reader interfaces
internal/money/ynab     YNAB → those words (JSON, codes, delta, matched pairs)
internal/money/actual   Actual → those words (planned)
internal/money          the sync (sync.go), the tables (queries.go), the screens' reads (read.go),
                        visibility (things.go)
```

- An `App` declares its integration (key, name, secrets, OAuth or not, its own fields) and can `Check`, list `Budgets`, `Open` a read and give a `Link` ("Open in YNAB").
- A `Reader` is one read: `Months`, `Month` (a `source.Month`: what came in, and the categories), `Accounts`/`Payees`/`Transactions` from a `Cursor` (`""` is whole), `Scheduled`. A `Batch` says whether it is whole, what was deleted, and the next cursor.
- Money adds what every app shares: the budget choice, the hourly sync, Admin's holdings, the log of what changed (names, never amounts).

**Money's words**, held in the schema by `CHECK`s (migration `00029_money_normalized.sql`):

| Thing | Words |
|---|---|
| Account kind | `checking`, `savings`, `cash`, `credit_card`, `line_of_credit`, `mortgage`, `loan`, `investment`, `other_asset`, `other_liability`. Owed: card, line of credit, mortgage, loan, other liability (`AccountKind.IsOwed`) |
| Category target | `''` none, `spend` (planned spending), `set_aside` (a set amount each month), `balance`, `balance_by` (by a date), `debt`. The last three are pots, the rest limits (`TargetKind.IsPot`). With how many months apart it falls due (`EveryMonths`, 0 when it does not repeat or the app does not say), and for a `balance_by` target the month it is due (`Due`, migration `00039`) |
| Frequency | `once`, `daily`, `weekly`, `every_other_week`, `twice_a_month`, `every_4_weeks`, `monthly`, `every_other_month`, `every_3_months`, `every_4_months`, `twice_a_year`, `yearly`, `every_other_year`, `other` |
| Cleared | `uncleared`, `cleared`, `reconciled` |
| Amounts | whole thousandths of the currency (`_milli`): YNAB's unit; Actual's cents times ten |

**Limits, pots and sinking funds.** It is an envelope budget: money set aside in a category is for that category. A category is either this month's spending money (a **limit**) or money that **builds up** (a **pot**): a savings or debt target, or a **sinking fund**, a spending target that falls due less often than every month (the escrow, Christmas, a yearly bill: `Target.IsSinking`, migration `00030`). A parent can say of any category that it is spending money or that it builds up (Admin, Money; `money_category_kinds`), and that comes first.

**Quiet categories.** A category that is spending money by its target, that no parent has sorted, with money in it now, money set aside in its quiet months and nothing spent for at least three months in a row (this one included, of the months kept) looks like a sinking fund with no target. `GET /money/categories` says so (`quiet`, with `quietMonths` for every category), and a parent answers with the kind they already set: building to make it a fund, spending to keep it. Either answer is a choice, and a chosen category is never asked about again.

**Money in and out.** What went out in a month is every kept category's spending, hidden ones too (refunds make it less; YNAB's credit card payments and ready to assign are not read, so a card paid is not counted twice). What came in is the app's own income for the month: YNAB's money in to be assigned, never a transfer. Out is said as a share of in (`outOfIn`): 100 is all of it spent, more is more out than came in, 999 at most, and a month with nothing either way has no share. Income is never written to the log, not even that it changed.

**How much of a limit is used**: of what there was to spend this month (what is available, carried over or not, and what was spent), how much is spent. 100 is used up, which is fine; more is over, which is the only coral. Added up for a group or the whole budget (Left to spend), a limit brings only this month's money: what was spent, and of what is left no more than was set aside this month. YNAB's credit card payments and ready to assign are not spending and are not read.

What was YNAB's alone and is gone from the tables: the flag color and the matched transaction's id (the adapter deals with matched pairs itself).

## 4. The screens

The Money page is a board (`MoneyPage`, `isParentsBoard`), closed to all but the parents until one of them opens it. Every tile shows what the server sends its reader.

### Widgets

| Widget | Status | Shows | Who | Phase |
|---|---|---|---|---|
| `money.budget` This month's budget | built | Each limit as a bar against the day of the month, fullest first | Any board; reader's categories | done |
| `money.year` How the year is going | built | One limit, a mark per month: under or over | Any board; follows a category | done |
| `money.category` One budget category | built | One category as a big bar with its pace words. One tile for each category the reader is sent (`useChoices`): the kid's own "fun money" tile | Any board | done |
| `money.left` Left to spend | built | How much is left against how much of the month has gone (FIN-5): the whole budget, or a group or limit a parent links it to | Any board; reader's limits | done |
| `money.pots` Pots | built | Pots (balance, balance by, debt) as bars toward their target, the nearest first | Any board; reader's categories | done |
| `money.coming` Coming up | built | What is scheduled in the next two weeks: who is paid and the day, money coming in, never how much | Whoever is given Transactions and bills | done |
| `money.review` To review | built | How many transactions wait for approval or a category, and the link to the app | Whoever is given Transactions and bills | done |
| `money.approvals` Waiting for a yes | cut | Approving was cut from the first version (22 Dec); the tile was removed in #109 | Parents | none |
| `money.decided` Decided | cut | Went with approvals (#109) | Parents | none |
| `money.checkin` Monthly check-in | design first | Removed in #109; no server until a check-in is designed | Parents | 4 |
| `money.numbers` The numbers | new | With the PIN: the month's real amounts by group, and the accounts | Unlocked parent only | 3 |

Default Money board: budget (2x2), left to spend (2x1), pots (2x2), coming up (2x1), to review (1x1), year (2x1), check-in (2x1). Today can carry `money.left` and a kid's page their `money.category`.

### Metrics (what a goal or tile can follow)

Today each category is a metric. Phase 2 adds each **group** (a group's share is the sum over its categories) and **left to spend**. Goals' phase 8 adds account balances and spending by day as goal offers, read from these tables (section 8).

## 5. The API

| Route | Status | Answers |
|---|---|---|
| `GET /money/budget` | built | The month's categories as shares, with a year of months each; plus `spending` (each day so far as a share of the busiest day, with a level 0-4), `savings` (each month's pots as a share of the highest month and of their targets) and `went` (each limit's share of the month's spending, adding to 100, with `lastMonthPercent`); plus `goals` (each pot with a target: `due`, `forecast`, `lateMonths`, `addsPercent`, `needsPercent`) and `biggestDays` (the five costliest days and what each went on), and `savings` months carry `neededOfTarget`, the share each had to hold to be on time. All of them only over what the reader may see; amounts (`neededCents`, `addsCents`, `needsCents`, `spentCents` on a big day) only to a parent |
| `GET /money/budget` `groups`, `total` | built | Each group, and the whole budget, as a share over only the limits the reader is sent |
| `GET /money/budget` `flow` | built | Money in against money out: `inOutPercent` this month and for each month kept (`months`, oldest first), `inCents` and `outCents` only to a parent. Its own thing, `money.flow` (Money in and out), at the top level and not under the budget: a reader a parent has not given it gets no `flow` member at all |
| `money.share`, `money.flow` (outputs) | built | A category's share and money out against in as numbers a tile follows (`GET /outputs/read`, `internal/money/shares.go`): a limit's share of its limit used (capped at 100) with a status from how much of the month has gone, a pot's share of its target, with a year of `months`. A percent and words only, never an amount, to anyone. Who reads a category is who may see its thing; `money.flow` is read by whoever may see `money.flow`. The old tile links `money.category.<ref>` and `money.flow` answer the same, for good |
| `GET /money/coming` | built | Scheduled in the next N days: payee, day, category name, never an amount. A reader not given Transactions and bills gets no `items` member at all, and `isMoreForParents` |
| `GET /money/review` | built | Counts: waiting for approval, without a category; the app's link. A reader not given Transactions and bills gets no counts at all, and `isMoreForParents` |
| `GET /money/categories` | built | For a parent: each category as spending or building up, what its target makes it and why, what a parent chose, and `quiet` and `quietMonths` (section 3, quiet categories) |
| `PUT /money/categories/{ref}/kind` | built | For a parent: say a category is spending, building up, or (empty) leave it to its target |
| `GET /money/numbers` | phase 3 | Amounts, only to a parent with a fresh PIN session (`kit` refuses anyone else); `wire.Money` in cents and the currency |
| `POST /money/transactions/{ref}/approve` | phase 5 | Approve in the app (`source.Writer`); needs a write scope |
| `GET/POST /money/requests` | phase 4 | What the family asked to buy, and the answer |

## 6. The phases

| Phase | What | Goals met |
|---|---|---|
| **1. The seam** (built) | `source` words and interfaces, YNAB adapter, generic sync, normalized tables, integration key `ynab` | G1, groundwork for all |
| **2. The wall's money** (built) | groups and the whole budget as shares and metrics; left to spend, pots, one category, coming up, to review; "Transactions and bills" as a thing; Money board defaults | G2, G5, G6, G10 |
| **3. The real numbers** | the unlocked-parent read and `money.numbers`; the budget's currency kept from the app | G3 |
| **4. Asks and answers** | requests, decisions, check-in on the server (replacing `moneyStore.ts` samples), visibility per asker | G9 |
| **5. Approving** | `source.Writer` (approve, categorize); YNAB asks for write scope, a parent reconnects | G4 |
| **6. Actual** | `internal/money/actual` against the sidecar; the "read from" setting; carry visibility rules by name on a switch; compose and deploy for the sidecar | G1 for Actual |
| **7. The year** | the annual priorities: chosen groups against the year's plan, month marks; feeds "Our year" | G7 |

Goals' plug-in (G8) is Goals' phase 8 and builds on phase 1's tables.

## 7. Phase 1, as built

- `internal/money/source/source.go`: the words and the `App`/`Reader`/`Batch` seam.
- `internal/money/ynab/`: `ynab.go` (integration, check, budgets, months, the word maps), `ledger.go` (accounts, payees, transactions with the matched-pair rule, scheduled), `words_test.go`.
- `internal/money/sync.go`: the generic pull: months, then the ledger, each compared with what is kept before writing; whole once a day; another app or budget empties the tables first.
- `internal/money/service.go`: one integration per app, with Money's budget field, check, sync and holdings.
- `00029_money_normalized.sql`: the tables rebuilt in Money's words; they start empty and the next sync reads the budget whole.
- The integration key is now `ynab`. **Deploying it:** rename `INTEGRATION_BUDGET_CLIENT_ID`/`_SECRET` to `INTEGRATION_YNAB_CLIENT_ID`/`_SECRET`, point the YNAB OAuth app's redirect to `/api/v1/integrations/ynab/authorize/callback`, and connect once from Admin.

## 8. Who can get into Money

Nothing in Money is shown by the browser deciding to; every answer is cut down on the server (`kit.Sees`), and every test of it is table-driven over who is asking (`read_test.go`, `ledger_test.go`).

| What | Starts as | Opened by |
|---|---|---|
| The Money page | the parents' alone (`Closed` in `internal/modules`) | a rule on `money.page` |
| Each category, group, the whole budget | the parents' alone | a rule on `money.budget`, a group or a category; the nearest rule wins |
| A group's or the whole budget's share | added up from only the categories the reader is sent | follows the categories |
| Transactions and bills (coming up, to review) | the parents' alone | a rule on `money.ledger` only: giving a category or the whole budget does not open it. Anyone else is sent no list and no counts, never an empty list or zeros, and `isMoreForParents`, so a tile says it is the parents' rather than "Nothing coming" |
| Accounts | the parents' alone | a rule on `money.accounts` or one account (no screen reads them yet) |
| Real amounts (phase 3) | nobody but a parent with a fresh PIN | never a rule: no visibility setting can open them |
| Admin's view of what the sync holds | parents (Admin) | never |

A reader who may not see something is sent nothing, not a refusal, so a screen learns nothing of what it was not given. Nobody signed in is refused (401).

## 9. For Goals' phase 8

Goals' [phase-08-money-plugin.md](https://github.com/coltoneshaw/homedashboard/blob/goals/docs/docs/goals/build/phase-08-money-plugin.md) was written against the YNAB-shaped tables. What changed under it:

| Its plan | Now |
|---|---|
| `isOwed(kind)` over YNAB's account types, held by a table test | `source.AccountKind.IsOwed()`; the kinds are already Money's |
| `Open`: "Open in YNAB" and a constant address | `App.Link(budget)`: the label and address of whichever app |
| `Integration: Budget` (the constant) | the reading app's key (`ynab.Key` today); Money will say which app it reads |
| `matched_ref` (hypothesis 2 of P8.1) | gone from the table; the YNAB adapter never keeps the hidden half |
| `goal_type` / `goal_target_milli` / `goal_percent` | `target_kind` / `target_milli` / `target_percent`, in Money's words |
| `listReads` `FilledAt` for "the ledger was read" | unchanged (`read.FilledAt`); `Knowledge` is now `Cursor` |
| Migrations 00029–00032 reserved for Goals | Money took 00029. Whichever merges second renumbers its own (the store test refuses a gap) |
