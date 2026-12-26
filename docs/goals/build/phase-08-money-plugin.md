# Phase 8. The Money plug-in

> **Historical, frozen 26 Dec 2026.** Kept as written and no longer updated. Goals was built in slices on main instead of these phases. The code and [10-decisions.md](../architecture/10-decisions.md) section 9 are the truth.

Status: a plan. Nothing here is built. The design this phase builds is [../architecture/09-plugins.md](../architecture/09-plugins.md), section 1; the contract it builds against is [../architecture/04-plugin-seam.md](../architecture/04-plugin-seam.md). This document is about the work: who builds what, in which files, in what order, and how it is proved. The rules every step follows are in [README.md](README.md), sections 5 to 8.

Names marked **new** do not exist on the working tree (`2a4d11b`). Everything else named in `internal/money`, `internal/apitest`, `internal/moduletest`, `internal/storetest`, `internal/kit` and `web/src/modules/money` was read there.

**What main gained after this was first planned** (`99efecb`, migration `00027_money_category_groups.sql`), and what it changes here:

| On main now | What it means for this phase |
|---|---|
| `internal/money/read.go`: `Service.Routes` with one operation, `get-money-budget` (`GET /money/budget`, `wire.MoneyBudget` and `wire.MoneyCategory` in `internal/wire/money.go`). It sends this month's budget as shares, never an amount, and only the categories `kit.Sees` lets its reader see. The budget is closed until a parent opens it. | Money's own screens are served. No step here builds or changes that route, and no offer goes through it: an offer answers amounts, to Goals, from Money's tables. `read.go` is in no step's owned files. It does read `spent_milli` and `goal_percent`, for the screens; the rule that an offer never does is unchanged and is checked in `offers.go`. |
| `money_categories.group_ref`: the budget app's own id for a category's group, kept per month (`category.GroupRef`, `namedCategory.GroupRef`); `''` for a month read before `00027` until that month is read again. `groupThing(ref)` is `money.group.<that id>`, and `chainOf(ref, groupRef)` is a category's chain for `kit.Sees`. | P8.3 is smaller: a group is picked and followed by its id. There is no hash of a name, and a renamed group goes on counting. |
| `web/src/modules/money`: `BudgetTile` and `YearSoFarTile` draw the server's answer (`useBudget.ts`); `money.budget` and `money.year` are no longer `isParentsOnly`; `metrics.ts` is a `MetricSource` over the same route; `MoneyPage` is a plain `BoardPage`; `moneyFixtures.ts` holds only what the family asked to buy and the check-in. The page `/money` is `Closed` in `internal/modules/modules.go`, so only the parents have it until one of them opens it. | P8.4 is smaller and one of its reasons is gone: `money.budget` may sit on a template board. |

**Migrations.** Main ends at `00028`. `00027` is Money's own and shipped; Goals' numbers are `00029` to `00032`. This phase adds no migration and takes no number.

## 1. Goal of the phase

Money becomes the first real plug-in and proves the seam. A parent can make a goal that follows an account's balance (saving up, paying down) and a goal that follows spending in chosen categories or one group (a weekly or a monthly limit), from ready-made templates that bring their own starting board.

**The proof is that this phase changes no file of Goals.** Every behavior a family sees for a budget-linked goal (the copy into entries, the windows, pause and resume, who sees it, the refused hand entry, the link out) is already Goals' behavior for any offer, built in phase 7 against the fake offer. Money only declares.

When the phase ends, these exist:

| What | Where |
|---|---|
| The explanation of why spending added up from transactions differed from the budget's own monthly figure in 29 of 2,704 category-months, as counts and signs, with the rule the spending offer follows because of it | [09](../architecture/09-plugins.md), section 1.3; one line in [10](../architecture/10-decisions.md) |
| `func (s *Service) GoalOffers() []home.GoalOffer` (**new**) with two offers, `money.balance` and `money.spending` | `internal/money/offers.go` (**new**) |
| Four **new** queries | `internal/money/queries.go` |
| Two `goalOffers` entries and four `goalTemplates` on Money's manifest | `web/src/modules/money/module.ts` |
| Money's two offers and four templates in the catalog | `docs/catalogue.json` (regenerated) |
| `TestAGoalFollowsTheBudget` green, against a budget app the test runs | `internal/money` |

These do not exist when the phase ends, on purpose: a migration, a new wire type, a new route (Money's one route, `get-money-budget`, is main's and is untouched), a job, a change to `internal/modules`, and any change under `internal/goals`, `internal/year`, `internal/wire/goals*.go` or `web/src/modules/goals`.

What round 11 fixed and this phase must hold:

| Point | How it is held |
|---|---|
| Savings and debt goals read the budget only. No typed balance, no "add an amount". | Both offers declare `Hand: home.GoalHandNone`. Goals refuses a hand entry and draws no log control for any such offer. |
| An "Open in YNAB" link. | The offer's `Open`. The label is Money's word; Goals writes none of it. |
| Such a goal cannot exist without the budget connected. | `Choices` has nothing to list and `Check` refuses while the ledger has never been read. |
| Weekly and monthly spending are both worked out from transactions, so they always agree. | The spending offer answers days and never a window. `money_categories.spent_milli` is never read by an offer. |
| A week that straddles two months is labeled as such. | Goals' label on its windows, for every weekly goal. Money does nothing. P8.5 asserts it. |
| A budget-linked goal is seen by parents only, and nobody can widen it. | `Audience: home.GoalAudienceParents` and `AudienceLocked: true` on both offers: a rule, not a prefill. `ValidGoalOffer` refuses a locked audience that is not parents, and refuses any offer whose unit is money without the lock. Both offers read real amounts, and [the Money README](../../money/README.md) (section 1, and the visibility table in section 8) sends real amounts to nobody but a parent; no visibility setting can open them. Goals refuses to create such a goal with `seenBy` other than parents, and refuses any later change that widens it (section 4.2, "The locked audience"). |
| There is no automatic money rule anywhere. | Nothing in this phase writes a visibility rule. Who sees a goal is the goal's own thing chain. |

### Hard rules for every step of this phase

1. **The dev database holds a real family budget.** No step reads it for a fixture. No amount, account, payee or category name from it is copied into any file, commit message, pull request, log or test. Findings are counts and signs only. Only P8.1 looks at it at all, and only as section 4.1 says.
2. **Tests run against a budget app the test runs.** The outside system is the `fakeYNAB` of `internal/money/money_test.go` behind `apitest.WithOutside`, with `apitest.WithSecrets` and `apitest.Authorize`, as `TestTheBudgetIsReadFromYNAB` does. Rows a table test needs are written by the test with made-up accounts and categories.
3. **Money's offer code never imports `internal/goals`** or any package under it, names no `goal_*` table in SQL or in a string, and never publishes on the `goals` topic. It imports `internal/home`, `internal/kit`, `internal/store`, `internal/dates` and `internal/quantity`.
4. **No module reads `os.Getenv`, builds an HTTP client or imports `net/http` to make a call** (`CLAUDE.md`, API contract). No offer function is handed an `outside.Conn`, and none asks for one.
5. **A read answers from Money's own tables**, at the finest grain, and never as a sum over a week or a month ([04](../architecture/04-plugin-seam.md), section 3.2, rules 3 and 4).
6. **A reading carries no payee, memo or name**, in `Ref`, in `Detail` or in a state sentence.

## 2. Depends on

| Needs | For | Why |
|---|---|---|
| Phase 2, step P2.5 (`home.GoalOfferer`, `home.GoalOffer` and its types, `home.ValidGoalOffer`, `internal/home/offertest`) and P2.1 (`internal/quantity`) | P8.2, P8.3 | The offers are written against these declarations and proved with `offertest.Contract`. |
| Phase 2, step P2.6 (the fake offer `example.waterings`) | P8.2, P8.3 | The worked example of an offer; the earliest point Money's server half may start. |
| Phase 7, step P7.2 (`goalOffers`, `goalTemplates`, `defineGoalOffer`, `defineGoalTemplate` in `web/src/shared/board`) | P8.4 | The manifest fields Money fills. |
| Phase 7, step P7.10 (`TestAnOfferBecomesAGoal` green) | P8.4, P8.5, and acceptance of P8.1 to P8.3 | The seam is accepted before a real plug-in is judged against it. |
| Phase 1, step P1.11 (the many-choice `Form` field) | P8.5 | The `categories` field of the spending offer is drawn by it. |

Docs to read before any step:

| Doc | Sections |
|---|---|
| [09-plugins.md](../architecture/09-plugins.md) | Section 1 whole. It is authoritative for offer keys, fields, readings, states, templates and test names. |
| [04-plugin-seam.md](../architecture/04-plugin-seam.md) | 3 and 3.2 (the declaration and the read contract), 7 (lifecycle), 8 (visibility), 10 and 10.1 (writing a plug-in and its tests) |
| [05-widgets-and-boards.md](../architecture/05-widgets-and-boards.md) | 4 (the widget catalog, for ids and sizes), 4.4 (what replaced `goals.money`), 7.6 (how a template supplies a board) |
| [07-backend-and-api.md](../architecture/07-backend-and-api.md) | 5.4 (the seam's operations the exit test drives), 10 (the wire types it decodes) |
| `docs/integrations.md`, `docs/sql.md`, `docs/visibility.md`, `docs/testing.md`, `docs/building-a-module.md` | The schemes the code must follow |
| `internal/money`: `service.go`, `queries.go`, `ledger.go`, `things.go`, `read.go`, `money_test.go`, `read_test.go`, `export_test.go` | What main has. `read.go` is the pattern for asking `kit.Sees` about a category (`sight.Can(false, chainOf(...)...)`). |

**Branches.** `goals/phase-08` is cut from `goals/phase-07` when phase 7's exit check has passed, and its pull request targets `goals/phase-07` ([README.md](README.md), section 6.2). Only the owner merges into `main`; nothing in this phase waits for that, or for anyone at the wall.

**Starting early.** P8.1 to P8.3 import nothing of Goals, so they may be built as soon as phase 2's exit check has passed, as step branches cut from `goals/phase-02`. They are merged into `goals/phase-08` when it is cut, before P8.4 starts; a change phase 7 made to `home.GoalOffer` in between is absorbed in that merge.

**The one real stop.** P8.1 looks at the owner's real budget and so runs only in the owner's own session or by an agent the owner has told to. An orchestrator does not start it. This is a genuine wait, the only one in the phase: P8.2, P8.4 and the balance half of P8.5 go on without it, and P8.3 waits for its rule (section 3, last point).

## 3. Lanes

```
server (one lane: every step is in internal/money)

   P8.1 explain the mismatch  ->  P8.2 the balance offer  ->  P8.3 the spending offer  --+
   (owner's session only: a real stop)                                                   |
                                                                                         v
web                                                                                    P8.5 exit
   [P7.10 accepted] ------------------------------------>  P8.4 manifest + templates ----+
                                                           (tandem with P8.2 and P8.3
                                                            when those run late)
```

- P8.1, P8.2 and P8.3 are serial in their files: they share `internal/money/queries.go`, `offers.go` and `export_test.go`. P8.2 needs nothing P8.1 finds but what it recorded about worked-back balances (risk 2), so when the owner has not yet run P8.1, P8.2 is built first and P8.1's queries are added after it.
- P8.4 touches only `web/src/modules/money` and the regenerated catalog. It runs in tandem with the server lane when the server lane is still in flight after P7.10. It needs the two offer keys and nothing else from the server lane; both are fixed in [09](../architecture/09-plugins.md).
- P8.5 runs on the merged phase branch.
- **P8.1 holds P8.3 only.** While P8.1 has not been run, or if the mismatch cannot be explained, the balance offer, its template half of P8.4 and the exit step still proceed, with the spending offer and its two templates left out and the phase document amended to say so.

## 4. Steps

### 4.1 P8.1 Explain the mismatch

| Field | |
|---|---|
| **Inputs** | [09](../architecture/09-plugins.md), sections 1.2 and 1.3. `internal/money/ledger.go` (the comment at the top, `transactions`, `bringsUnknownMatch`), `service.go` (`pull`, `pullMonth`, `monthsKept`), `queries.go` (`deleteCategoriesExcept`, `deleteTransactionsBefore`). `docs/sql.md`. |
| **Depends on** | P2.6. Nothing in this phase. |
| **Runs with** | Nothing in this phase. |
| **Who runs it** | The owner's own session, or an agent the owner has told to. It is the only step in the whole plan that looks at real data. An orchestrator does not start it on its own. |
| **Owns** | [09](../architecture/09-plugins.md), section 1.3 (the finding replaces the hypotheses). `internal/money/spending_test.go` (**new**). The first queries added to `internal/money/queries.go` in this phase. `internal/money/export_test.go` for this step's aliases. `internal/money/ledger.go` and `service.go` only when the cause is in the sync. |
| **May append to** | [10](../architecture/10-decisions.md): one line under the seam and Money, replacing "Unexplained (question 4)". |
| **Must not touch** | Anything outside `internal/money` and the two docs. No migration: if the fix needs a schema change, stop and report, because this phase owns no migration number. |

**How the real data is looked at.**

- Read-only SQL, typed by hand in a `psql` session against the dev database. Nothing is written to it; no `make seed`, `make migrate` or `make db-reset`.
- Every statement's select list is aggregates only: `count(*)`, `count(DISTINCT ...)`, `sign(...)`, a boolean, a month. Never `name`, `group_name`, `payee_name`, `category_name`, `memo`, `outside_ref` or any `*_milli` column unaggregated. A difference is reported as its sign or as "equals the sum of N rows", never as a figure.
- The statements are kept in the session's scratch directory and are not committed. `.env` is not printed.
- What leaves the session is the table of counts below.

**Hypotheses to test**, each by count. The first seven are [09](../architecture/09-plugins.md)'s; the last four complete the list.

| # | Hypothesis | The count that confirms or rejects it |
|---|---|---|
| 1 | The differing rows belong to categories the budget app fills by itself (a card's payment category, the inflow category) | How many distinct groups the 29 fall in, and how many of the 29 are in the largest |
| 2 | The hidden half of a matched pair is still kept and counts twice | Kept rows with `matched_ref <> ''` whose partner is also kept, by month; how many of the 29 months hold one |
| 3 | A transaction near a month's edge is counted in another month by the budget app | How many of the 29 differ by exactly the sum of that category's rows on the first or last day of the month |
| 4 | A transfer that carries a category is counted differently | Rows with `transfer_account_ref <> ''` and `category_ref <> ''` inside the 29 |
| 5 | An older month was not re-read after a change in it | The count of differing category-months before and after one whole read |
| 6 | A category deleted in the budget still has transactions kept | Kept transactions whose `category_ref` has no `money_categories` row for their month |
| 7 | The oldest kept month is cut by `deleteTransactionsBefore` | How many of the 4 outside the last eleven months are in the oldest month |
| 8 | A split's own row was counted, or a line was missed | Re-count the 29 with the rule "lines, and transactions with no lines"; how many remain |
| 9 | Refunds (rows above zero in a spending category) are netted differently | How many of the 29 hold at least one row above zero; the sign of each difference |
| 10 | Scheduled lines (`money_scheduled`) are in the budget's figure before they happen | How many of the 29 are the running month or later |
| 11 | Hidden categories | How many of the 29 have `hidden` true |

Record as well, because the offers rest on them and none was checked: whether a balance worked back from transactions equals `balance_milli` at a day a second reading exists for (count of accounts that agree and that differ); which `goal_type` values exist and how many of each (main's `read.go` already treats `TB`, `TBD` and `DEBT` as pots, `potGoals`, and every other as a limit); how many kept category-months still have `group_ref` `''` after one whole read, and whether a category's `group_ref` differs between two kept months for any category (two counts).

**Builds.**

1. The finding, written into [09](../architecture/09-plugins.md) section 1.3 in place of the hypothesis table: one row per cause, with how many of the 29 it explains, and the count left unexplained. The counts must add up to 29.
2. **The rule** the spending offer follows because of it, stated as one sentence there and carried into P8.3. It is one of [09](../architecture/09-plugins.md)'s three outcomes: categories left out of the choices; a fix in Money's sync; or a real disagreement the offer says once in its own words.
3. `listSpendingByDay(ctx context.Context, q store.Querier, categoryRefs []string, from, to dates.Date) ([]dayTotal, error)` (**new**, `queries.go`): the sum of `amount_milli` by `happened_on` over rows whose `category_ref` is one of the refs and that are a line of a split (`parent_ref <> ''`) or a transaction that has no lines, with whatever the finding adds to that condition. `dayTotal` is `{On dates.Date; Milli int64}`. Through `store.QueryAll` with named columns; ordered by day.
4. When the cause is a double count or a stale row in Money's own tables: the fix in `ledger.go` or `service.go`, with its case added to the table test.
5. One line in [10](../architecture/10-decisions.md).

**Tests.**

| Test | World | Proves |
|---|---|---|
| `TestSpendingFromTransactionsMatchesTheMonth` (**new**, `spending_test.go`) | `storetest.Open(t)`; rows written through `saveCategory`, `saveTransaction` with made-up refs and figures | A table with one case per cause found. Each case writes a month's category row with its `spent_milli` and the transactions that reproduce the cause, adds up `listSpendingByDay` over the month in the test, and asserts the stated relation to `spent_milli`: equal under the rule, or differing by exactly the amount the finding predicts. The commit history shows each case failing under the naive rule before the rule was applied. A plain case (two transactions, one split of three lines, one refund) is always present. |

**Done.**

- [ ] The counts in 09 section 1.3 add up to 29, and the file holds no amount and no name.
- [ ] The rule is one sentence, and P8.3's brief below is amended if the rule changes a choice list or a state sentence.
- [ ] `TestSpendingFromTransactionsMatchesTheMonth` has one case per cause and starts with `t.Parallel()`.
- [ ] If a cause could not be found for every one of the 29: the step stops, reports the counts found, and the owner decides whether the remainder is accepted under outcome three ("a real disagreement"). The spending offer does not ship on an unexplained number without that decision recorded in 10.
- [ ] `make check` is green.

**Likely trips.** `listSpendingByDay` has no caller outside the test until P8.3; the `unused` linter is on. It is reached from the test through an alias in `export_test.go`, as `ListCategories` is. If the linter still reports it, P8.1's query moves into P8.3's change; do not add a `nolint`. Every query takes the caller's `ctx`; a test uses `t.Context()`.

### 4.2 P8.2 The balance offer

| Field | |
|---|---|
| **Inputs** | [09](../architecture/09-plugins.md), sections 1.2, 1.4, 1.6, 1.9. [04](../architecture/04-plugin-seam.md), sections 3, 3.2, 8 (rules 3 and 4), 10, 10.1. `internal/money/things.go`. `internal/kit/sight.go` (`kit.Sees`, `Sight.Can`). `internal/home/local.go` (`home.LocalNow`). |
| **Depends on** | P2.5. P8.1 only for what it recorded about worked-back balances (risk 2); the step does not wait for it. |
| **Runs with** | P8.4, when P7.10 is already accepted. |
| **Owns** | `internal/money/offers.go` (**new**), `internal/money/offers_test.go` (**new**), `internal/money/queries.go`, `internal/money/export_test.go`. |
| **May append to** | Nothing. |
| **Must not touch** | `internal/modules/modules.go` (the assertion that finds `GoalOffers` was written in P2.5). `internal/home`. `service.go`: `Integrations` is unchanged. `read.go`, `things.go`, `internal/wire/money.go`: the budget's own route and things are main's. Any file of Goals. |

**Builds.**

`offers.go`, with a doc comment on every function:

```go
// GoalOffers are the things of the budget that can become goals.
func (s *Service) GoalOffers() []home.GoalOffer   // exported: connect finds it by type assertion

func (s *Service) balanceOffer() home.GoalOffer
func (s *Service) accountChoices(ctx context.Context) ([]home.GoalChoice, error)
func (s *Service) checkBalance(ctx context.Context, picked home.GoalPicked) (home.GoalSourceState, error)
func (s *Service) keptSince(ctx context.Context, picked home.GoalPicked) (dates.Date, error)   // shared by both offers
func (s *Service) readBalance(ctx context.Context, ask home.GoalAsk) (home.GoalAnswer, error)
func openBudget(picked home.GoalPicked) (label, url string)                                    // shared by both offers
func isOwed(kind string) bool
```

The offer's fields are exactly the table in [09](../architecture/09-plugins.md), section 1.4. The points an agent must not get wrong:

| Part | Behavior |
|---|---|
| `Key`, `Shape`, `Aggregate` | `money.balance`; level; latest. `Direction` and `Counting` are left empty (`ValidGoalOffer` refuses them on a level). |
| `Unit` | Kind money, two decimals, step ten thousandths (one cent). |
| `For` | Household only. |
| `Fields` | One: `account`, kind one, required, `Choices: s.accountChoices`. A category's balance is not offered in this phase ([09](../architecture/09-plugins.md), 1.10, point 1). |
| `Hand`, `Match` | `home.GoalHandNone`; `Match` left zero. |
| `Audience`, `AudienceLocked`, `CatchUp`, `Integration` | `home.GoalAudienceParents`; true; false; `Budget` (the existing constant). `Integration` is read by Goals for `kit.IntegrationState` only. |
| `Suggest` | Nil. The budget app puts targets on categories, not accounts. |
| `Open` | `openBudget`: the label "Open in YNAB" and the budget app's front address, a constant in `offers.go`. It takes no context and builds no deep link. |
| `accountChoices` | `listAccounts`, leaving out closed accounts. Ask `kit.Sees(ctx, s.deps.DB)` once and keep a choice only when `sight.Can(false, accountThing(ref), accountsThing)`. `Value` is the account's `outside_ref`; `Label` its name; `Thing` is `accountThing(ref)`; `Group` is "Owed" or "Held" by `isOwed(kind)`. No choice carries a balance. |
| `isOwed` | True for the budget app's debt kinds (credit card, line of credit, mortgage, the loan kinds, other liability). The exact strings are taken from the budget app's published document, the one `ledger.go` cites, and held by a table test. It goes by `kind`, never by today's sign. |
| `checkBalance` | No `account` picked, or more than one: an error wrapping `kit.Invalid`. The ledger never read whole (`listReads` has no `FilledAt` for `readTransactions`): an error wrapping `kit.Refuse("The budget has not been read yet. Try again after the next sync.")`. The account closed or not in `money_accounts`: `GoalSourceMissing` with "The account is closed or no longer in the budget." Otherwise `GoalSourceOK`. |
| `keptSince` | The first day of the month `monthsKept` months before this one, by the household's clock (`home.LocalNow(ctx, s.deps)`). Today, when the ledger has never been read whole. Never after today. |
| `readBalance` | When the household (person id zero) is not among `ask.People`: no readings. Otherwise one reading for **every** day from the later of `ask.From` and `keptSince` to the earlier of `ask.To` and the household's today: `balance_milli` today, less the sum of `amount_milli` of the account's rows with `parent_ref = ''` dated after that day; negated when `isOwed`. `Ref` is `day:<yyyy-mm-dd>`, `PersonID` zero, `Detail` nil. The running subtraction is done in Go over `listAccountDayTotals`, newest day first. A missing account answers no readings and `GoalSourceMissing`. |
| Errors | Each wraps with `%w` and a `money: ...` prefix. No driver error leaves the store helpers. No value is logged. |

Two **new** queries in `queries.go`, each through the store helpers with named columns and the caller's `ctx`:

- `getAccount(ctx, q, ref string) (account, error)`: one account by `outside_ref`; `store.ErrNotFound` when it is gone.
- `listAccountDayTotals(ctx, q, accountRef string, from dates.Date) ([]dayTotal, error)`: the sum of `amount_milli` by `happened_on` for rows of the account with `parent_ref = ''` dated on or after `from`.

**Tests** (all **new**, each starting with `t.Parallel()`, each writing its own rows with made-up refs, names and figures):

| Test | World | Proves |
|---|---|---|
| `TestMoneyOffersHoldTheContract` | `storetest.Open(t)`; `offertest.Contract(t, offer, ask)` | For the balance offer (P8.3 adds the spending offer to the same test): `ValidGoalOffer` passes; two reads are equal; a part of a range is the matching part of the whole; refs are unique and short; at most one reading per day; `Since` is not after today. |
| `TestABalanceIsWorkedBackFromTransactions` | `storetest.Open(t)`; rows through `saveAccount`, `saveTransaction` | A table: each day's reading is today's balance less what came after; a split is counted once (its own row, not its lines); an account with no transactions is a flat line; an owed account reads as its size, above zero, and falls as it is paid; an owed account in credit reads below zero; a corrected transaction changes every day from its date on and adds no ref; a day before `Since` gives nothing; a closed account and a deleted account read `missing`; a row dated before the kept year is not needed for any answer. |
| `TestWhichAccountsAreOwed` | none (pure) | Every kind string the budget app's document lists maps to owed or held as [09](../architecture/09-plugins.md) 1.4 says; an unknown kind is held. |
| `TestOfferChoicesAreOnlyWhatTheReaderSees` | `moduletest.New(t)`; the choices read over HTTP through `list-goal-type-choices` when phase 7 is merged, and by calling the field's `Choices` with a principal's context when the step runs early | A parent is offered every open account. Fi, a kid, is offered none until a parent shows him one through the platform's visibility route, then exactly that one. No choice's value, label or group holds a figure. P8.3 adds categories and groups. |
| `TestAReadingCarriesNoNames` | `storetest.Open(t)` | With a distinctive payee, memo and category name on every row and a distinctive account name, no reading's `Ref` or `Detail` and no state sentence contains any of them. P8.3 adds the spending offer. |

**Done.**

- [ ] `internal/money` imports no package under `internal/goals` and names no Goals table. Money's own columns `goal_type`, `goal_target_milli` and `goal_percent` (the budget app's target on a category) are not Goals tables; `grep -rnE "goals|goal_(containers|people|tracks|steps|entries|revisions|skips|entry_edits|sources|resets)" internal/money --include=*.go` finds nothing outside comments.
- [ ] `TestEveryOfferIsWellFormed` (`internal/modules/modules_test.go`, from P2.5) passes with Money's offer in the real list, with no new case.
- [ ] No reading is produced from `money_categories.balance_milli` or from the outside system; `offers.go` has no `outside.Conn` in it.
- [ ] Every exported identifier and the new file's functions have doc comments.
- [ ] `make check` is green.

**Likely trips.** `kit.Sees` needs the request's `ctx`; `Read` is called by a job with no principal and must not call it. `home.LocalNow` gives the household's today; do not call `time.Now()`. A balance reading for every day is deliberate ([09](../architecture/09-plugins.md), 1.10, point 2): a sparse answer breaks "a part of a range is the matching part of the whole".

#### The locked audience

Added by COL-298, from the security review of Money's budget connection (COL-291). Both Money offers set `AudienceLocked`, and `home.ValidGoalOffer` holds the rule on the offer side. What Goals must do with it:

1. **Create.** `create-goal` from an offer with `AudienceLocked` refuses any `seenBy` but `parents`, as a 422 with a sentence; a goal made with no `seenBy` is written as parents, not as its container is seen. The form shows "Parents only" and no way to change it.
2. **Change.** Any write that sets who sees the goal or its container (the goal's settings, a container's settings, `PUT /visibility/{thing}` on the goal's thing chain) refuses to widen it beyond parents while the goal's source is a locked offer. Narrowing is not possible, as parents is the narrowest.
3. **Read.** Undecided. `GET /money/numbers` sends real amounts only to a parent with a fresh PIN session. Whether reading a goal made from a Money offer also needs the fresh PIN is decided with the Money README before phase 8 ships the read. If the Goals design wants these amounts shown to a parent without a PIN, that changes the Money README's rule (section 1 and section 8) and goes to Frank first; until he decides, the README's rule stands.
4. **Test.** P8.5 row 11 walks the create and change refusals.

### 4.3 P8.3 The spending offer

| Field | |
|---|---|
| **Inputs** | [09](../architecture/09-plugins.md), sections 1.3 (as P8.1 left it), 1.5, 1.9. [04](../architecture/04-plugin-seam.md), section 3.2. `internal/money/things.go` (`groupThing`, `categoryThing`, `chainOf`), `read.go` (`budget`, for how a reader's categories are chosen), `queries.go` (`namedCategory`, `listCategoryNames`). |
| **Depends on** | P8.2. P8.1's rule. |
| **Runs with** | P8.4. |
| **Owns** | `internal/money/offers.go`, `offers_test.go`, `queries.go`, `export_test.go`, `spending_test.go`. |
| **May append to** | Nothing. |
| **Must not touch** | As P8.2. |

**Builds.**

```go
func (s *Service) spendingOffer() home.GoalOffer
func (s *Service) categoryChoices(ctx context.Context) ([]home.GoalChoice, error)
func (s *Service) groupChoices(ctx context.Context) ([]home.GoalChoice, error)
func (s *Service) checkSpending(ctx context.Context, picked home.GoalPicked) (home.GoalSourceState, error)
func (s *Service) readSpending(ctx context.Context, ask home.GoalAsk) (home.GoalAnswer, error)
func (s *Service) suggestSpending(ctx context.Context, picked home.GoalPicked) (quantity.Quantity, bool, error)
```

`GoalOffers` returns both offers. The fields are exactly the table in [09](../architecture/09-plugins.md), section 1.5.

| Part | Behavior |
|---|---|
| `Key`, `Shape`, `Direction`, `Counting` | `money.spending`; total; at most; sum. |
| `Frames`, `Periods` | Repeating; a week or a month. The strings are the constants P2.5 declared in `home`. |
| `Fields` | `categories` (kind many) and `group` (kind one). Neither is `Required`; `checkSpending` requires exactly one of the two. |
| `Hand`, `Audience`, `AudienceLocked`, `CatchUp`, `Integration`, `Open`, `Since` | `GoalHandNone`; `GoalAudienceParents`; true; false (a limit is never caught up, and `ValidGoalOffer` would allow true here, so the test asserts false); `Budget`; `openBudget`; `keptSince`. |
| `categoryChoices` | `listCategoryNames` (the latest kept month, not hidden). `Value` is the category's `outside_ref`, `Label` its name, `Group` its group's name, `Thing` `categoryThing(ref)`. Kept only when `sight.Can(false, c.chain()...)`, the same question `read.go` asks. Any category P8.1's rule leaves out is not listed. |
| `groupChoices` | One per group of the same list, by `GroupRef`. `Value` is the group's `group_ref` (the budget app's own id), `Label` its name, `Thing` `groupThing(groupRef)`, so no group name is kept in what was picked. Kept only when `sight.Can(false, groupThing(groupRef), budgetThing)`. A category whose `GroupRef` is still `''` belongs to no group that can be picked. |
| `checkSpending` | Neither field or both: an error wrapping `kit.Invalid("Pick some categories or one group.")`. Ledger never read: refused as in P8.2. Every picked category in the latest kept month: `ok`. Some gone: `partial`, "1 of 5 categories is no longer in the budget." with the real counts. None left, or no category of the latest kept month has the picked `group_ref`: `missing`, "None of what was picked is in the budget any more." |
| `readSpending` | One reading for each day in the range that has at least one counted row, summed over everything picked: `Value = -sum(amount_milli)`, so money out counts up and a refund counts down; a day of net refunds is below zero. `Ref` `day:<yyyy-mm-dd>`; `PersonID` zero; `Detail` nil. A day with no counted row gives no reading. A picked category that is hidden still counts. A picked category that is gone contributes nothing, and the answer's state says `partial` or `missing` as `checkSpending` does. |
| A group | Resolved on every read with `listGroupMembers`: a category counts for a transaction when the category's row for the transaction's month is in the picked group. A category added to the group joins; one moved out leaves from the month it moved. Membership goes by `group_ref`, so a renamed group goes on counting and its rule stays; a group deleted in the budget reads `missing`. A month whose rows still have `group_ref` `''` (read before `00027` and not since) takes each category's membership from the nearest later month that has one. |
| `suggestSpending` | When every picked category has `goal_target_milli > 0` in the latest kept month and a `goal_type` of a kind that is an amount to spend in a month: their sum, true. Otherwise zero, false. A type in `potGoals` (`read.go`) never qualifies; which of the others do is fixed here from the counts P8.1 recorded; with none qualifying it always answers false. `goal_percent` is never read. For a group pick, the group's present members are used. The average of the last three months is not built ([09](../architecture/09-plugins.md), 1.10, point 8). |

One reading per day, not per transaction line, is [09](../architecture/09-plugins.md)'s rule: a day is the finest grain a window needs, it keeps the budget app's transaction ids out of Goals' tables, and it keeps an entry list from being a list of purchases.

One **new** query, beside `listSpendingByDay` from P8.1:

- `listGroupMembers(ctx, q, from, to dates.Date) ([]groupMember, error)`: for each kept month overlapping the range, each category's `outside_ref` and `group_ref`. `groupMember` is `{Month dates.Date; Ref, GroupRef string}`. For a group pick `readSpending` reads the days month by month with that month's members; the per-day totals are still days, never a month's sum.

Anything further [09](../architecture/09-plugins.md) section 1 gains for Money after this document was written (for example a category's balance, open point 1) is a further step in this lane, P8.3a onward, with the same owned files and the same four kinds of test.

**Tests.**

| Test | World | Proves |
|---|---|---|
| `TestMoneyOffersHoldTheContract` (extended) | `storetest.Open(t)` | The contract for the spending offer, with a category pick and with a group pick. |
| `TestSpendingCountsEachAmountOnce` | `storetest.Open(t)` | A table: money out counts up and a refund down; a split counts by its lines in each line's own category and never by its own row; a day with no counted row gives no reading; a corrected amount changes that day's reading and keeps its ref; a moved transaction changes two days; a deleted transaction leaves the answer; a hidden picked category still counts; one of five categories deleted reads `partial` with "1 of 5" in the sentence and no name; none left reads `missing`; a group gains a category and loses one with nothing picked again; a renamed group goes on counting; a deleted group reads `missing`; a month with no `group_ref` takes its members from the next month that has one; neither field and both fields are refused; the seven days of a week that straddles a month end, added up, equal the same days added up inside the two months. |
| `TestSpendingFromTransactionsMatchesTheMonth` (from P8.1, extended) | `storetest.Open(t)` | Each cause's case now goes through `readSpending`, so the offer itself holds P8.1's rule. |
| `TestTheBudgetsTargetIsOnlyASuggestion` | `storetest.Open(t)` | `Suggest` answers the sum when every picked category has a qualifying target and nothing otherwise; changing `goal_percent` or `spent_milli` changes no reading and no suggestion. |
| `TestOfferChoicesAreOnlyWhatTheReaderSees` (extended) | `moduletest.New(t)` | Categories and groups: a parent sees every unhidden one; a kid only what a parent showed them, a category through its own rule or its group's; a group is offered by its id and no choice's value holds a name. |
| `TestAReadingCarriesNoNames` (extended) | `storetest.Open(t)` | The spending offer's readings and both state sentences. |

**Done.**

- [ ] `grep -n "spent_milli\|SpentMilli\|goal_percent\|GoalPercent" internal/money/offers.go` finds nothing. (`read.go` reads both for Money's screens; that is main's and is not an offer.)
- [ ] No query added in this phase groups by week or month for a reading.
- [ ] `TestEveryOfferIsWellFormed` passes with both offers.
- [ ] `make check` is green.

**Likely trips.** A `many` pick arrives as a list of refs and a group pick as a list of one id; Money reads its own values, Goals never does. The state sentence is built from counts with `fmt.Sprintf` and must never interpolate a name. A table test over dates sets its clock with `storetest.OpenAt` rather than reading real time.

### 4.4 P8.4 Money's web half

| Field | |
|---|---|
| **Inputs** | [09](../architecture/09-plugins.md), section 1.7. [04](../architecture/04-plugin-seam.md), section 6. [05](../architecture/05-widgets-and-boards.md), sections 4, 4.4 and 7.6. `docs/modules.md`, `docs/widgets.md`, `docs/testing.md`. `web/src/modules/money/module.ts`, `widgets.ts`, `MoneyPage.tsx`, `MoneyPage.test.tsx`; `web/src/app/modules.test.ts`. |
| **Depends on** | P7.10 (so P7.2's manifest fields and the manifest tests exist). Not P8.2 or P8.3: it needs only the two offer keys. |
| **Runs with** | P8.2, P8.3. |
| **Owns** | `web/src/modules/money/module.ts`; `web/src/modules/money/goalTemplates.ts` (**new**, the two lists, so `module.ts` stays a manifest); `web/src/modules/money/MoneyPage.tsx` and `MoneyPage.test.tsx` for the one tile below. |
| **May append to** | `docs/catalogue.json` (regenerated by `make catalogue`). |
| **Must not touch** | `web/src/modules/goals` (lint refuses the import; the phase refuses the edit). `web/src/shared/board`. `web/src/app/modules.ts`. `web/src/app/modules.test.ts`: its cases for offers and templates were written in P7.2 and must pass unchanged. |

**Builds.**

1. `goalOffers` on `moneyModule`, through `defineGoalOffer`:

   | `type` | `icon` | `Detail` |
   |---|---|---|
   | `money.balance` | A Tabler glyph for a bank, passed as an `IconPicture` | None |
   | `money.spending` | A Tabler glyph for a receipt | None |

   The glyph is handed to the manifest as data, as `nav.icon` is today; it is drawn by Goals through `Icon`. Money draws no Tabler icon directly.

2. `goalTemplates`, through `defineGoalTemplate`, exactly the four of [09](../architecture/09-plugins.md), section 1.7:

   | `id` | `name` | `type` | `form` | `board` (widget, size) |
   |---|---|---|---|---|
   | `money.save-up` | Save for something | `money.balance` | By a date; no target | `goals.goal` 2x2; `goals.pace` 2x1; `goals.history` 2x2; `basics.note` 2x1 with the heading "What it is for" |
   | `money.pay-down` | Pay something off | `money.balance` | By a date; `targetMilli: 0` | `goals.goal` 2x2; `goals.pace` 2x1; `goals.history` 2x2 |
   | `money.weekly-limit` | A weekly spending limit | `money.spending` | Repeating, a week | `goals.goal` 2x2; `goals.record` 2x1; `goals.history` 2x2 |
   | `money.monthly-limit` | A monthly spending limit | `money.spending` | Repeating, a month | `goals.goal` 2x2; `goals.record` 2x1; `goals.history` 2x2; `money.budget` 2x2 |

   - Blurbs are generic and made up: saving for a trip, keeping groceries under a weekly limit. No template sets `title` to something that could be a real pot's name, and none prefills `picked`: a template knows no account and no category.
   - The `frame` and `period` strings are [02-model.md](../architecture/02-model.md)'s; the widget ids and sizes are checked against [05](../architecture/05-widgets-and-boards.md), section 4, and against `docs/catalogue.json` as it stands after phase 7. A size the widget does not allow fails the manifest test.
   - Every widget is named by its id string. `basics.note` proves a template board can hold another module's tile with no import.
   - `money.budget` is on the `money.monthly-limit` board at `2x2` ([09](../architecture/09-plugins.md), 1.7). It was held back while `BudgetTile` drew sample content; on main it draws `GET /money/budget`. Money's own tiles keep Money's rules wherever they are placed: the budget tile shows each reader only the categories the server sends them, `isParentsOnly` stays where main has it (`money.approvals`, `money.decided`, `money.checkin`), no widget file is edited, and the existing case "offers Money's budget on any board and keeps what the family asked to buy for the parents" in `web/src/app/modules.test.ts` stays green.

3. **The tile for budget-linked goals on Money's page.** `MoneyPage.tsx` on main is a plain `BoardPage` over a list of starting tiles, one of which is still `goals.money`; phase 4 (P4.3a) removes that placement. This step adds `{ id: 'goals.all', widget: 'goals.all', size: '2x2', settings: { module: 'money' } }` to the page's starting tiles ([05](../architecture/05-widgets-and-boards.md), section 4.4): the module id is a string in Money's file. The setting and the `list-goals?module=` filter are phase 7's (P7.6, P7.9); if either is missing, stop and report, and add nothing to Goals from this phase.

   `needs` (B7) is declared on a widget, by the module that defines it. Money defines no widget of its own that shows goals, so it declares no `needs` here; when Goals is off the registry has no `goals.all` and the board engine leaves the tile out. If a later step gives Money its own widget over goals, that widget declares `needs: ['goals']`.

4. `make catalogue`; commit `docs/catalogue.json`.

**Tests.**

| Test | Where | Proves |
|---|---|---|
| The manifest cases from P7.2, unchanged | `web/src/app/modules.test.ts` | Every `goalOffers` type and template id starts with `money.`; each template's `type` is Money's own offer; every template tile names a widget some module brings, at a size it allows. |
| The catalog test | as on main | `docs/catalogue.json` is fresh. |
| `MoneyPage.test.tsx` (changed only for the one tile) | `web/src/modules/money` | Rendered as the file's cases are on main (`renderUi(<MoneyPage />, { route: '/money' })` over `stubApi`, with `GET /money/budget` stubbed as they stub it); the goals tile is asserted by what it shows from a stubbed `list-goals` answer asked with `module=money`. The page gates nothing itself: who has `/money` is the server's answer (`Closed` in `internal/modules/modules.go`), and no case here is about that. |

No web test in this phase renders Goals' form with Money's templates: that screen is Goals' and was proved in P7.8 with the fake offer. The server side of the same path is P8.5.

**Done.**

- [ ] `git diff --stat` for the step shows files under `web/src/modules/money` and `docs/catalogue.json` only.
- [ ] No import from `@/modules/goals` or any other module; no color, weight or variant named; no Tabler icon rendered.
- [ ] The catalog lists two offers and four templates under Money.
- [ ] `make check` is green.

### 4.5 P8.5 Exit: a goal follows the budget

| Field | |
|---|---|
| **Inputs** | This document, section 6. [09](../architecture/09-plugins.md), sections 1.8 and 1.9. [07](../architecture/07-backend-and-api.md), sections 5.1 to 5.4 and 10. `internal/money/money_test.go` for `fakeYNAB`. |
| **Depends on** | P8.3, P8.4, P7.10, all on `goals/phase-08` (cut from `goals/phase-07`). |
| **Runs with** | Nothing. |
| **Owns** | `internal/money/goals_test.go` (**new**; package `money_test`). `internal/money/money_test.go` only to move `fakeYNAB` and its helpers so both tests share them, and to let the fake serve transactions the test sets. |
| **May append to** | [09](../architecture/09-plugins.md), section 1.10 (the seed point settled); [10](../architecture/10-decisions.md); [wall-checks.md](wall-checks.md) (the rows of section 6, point 8). |
| **Must not touch** | Any file of Goals, including its tests. `internal/modules`. |

**Builds.** One test, `TestAGoalFollowsTheBudget`, driven **over HTTP only**. It starts `moduletest.New(t, apitest.WithOutside(...), apitest.WithOutside(...), apitest.WithSecrets(...))` with the real module list (Goals and Money are both in it), connects the budget as a parent with `apitest.Authorize`, and runs jobs from `env.Modules.Jobs()` by name, as `TestTheBudgetIsReadFromYNAB` does. The clock is `env.Clock`, stopped. The test imports `internal/wire`, `internal/apitest`, `internal/moduletest` and `internal/money`; it does not import `internal/goals`. It reads no `goal_*` table: everything it knows about a goal it read from an HTTP answer.

The fake budget holds a made-up household: two accounts (one held, one owed), three categories in two groups, and transactions over two months that include a split, a refund and a week that straddles the month end. Alex and Jo are the parents; Fi is a kid.

| # | The walk | Asserts |
|---|---|---|
| 1 | Before the budget is connected, read `list-goal-types` and the `account` choices | Both offers are listed (Money is on) with `audience` "parents", `hand` "none" and `canCatchUp` false; the choices are empty; `check-goal-type` refuses with the "has not been read yet" sentence; `create-goal` with a made-up pick is refused. A budget-linked goal cannot exist without the budget. |
| 2 | Connect, run the budget's sync job | Choices list both accounts under "Held" and "Owed", and the categories under their groups, with no figure in any. |
| 3 | As Alex, make a goal of type `money.balance` with what the `money.save-up` template prefills, its start set back two months, `seenBy` left on the prefill; then `put-board` the template's tiles to the goal's board key, as the form does | The answer already holds one entry for each day since the start, origin `source`. The board read back holds the template's tiles. The goal's source carries `openLabel` "Open in YNAB" and an address. |
| 4 | The fake gains a transaction; run the sync job, then the jobs of Goals | Today's entry changed in place: same entry id, new value, no new entry. `env.Published(t)` shows one `goal.synced`. Running the jobs again writes nothing and publishes nothing. |
| 5 | The fake corrects an older transaction's amount; sync and run | Every entry from that day on changed in place; the count of entries is the same. |
| 6 | `create-goal-entry` by hand on the goal | Refused, with a sentence. `canLogByHand` is false. |
| 7 | Make a weekly and a monthly `money.spending` goal over the same two categories | Over the whole month, the monthly goal's total equals the sum of the weekly windows' parts that fall in it, day for day; the straddling week is one window and its mark's `label` on `get-goal-series` ends ' · spans two months'. |
| 8 | Make a `money.spending` goal over a group; the fake moves a category into the group; sync and run | The goal's number rises with nothing picked again. |
| 9 | The fake deletes one picked category; sync and run | The goal's source reads `partial`, with a sentence holding counts and no category name. |
| 10 | As the wall (`env.AsDevice`) and as Fi, `list-goals` and `GET /money/budget` | Neither is sent any of these goals: the maker kept them to the parents. Nothing about their sources is in any list. As Jo, all are listed. The budget answers both with no category: nobody opened it. |
| 11 | As Alex, make one more balance goal with `seenBy` everyone; then change one of the row 3 goals' `seenBy` to everyone, and to `people` with Fi | Each is refused with a sentence, and nothing is written: the offer's audience is locked to parents. The wall and Fi are still sent none of these goals. `GET /money/budget` as the wall still holds no category. |
| 12 | Take the connection's permission back at the fake, as the existing test does; advance a day; run the jobs | The goals are not paused; their figures stand; the source reads `not_connected` with its last-read time. |
| 13 | Restore the permission; switch Money off (`update-module`) | `list-goal-types` lists neither offer; `create-goal` of either type is refused; each goal's source reads `paused` with `pausedOn`; its entries are still listed. |
| 14 | Advance two days; the fake gains a transaction dated in the gap; switch Money on; sync and run | The gap is read: entries exist for the days in between; `pausedOn` is cleared; no streak was broken by the pause. |
| 15 | Throughout | The fake's amounts are sentinels (distinctive figures used nowhere else). The test captures the server log with `apitest.WithLog` and at the end fails if any sentinel, in thousandths or in units, appears in the log, in `GET /logs`, in any event `env.Published` returned, or in a notice. No payee, memo, account or category name the fake served appears in any goal answer except as a choice's label read by a parent. |

Goals' own `TestNoAmountInALogOrAnEvent` (`internal/goals`, from phase 5) must stay green and is not edited; row 15 is Money's own check of the same promise for a real offer.

**The seed.** Settle and record the open point: how a dev seed gets a budget-linked goal when neither module may name the other. Recommended, and what this step writes into [09](../architecture/09-plugins.md) 1.10 and [10](../architecture/10-decisions.md): **none is seeded.** Goals' seed names no offer key and Money's seed names no goal; a parent makes one from a template after connecting the budget. Money gains no `Seed` in this phase.

**Done.** Section 6.

## 5. Shared files in this phase

| File | Owner, in order | Note |
|---|---|---|
| `internal/money/queries.go` | P8.1, then P8.2, then P8.3 | One file for the module's SQL (`docs/sql.md`). Each step adds its queries at the end. |
| `internal/money/offers.go` (**new**) | P8.2, then P8.3 | |
| `internal/money/offers_test.go` (**new**) | P8.2, then P8.3 | |
| `internal/money/spending_test.go` (**new**) | P8.1, then P8.3 | |
| `internal/money/export_test.go` | P8.1, then P8.2, then P8.3 | Aliases for the tests, as on main. |
| `internal/money/ledger.go`, `service.go` | P8.1 only, and only if the cause is in the sync | Otherwise unchanged in the phase. |
| `internal/money/goals_test.go` (**new**), `money_test.go` | P8.5 | |
| `web/src/modules/money/module.ts`, `goalTemplates.ts` (**new**), `MoneyPage.tsx`, `MoneyPage.test.tsx` | P8.4 | |
| `docs/catalogue.json` | Regenerated by P8.4 | Generated; never merged by hand ([README.md](README.md), 5.1). |
| [09-plugins.md](../architecture/09-plugins.md) section 1 | P8.1 (1.3), P8.5 (1.10); any step that corrects it | |
| [10-decisions.md](../architecture/10-decisions.md) | P8.1 and P8.5 append | Append-only. |
| [wall-checks.md](wall-checks.md) | P8.5 appends its rows | Append-only; the owner fills in what was seen. |

Not changed by any step: every migration and `migrations.lock`; `internal/wire`; `internal/money/read.go` and `things.go`; `web/src/modules/money/widgets.ts`, `MoneyTiles.tsx`, `metrics.ts` and `useBudget.ts`; `web/src/lib/wire.ts`, `routes.ts`, `api/openapi.json`; `internal/modules/modules.go`; `internal/home`; `internal/kit`; `web/src/app/modules.ts`; `web/src/shared`; and every Goals path. A regenerated `api/openapi.json` or `wire.ts` with a diff means a step changed something it must not.

## 6. Exit check

The phase is done when all of these hold on `goals/phase-08`, which was cut from `goals/phase-07` and has P8.1 to P8.5 merged into it.

1. `TestAGoalFollowsTheBudget` passes, with the walk of section 4.5 written into the pull request (what was seen, as which reader, at which clock).
2. **The proof.** This command prints nothing:

   ```
   git diff --stat goals/phase-07...goals/phase-08 -- internal/goals internal/year internal/wire web/src/modules/goals web/src/shared internal/home internal/kit internal/modules internal/store/migrations
   ```

   The comparison is with the branch this one was cut from and targets, never with `main`: against `main` the same paths list everything phases 1 to 7 built until the owner has merged them.
3. `git diff --stat goals/phase-07...goals/phase-08` as a whole lists only: `internal/money/*`, `web/src/modules/money/*`, `docs/catalogue.json`, and files under `docs/goals/`.
4. The mirror holds: the grep of P8.2's first "Done" line finds nothing in non-test files, and in `goals_test.go` only HTTP paths and wire type names; no file imports `internal/goals`; nothing in `internal/money` publishes on a topic.
5. `TestAnOfferBecomesAGoal`, `TestEveryOfferIsWellFormed`, `TestGoalsNamesNoModule` and `TestNoAmountInALogOrAnEvent` pass unchanged.
6. The generators leave no diff: `make types openapi catalogue`.
7. `make check` is green.
8. P8.5 has appended this phase's rows to [wall-checks.md](wall-checks.md): what only the owner can see, at the wall, with the owner's own connected budget (the new-goal form lists Money's two kinds and four templates; "Who sees it" starts on "Parents only"; a goal made from "Save for something" opens on its template board with "Open in YNAB"; a goal shown to everyone shows the wall that goal and none of the budget). **The phase does not wait for that pass.** The rows stand as assumptions until the owner tries them, no agent tries them against the owner's budget, and nothing the owner sees is copied anywhere.

**When a step needs a Goals change.** The seam is missing something. Stop the step. Do not patch Goals from this phase and do not work around it in Money. The change is designed in [04-plugin-seam.md](../architecture/04-plugin-seam.md) for every module, built as a new shared step in phase 7's document and files (with the fake offer extended to use it and `TestAnOfferBecomesAGoal` extended to prove it), merged into `goals/phase-07`, and recorded in [10-decisions.md](../architecture/10-decisions.md). This phase then merges `goals/phase-07` in and continues. The proof in point 2 is judged against `goals/phase-07` after that merge, so it still prints nothing.

## 7. Risks and what is not verified

| # | Risk or gap | Standing |
|---|---|---|
| 1 | The mismatch may not be fully explained, or the owner may not have run P8.1 yet. | P8.1 is the owner's and is a real stop; when run, it stops and reports. The balance offer and its two templates ship regardless; the spending offer waits for the owner's recorded decision. |
| 2 | A worked-back balance may not equal what the budget app showed on a past day (pending rows, reconciliation adjustments, a matched pair's hidden half). | Not checked on any data. P8.1 records the count of accounts that agree. If they do not agree, the balance offer's history is "today's balance less kept transactions" by definition and [09](../architecture/09-plugins.md) 1.4 says so in one sentence; the starting value of a goal set back in time is then approximate. |
| 3 | The budget app's debt `kind` strings. | Read from the budget app's document in P8.2; not verified on the working tree. `money_accounts.kind` holds "the budget app's word". |
| 4 | Which `goal_type` values mean "an amount to spend in a month". | Main's `read.go` calls `TB`, `TBD` and `DEBT` pots and every other a limit; which of the others qualify is unknown until P8.1 counts them. `Suggest` may answer nothing for every family; that is acceptable. |
| 5 | Whether the budget app reports a category's present group for past months, and whether every kept month has a `group_ref` after one whole read. | The first decides whether "one moved out leaves from the month it moved" is observable; the second, whether the fall-back for a month with no `group_ref` is ever used. P8.1 records both counts; P8.3's test asserts whichever the tables support and [09](../architecture/09-plugins.md) 1.5 is corrected to match. The fall-back itself (the nearest later month) is this document's call. |
| 6 | The label for a week that straddles two months is Goals'; [03-scoring.md](../architecture/03-scoring.md) makes such a week one window belonging to the range its last day falls in. | Carried by `GoalRecord.marks[].label` ([07](../architecture/07-backend-and-api.md), section 10.3), built in phase 3 and drawn by `goals.record` at `2x2` ([05](../architecture/05-widgets-and-boards.md), section 4.3). If it is missing on the phase branch it is a Goals gap, by the rule in section 6. |
| 7 | `goals.all` with a stored `module` setting, and the list filter by a source's module behind it. | Built in phase 7; P8.4 places the tile. The owner may still drop it ([10](../architecture/10-decisions.md), question 8). |
| 8 | Entries below zero (a card in credit; a day of net refunds). | Needs `goal_entries` to allow a negative value for a copied entry ([09](../architecture/09-plugins.md) 1.10, point 3). If phase 7's schema refuses it, rows 3 or 7 of the exit walk fail on such data: a Goals gap, by the rule in section 6. The fake budget includes a net-refund day so this is found here and not by a family. |
| 9 | A balance goal writes about 365 entries a year, and a read after a correction updates up to 400 in place. | Inside the seam's limits (400 days, 5,000 readings). Not measured. |
| 10 | `listSpendingByDay` is unused outside tests between P8.1 and P8.3. | See P8.1, "Likely trips". |
| 11 | The names of the seam's operations and wire fields the exit test drives (`list-goal-types`, `list-goal-type-choices`, `check-goal-type`, `GoalSourceState.state` values `not_connected` and `paused`, `canLogByHand`, `goal.synced`) are [07](../architecture/07-backend-and-api.md)'s as planned. | Phase 7 may have corrected them; P8.5 reads `web/src/lib/routes.ts` and `internal/wire` on the phase branch and uses what is there. |
| 12 | Early start. P8.1 to P8.3 written before phase 7 are proved only by `offertest.Contract` and Money's own table tests. | Accepted. Acceptance is P8.5. A change phase 7 makes to `home.GoalOffer` after the early start is absorbed when the early step branches are merged into `goals/phase-08`, before P8.4. |
| 13 | `Open` takes no context, so the link goes to the budget app's front address, not to the account. | By design for now ([09](../architecture/09-plugins.md) 1.10, point 4). A deep link is a seam change for every module. |
| 14 | The money tables hold no currency. | The unit's label is fixed in the offer ([09](../architecture/09-plugins.md) 1.10, point 6). |

### Where this document departs from the planner's brief

[09-plugins.md](../architecture/09-plugins.md) is authoritative for the offers, and it differs from the brief this phase was planned from in five places. This document follows 09 in each.

| Brief | 09, and this document |
|---|---|
| The balance offer's field picks "an account or a category" | An account only. A category's balance is open point 1 of 09, a further step if the owner wants it. |
| One balance reading "per day that had a change" | One for every day in the range, so a goal's first day always has a starting value and a part of a range is the matching part of the whole. |
| The balance offer's `Suggest` "offers the budget's target where one exists" | Nil: the budget app puts targets on categories, not accounts. |
| The spending offer answers "one reading per transaction line with a stable ref" | One reading per day, ref `day:<date>`. No transaction id enters Goals' tables. |
| The spending offer's `Suggest` offers "the budget's target or the last three months' average" | The budget's target only. The average needs a second suggestion from one offer, which the seam does not have (09 1.10, point 8). |
