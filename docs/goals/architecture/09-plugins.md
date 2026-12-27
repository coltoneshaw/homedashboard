# 09. The plug-ins

A plug-in is the part of a module that lets Goals overlay it: the things it offers as goals, the numbers for them, and its ready-made goals with their starting boards. The contract is [04-plugin-seam.md](04-plugin-seam.md); this document is what three modules do with it.

| Plug-in | Module on main | Status |
|---|---|---|
| Money | `internal/money` reads the budget into its own tables and serves this month's budget as shares, to each reader only their categories (`GET /money/budget`); `web/src/modules/money` draws the budget from that, and what the family asked to buy from sample content | **Built now**, as the proof of the seam. [../build/phase-08-money-plugin.md](../build/phase-08-money-plugin.md) |
| Chores | `internal/chores/service.go` is a stub that answers nothing | **Sketch. Not scheduled.** Written when Chores is built. |
| Workout | Does not exist | **Sketch. Not scheduled.** A future module. |

Everything marked **new** does not exist on the working tree (`2a4d11b`). Everything else was read there. Nothing here is built.

Three rules from the seam apply to every section below and are not repeated:

1. A plug-in is written entirely inside its own module. It imports `internal/home` and never `internal/goals`, names no `goal_*` table and does not publish on the `goals` topic.
2. A plug-in answers readings at the finest grain it has and never adds up a window. Goals owns weeks and months.
3. If a plug-in seems to need a change in Goals, the seam is missing something. Sections 2.7 and 3.5 list the gaps the two sketches found.

## 1. Money (built now)

### 1.1 What main has

| Part | Where | What it gives the plug-in |
|---|---|---|
| The budget integration | `internal/money/service.go`: `Budget = "budget"`, `Service.Integrations`, `pull`, `pullMonth`; `internal/money/ledger.go`: `pullLedger`, `ledger.transactions` | An hourly `Sync` (`syncEvery`), a whole read once a day (`wholeEvery`), one shared connection for the household (`OAuth.Shared`). When a run changed rows the platform publishes `integration.synced` on the `money` topic (`internal/kit/sync.go`), which is the plug-in's only trigger. |
| `money_accounts` | `00020_money_ledger.sql`; `account`, `listAccounts` in `internal/money/queries.go` | One row per account: `outside_ref`, `kind` (the budget app's word), `on_budget`, `closed`, `balance_milli`. Only today's balance is kept. |
| `money_transactions` | `00020`, `00022_money_read_whole.sql`; `transaction`, `transactionColumns`, `scanTransaction` | One row per transaction and one per line of a split (`parent_ref` names the transaction). `happened_on`, `account_ref`, `category_ref`, `amount_milli`, `transfer_account_ref`, `matched_ref`. Kept from the first day of the month twelve months before this one (`monthsKept`, `deleteTransactionsBefore`). |
| `money_categories` | `00013_money_categories.sql`, `00019_money_targets.sql`, `00027_money_category_groups.sql`; `category`, `listCategories`, `listCategoryNames`, `listShownCategories`, `listMonths` | One row per category per month: `group_name`, `group_ref` (the budget app's own id for the group, which outlasts a rename; `''` for a month read before `00027` until that month is read again), `hidden`, `budgeted_milli`, `spent_milli`, `balance_milli`, and the budget app's own target (`goal_type`, `goal_target_milli`, `goal_percent`). |
| `money_reads` | `00020`, `00022`; `listReads`, `read.FilledAt` | Whether the ledger has ever been read whole, and from which budget. |
| The module's things | `internal/money/things.go`: `Service.Things`, `budgetThing`, `accountsThing`, `groupThing`, `categoryThing`, `accountThing`, `chainOf` | Every account, group and category is a `home.Thing`, the parents' alone until a parent shows it to someone. Ids are the budget app's own: `money.category.<id>`, `money.group.<id>`, `money.account.<id>`. A group is named by its `group_ref`, so renaming it in the budget keeps its rule. `chainOf(ref, groupRef)` is a category as `kit.Sees` is asked about it: itself, its group, the budget; a category whose `group_ref` is still `''` sits straight under the budget. |
| What a screen reads | `internal/money/read.go`: `Service.Routes`, `get-money-budget` (`GET /money/budget`, `auth.CapWall`), `wire.MoneyBudget`, `wire.MoneyCategory`, `wire.MoneyMonth` (`internal/wire/money.go`); `read_test.go`: `TestTheBudgetIsSentToWhoMaySeeIt` | This month's budget as shares, never an amount, cut down with `kit.Sees` to the categories its reader may see: closed until a parent opens it. It is what Money's tiles draw and what a tile is linked to. The plug-in does not use it: an offer answers amounts from Money's tables, to Goals, under the goal's own visibility. It is the pattern the plug-in's choices follow (`sight.Can(false, chain...)`). |
| The test double | `internal/money/money_test.go`: `fakeYNAB`, `TestTheBudgetIsReadFromYNAB`, with `apitest.WithOutside`, `apitest.WithSecrets`, `apitest.Authorize` | A budget app the tests run. The plug-in's end-to-end test reuses it. |

What main does not have: the money service offers nothing to another module on the server. It has no interface in `internal/home` beyond `home.Integrator` and `home.Visibles`, and its one route answers its own screens. On the web, the budget tiles (`money.budget`, `money.year`) draw `GET /money/budget` (`useBudget.ts`) and go on any board; what the family asked to buy, what was decided and the monthly check-in are still sample content (`moneyFixtures.ts`, `moneyStore.ts`) and stay `isParentsOnly`. `MoneyPage` is a plain `BoardPage`; its page is `Closed` in `internal/modules/modules.go`, so the server leaves it out of everyone's dock but the parents' until one of them opens it. The web `moneyMetrics` (`web/src/modules/money/metrics.ts`) is a `MetricSource` over the same route: each category its reader is sent, as a share, for a tile to follow. It is the tile-follow mechanism and is not part of this plug-in ([04-plugin-seam.md](04-plugin-seam.md), section 2, last row): a goal that follows the budget follows an offer, with amounts and windows, and never a published share.

### 1.2 Signs and counts

These were checked against the development budget on 15 December 2026 by count and sign only. No amount, account, payee or category name was copied, and none may be copied into a test, a fixture or a doc.

| Fact | Count or sign |
|---|---|
| `money_accounts.balance_milli` | Below zero for an account that is owed on, above zero for an asset. 4 accounts below zero, 9 above, the rest at zero; 22 of 39 closed. |
| `money_transactions.amount_milli` | Below zero for money out (the migration's own comment). |
| `money_categories.spent_milli` | Above zero for money out: `pullMonth` stores the budget app's activity negated. Below zero for a month whose refunds outran its spending. |
| Transactions kept | 3,408 rows, the oldest a little over a year old. 17 of 39 accounts have any. |
| Splits | 282 splits with 960 lines. Every split's lines add up to its own row exactly. A line names a real category; the split's own row names a placeholder that is no category. |
| Whole cents | Every amount in the three tables is a whole number of cents (a multiple of 10 thousandths). |
| Transactions against the month's figure | Spending added up from transactions equals `spent_milli` in 2,675 of 2,704 category-months. 29 differ, 25 of them inside the last eleven months. Unexplained (1.3). |
| The budget app's targets | 81 of 208 categories in the month checked have a target, and all 81 read 100 percent. |
| Matched pairs | A read of changes can bring the hidden half of a matched pair, not marked deleted: 61 in a year (the comment at the top of `ledger.go`). `bringsUnknownMatch` forces a whole read when one arrives. |

The two rules that follow from the split rows:

- **An account's history sums rows with no `parent_ref`.** A split's lines repeat its amount.
- **A category's spending sums the lines and the transactions that have no lines.** A split's own row is never counted for a category.

Units need no conversion. The money tables count in thousandths and so does `quantity.Quantity` ([08-shared-platform.md](08-shared-platform.md), S1). A reading is the table's number with its sign turned as 1.4 and 1.5 say.

### 1.3 The first task: explain the 29 category-months

Both weekly and monthly spending are worked out from transactions, so a weekly and a monthly goal over the same categories always agree. That makes the transactions the only source of a spending goal's number, and 29 of 2,704 category-months where they disagree with the budget's own monthly figure must be explained before any spending offer is written. This is step P8.1.

The task produces a written finding (counts and signs only) in the phase's change, and a test fixture built from made-up rows that reproduces each cause found. It does not start from a fix.

| Hypothesis to test | How, by count |
|---|---|
| The differing rows belong to categories the budget app fills by itself (a card's payment category, the inflow category), whose monthly activity is not made of category-coded transactions | Count the 29 by `group_name` kind without printing a name: how many groups, and whether one group holds most of them. |
| A hidden half of a matched pair is still kept (`matched_ref <> ''`) and counts twice | Count kept rows with `matched_ref` set whose partner is also kept, by month. |
| A transaction dated near a month's edge is counted in a different month by the budget app | Count the 29 whose difference equals the sum of that category's rows on the first or last day of the month. |
| A transfer to an account outside the budget carries a category and is counted differently | Count rows with `transfer_account_ref <> ''` and `category_ref <> ''` inside the 29. |
| An older month has not been re-read since a transaction in it was changed (months before last month are re-read only on the daily whole read) | Re-run after a whole read and see whether the count falls. |
| A category deleted in the budget still has transactions kept (`deleteCategoriesExcept` removes the month row, not the transactions) | Count kept transactions whose `category_ref` has no row in `money_categories` for their month. |
| The oldest kept month is cut by `deleteTransactionsBefore` | The 4 outside the last eleven months: count how many are in the oldest month. |

Outcomes and what each means for the offer:

| Finding | Consequence |
|---|---|
| Every difference is in categories a spending goal should not use | Those categories are left out of the `categories` choices, and the finding says which kind. |
| A double count or a stale row in Money's own tables | Fixed in Money's sync, with a test. Not a plug-in matter. |
| A real disagreement that cannot be removed | The offer still answers from transactions. The opened goal's source line says once, in the offer's own words, that the budget app's month view can differ. The count stays in this document. |

Also recorded by this task, because the design rests on them and none was checked: whether a balance worked back from transactions equals what the budget app showed that day; what `goal_type` values exist and how many of each; whether the budget app reports a category's present group for past months.

### 1.4 Offer `money.balance`: an account's balance

For savings and for debt. Declared in a **new** file, `internal/money/offers.go`, by a **new** method `func (s *Service) GoalOffers() []home.GoalOffer`.

| Field of `home.GoalOffer` | Value |
|---|---|
| `Key` | `money.balance` |
| `Label`, `Blurb` | "An account's balance"; "Save up in an account, or pay one down." |
| `Shape`, `Aggregate` | Level, latest. Rising or falling comes from the track's start and target, as for any level. |
| `Unit` | Kind money, two decimals, step one cent. The label is the offer's ([1.10](#110-open-points), point 6). |
| `For` | Household. An account is nobody's. |
| `Fields` | `account`: kind one, required. |
| `Hand` | `GoalHandNone`. No typed balance and no "add an amount": the budget is the only place the number is kept. The service refuses a hand entry and the tile draws no log control. |
| `Audience` | `GoalAudienceParents`, with `Goal: OutputGoalLocked`: a rule, not a prefill. Nobody may widen it; real amounts go to parents only ([the Money README](../../money/README.md), sections 1 and 8; COL-298). |
| `CatchUp` | False. A level has no catch-up. |
| `Integration` | `Budget`. The goal cannot be made while the budget is not connected, because `Choices` has nothing to list and `Check` refuses. |
| `Open` | Label "Open in YNAB", the budget app's address. The label is the offer's word; Goals never writes it. |
| `Suggest` | Nil. The budget app puts targets on categories, not accounts. |
| `Check`, `Since`, `Read` | Below. |

**Choices for `account`.** The accounts that are not closed, by name, from `listAccounts`. Each is offered only if the reader may see it: the module asks `kit.Sees` and `Sight.Can(false, accountThing(ref), accountsThing)`. `GoalChoice.Value` is the account's `outside_ref`, `GoalChoice.Thing` is `accountThing(ref)`, and `Group` is "Owed" or "Held" by the rule below. A choice carries no balance.

**Which way a balance counts.** An account whose `kind` is one of the budget app's debt kinds (credit card, line of credit, mortgage, the loan kinds, other liability) is owed: its reading is the balance negated, so a debt is its size and falls toward a target of zero. Every other account's reading is the balance as it is. The rule goes by `kind` and not by today's sign, so an account that crosses zero does not flip. The list of kinds is checked against the budget app's published document in P8.2 and held by a table test. A card that is in credit reads below zero ([1.10](#110-open-points), point 3).

**Readings.** One reading for every day in the range, the household's today included: the balance at the end of that day.

```
balance at end of day D = balance_milli today
                          - sum(amount_milli) of the account's rows with parent_ref = '' and happened_on > D
```

| Property | Value |
|---|---|
| `Ref` | `day:<yyyy-mm-dd>`. One source reads one account, so the day is enough. |
| `PersonID` | Zero. |
| `Detail` | Empty. |
| Today's reading | Changes at each sync; Goals updates the entry in place by its ref. |
| A back-dated or corrected transaction | Changes the worked-out balance of every day from its date on. The refs do not change, so the next read updates those entries in place and adds none. |
| An account with no kept transactions | A flat line at today's balance. |
| A day in every range, not only days with a transaction | So the goal's first day always has a reading, which is the goal's starting value, and so a read of part of a range is the matching part of the whole (`offertest.Contract`). At most 400 readings per read, inside the seam's limit. |

**`Since`.** The first day of the month twelve months before this one, by the household's clock (`home.LocalNow`, `monthsKept`): the oldest day `pull` keeps a transaction for. Later, when the ledger has never been read whole (`money_reads` has no `filled_at` for transactions): then `Since` is today. That gives up to twelve months of history with no new table. A parent sets the goal's start back in the form, which says how far back the budget goes; the next read copies the earlier days in. Entries copied before the oldest kept day stay as the goal's own when the transactions behind them fall off the end.

**`Check` and state.**

| Condition | State | Sentence (counts, no names) |
|---|---|---|
| The account is kept and open | `ok` | |
| The account is closed, or no longer in `money_accounts` | `missing` | "The account is closed or no longer in the budget." |
| The ledger has never been read | Refused at create | "The budget has not been read yet. Try again after the next sync." |

**New queries** in `internal/money/queries.go`, each through the store's helpers with named columns: `getAccount(ctx, q, ref)`; `listAccountDayTotals(ctx, q, accountRef, from)`, the sum of `amount_milli` by `happened_on` for rows of the account with `parent_ref = ''` from a day on. The running subtraction is done in Go.

### 1.5 Offer `money.spending`: spending across categories or a group

| Field of `home.GoalOffer` | Value |
|---|---|
| `Key` | `money.spending` |
| `Label`, `Blurb` | "Spending in some categories"; "Keep what goes out under a limit, by week or by month." |
| `Shape`, `Direction`, `Counting` | Total, at most, sum. |
| `Unit` | As 1.4. |
| `For` | Household. |
| `Frames`, `Periods` | Repeating; a week or a month. Both are worked out by Goals from the same daily readings. |
| `Fields` | `categories`: kind many. `group`: kind one. Neither is required by itself; `Check` requires exactly one of the two to be filled. |
| `Hand` | `GoalHandNone`. |
| `Audience` | `GoalAudienceParents`, with `Goal: OutputGoalLocked`, as the balance offer. |
| `CatchUp` | False. A limit is not caught up. |
| `Integration` | `Budget`. |
| `Open` | As 1.4. |
| `Suggest` | The budget app's own target, copied once (below). |

**Choices.** `categories` lists the categories of the latest kept month that the budget does not hide (`listCategoryNames`), each under its group as `GoalChoice.Group`, with `Value` the category's `outside_ref` and `Thing` `categoryThing(ref)`. `group` lists the groups, with `Value` the group's `group_ref` (the budget app's own id) and `Thing` `groupThing(groupRef)`, so no group name is kept in what was picked. A group whose categories have no `group_ref` yet (a month read before `00027` and not since) is not offered until the next read fills it. Each choice is offered only when the reader may see it: `Sight.Can(false, chainOf(ref, groupRef)...)` for a category, as `read.go` asks it, and `Sight.Can(false, groupThing(groupRef), budgetThing)` for a group. A category the task in 1.3 rules out is not listed.

**Readings.** One reading for each day that has at least one counted row, summed over everything picked.

```
counted rows  = rows of money_transactions dated that day whose category_ref is one of the picked categories,
                being a line of a split (parent_ref <> '') or a transaction with no lines
value         = - sum(amount_milli)          money out counts up; a refund counts down
```

| Property | Value |
|---|---|
| `Ref` | `day:<yyyy-mm-dd>` |
| `PersonID`, `Detail` | Zero; empty. No payee, memo or category crosses. |
| A day whose refunds outran its spending | A reading below zero ([1.10](#110-open-points), point 3). |
| A corrected, moved or deleted transaction | The day's reading changes, or the day leaves the answer when it has no counted row left. Goals updates or voids the entry. |
| Hidden categories | Still counted when picked. Hiding is not deleting. They are not offered as new choices. |
| Per day, not per transaction | A day is the finest grain a window needs. It keeps the budget app's transaction ids out of `goal_entries` and keeps an entry list from being a list of purchases. |

**A group follows its membership.** For a `group` pick, the picked categories are resolved on every read: a category counts for a transaction when the category's row for the transaction's month (`money_categories` on `month` and `outside_ref`) is in that group, by `group_ref`. A category added to the group in the budget joins by itself and one moved out leaves. Renaming a group changes nothing: it is kept by the budget app's id, so the goal and its rule go on. A group deleted in the budget reads `missing` and a parent picks again. A kept month whose rows still have no `group_ref` takes each category's membership from the nearest later month that has one.

**Weekly and monthly agree.** The plug-in does nothing for this: it answers days, and Goals adds up a week and a month from the same entries. `spent_milli`, the budget's own monthly figure, is never read by this offer. A week that runs across a month end is labeled as such where the goal's windows are listed; that label is Goals' and is in [05-widgets-and-boards.md](05-widgets-and-boards.md) ([1.10](#110-open-points), point 5).

**`Since`.** As 1.4.

**`Suggest`: the budget app's target, copied once.** When every picked category has a target in the latest kept month (`goal_target_milli > 0`) of a kind that is an amount to spend in a month, `Suggest` answers their sum. The form offers it once as the starting target. From then on the goal never looks at the budget's target again; it is written as the track's target with a revision, exactly as if a parent had typed it. `goal_percent` is never read by the plug-in: it says whether this month's money was set aside (all 81 targets read 100 percent), not how far along anything is. Which `goal_type` values count as "an amount to spend in a month" is fixed in P8.3 from the counts 1.3 records; with none qualifying, `Suggest` answers nothing.

**`Check` and state.**

| Condition | State | Sentence |
|---|---|---|
| Neither field filled, or both | Refused (`kit.Invalid`) | "Pick some categories or one group." |
| Every picked category is in the latest kept month | `ok` | |
| Some are gone | `partial` | "1 of 5 categories is no longer in the budget." |
| None is left, or the picked group is no longer in the budget | `missing` | "None of what was picked is in the budget any more." |

**New queries**: `listSpendingByDay(ctx, q, categoryRefs, from, to)`, the sum by `happened_on` under the counting rule above; `listGroupMembers(ctx, q, from, to)`, each kept month's category refs by `group_ref`, for the membership rule.

### 1.6 Who sees a money goal

There is no rule by type ([06-people-and-visibility.md](06-people-and-visibility.md); [04-plugin-seam.md](04-plugin-seam.md), section 8). What the plug-in contributes:

- The locked "Parents only" audience on both offers (`Goal: OutputGoalLocked`, R12.6).
- Choices guarded by the module's own things, so nobody makes a goal from an account or a category they may not see.
- Readings with no name in them. A state sentence carries counts only.
- Nothing printed: `Read` logs no value, and a run is recorded by Goals as counts.

A parent who widens "Who sees it" has chosen to show that goal's amounts to whoever sees the goal. That is a separate thing from the budget itself, which stays closed until a parent opens it in Admin, Visibility: showing Fi a savings goal shows him that goal and none of the budget's categories. Money's own tiles on the same board keep Money's rules: a budget tile shows its reader only the categories the server sends them (none, to begin with, for anyone but the parents), and the tiles that are still sample content are `isParentsOnly` (`web/src/modules/money/widgets.ts`).

### 1.7 The screen half: icons and templates

In `web/src/modules/money/module.ts`, **new** lists on the existing manifest. No Goals file changes.

| `goalOffers` entry | `icon` | `Detail` |
|---|---|---|
| `money.balance` | An `IconPicture` for a bank | None |
| `money.spending` | An `IconPicture` for a receipt | None |

| Template id | Name | Type | Form prefill | Starting board (widget, size) |
|---|---|---|---|---|
| `money.save-up` | Save for something | `money.balance` | By a date; the target is typed | `goals.goal` 2x2; `goals.pace` 2x1; `goals.history` 2x2; `basics.note` 2x1 ("What it is for") |
| `money.pay-down` | Pay something off | `money.balance` | By a date; target zero | `goals.goal` 2x2; `goals.pace` 2x1; `goals.history` 2x2 |
| `money.weekly-limit` | A weekly spending limit | `money.spending` | Repeating, a week | `goals.goal` 2x2; `goals.record` 2x1; `goals.history` 2x2 |
| `money.monthly-limit` | A monthly spending limit | `money.spending` | Repeating, a month | `goals.goal` 2x2; `goals.record` 2x1; `goals.history` 2x2; `money.budget` 2x2 |

Notes:

- The `goals.*` ids and sizes are the catalog's in [05-widgets-and-boards.md](05-widgets-and-boards.md); the table defers to it. The form's words for a time frame and a period are [02-model.md](02-model.md)'s.
- `basics.note` (`web/src/modules/basics/widgets.ts`) is named by id string, which proves a template board can hold another module's tile with no import.
- No template prefills `picked`. A template knows no account and no category.
- No template sets a title that could be a real pot's name.
- `money.budget` is on the `money.monthly-limit` board, at `2x2`. `BudgetTile` draws the server's answer (`GET /money/budget`), so it shows whoever is at the screen the categories they may see, as shares, and says there is no budget to show a reader who is sent none.
- After the change: `make catalogue`, so `docs/catalogue.json` lists Money's two offers and four templates.

### 1.8 Lifecycle, as Money meets it

Every row is the seam's rule ([04-plugin-seam.md](04-plugin-seam.md), section 7) applied to Money; the plug-in writes no code for any of them.

| Situation | What a parent sees |
|---|---|
| Money is switched off | Its two offers and four templates are not in the new-goal form. |
| Money is switched off with goals made | "Paused · Money is switched off"; history kept. |
| The budget is not connected or a sync is failing | The tile keeps its figures and adds "Last read N days ago". Not paused. The platform's `admin.integration` notice is the alert. |
| A parent picks another budget in Admin | `pull` forgets everything of the old one (`deleteEverything`). Every money goal's source reads `missing`; its entries stay. A parent picks again or puts the goal away. |
| An account is closed, a category or a group deleted | `missing` or `partial` as 1.4 and 1.5 say. A renamed group changes nothing. |
| A window with nothing to read after Money was off (the seam's `paused` row in `goal_skips`) | The window reads `Skipped` in the record, as a parent's skip does ([04-plugin-seam.md](04-plugin-seam.md), section 7). |

### 1.9 Tests

All new, in `internal/money` unless stated. Every Go test starts with `t.Parallel()` and writes its own rows with made-up figures.

| Test | World | Proves |
|---|---|---|
| `TestMoneyOffersHoldTheContract` | `storetest.Open(t)`; calls `offertest.Contract(t, offer, ask)` for both offers | `ValidGoalOffer` passes; two reads are equal; a part of a range is the matching part of the whole; refs unique; a level has one reading per day; `Since` is not after today. |
| `TestABalanceIsWorkedBackFromTransactions` | `storetest.Open(t)`, rows written through `saveAccount` and `saveTransaction` | Each day's reading is today's balance less what came after. A split is counted once. An account with no transactions is flat. A debt kind reads as its size and falls. A corrected transaction changes the days from its date on and adds no ref. A day before `Since` gives nothing. A closed account reads `missing`. |
| `TestSpendingCountsEachAmountOnce` | `storetest.Open(t)` | Money out counts up and a refund down. A split counts by its lines and never by its own row. A day with no counted row gives no reading. A deleted transaction leaves the answer. A hidden picked category still counts. One of five categories deleted reads `partial` with the count in the sentence; none left reads `missing`. A group gains a category and loses one with no change to what was picked; a renamed group goes on; a deleted one reads `missing`. A week's days and the same days inside two months add to the same total. |
| `TestTheBudgetsTargetIsOnlyASuggestion` | `storetest.Open(t)` | `Suggest` answers the sum when every picked category has a qualifying target and nothing otherwise; changing `goal_percent` changes no reading and no suggestion. |
| `TestOfferChoicesAreOnlyWhatTheReaderSees` | `moduletest.New(t)` | A parent is offered every open account and unhidden category. A kid is offered only what a parent showed them through the visibility rules. No choice carries an amount. |
| `TestAReadingCarriesNoNames` | `storetest.Open(t)` | With a payee, a memo and a category name on every row, no reading's `Ref` or `Detail` and no state sentence contains any of them. |
| `TestAGoalFollowsTheBudget` | `moduletest.New(t)` with Goals and Money on, the `fakeYNAB` of `money_test.go` behind `apitest.WithOutside`; driven over HTTP only | The type catalog lists both offers with "Parents only" as a locked audience; a goal asked for with any other `seenBy` is refused. A balance goal made with its start set back three months has an entry for each of those days after one request. A sync that brings a new transaction changes today's entry within one run of the jobs. A hand entry is refused. The opened goal carries the "Open in YNAB" label. A weekly and a monthly spending goal over the same categories report the same total for the same days. With Money switched off, both goals read paused and the catalog lists neither offer. |
| The manifest cases | `web/src/app/modules.test.ts` | Every Money template names its own module's offer; every tile names a widget some module brings, at a size it allows. |
| Zero diff in Goals | The phase's review (P8.5) | The phase changes no file under `internal/goals`, `internal/year`, `internal/wire/goals*.go` or `web/src/modules/goals`. |

`TestEveryOfferIsWellFormed` in `internal/modules/modules_test.go` covers both offers with no new case.

### 1.10 Open points

| # | Question | Recommendation |
|---|---|---|
| 1 | Should Money also offer a category's balance (a pot inside the budget), where the budget app's target balance would be the natural suggestion? | Not in the first plug-in. The owner named two offers. It is one more offer in `offers.go` and no change anywhere else. |
| 2 | A balance reading for every day writes about 365 entries a year per goal. Should it answer only days the balance changed? | Every day. A sparse answer leaves the goal's first day without a starting value and breaks "a part of a range is the matching part of the whole". `goals.activity` lists every entry, a fed level's unchanged days included ([05](05-widgets-and-boards.md), section 4.3); leaving them out is an open point for the owner, not a rule of the offer. |
| 3 | May an entry's value be below zero (a card in credit; a day of refunds)? | Yes for a fed entry. [02-model.md](02-model.md) must not put a `CHECK (value >= 0)` on `goal_entries` for the source origin. |
| 4 | `Open` takes no context, so it cannot look up the budget's id for a deep link to the account. | The budget app's front address first. A deep link needs `Open` to take a context, which is a seam change for every module. |
| 5 | Is "this week spans two months" shown for every weekly goal or only for some? | For every weekly window, in the opened goal's record and not on the tile: it is a fact about the calendar, so Goals needs no knowledge of the offer. |
| 6 | The money tables hold no currency. | The unit's label is fixed in the offer for now. Reading the budget's currency format is a change to Money's sync. |
| 7 | `Suggest` has no period, and a budget target is monthly. | The form shows the suggestion with the offer's words ("the budget's monthly target") and the parent adjusts it for a week. |
| 8 | The old design offered "start from the last three months' average" as a spending target. | Later. It needs a second suggestion from one offer, which the seam does not have. |

## 2. Chores (sketch, not scheduled)

> **Not scheduled.** This section is a sketch for the day Chores is built. No phase builds it, and no hand-ticked stand-in is built in its place: until Chores exists, a routine goal cannot be made.

### 2.1 What main has

`internal/chores/service.go` is a stub: a to-do source keyed `chore`, `home.ChoreSource` (`WeekStats`, `Pairings`, `Travel`) and a date contributor, each answering nothing. `web/src/modules/chores` draws fixtures and brings the widgets `chores.grabs`, `chores.mine`, `chores.stars`, `chores.week`, `chores.person`, `chores.bank` and `chores.rewards`.

`WeekStats` cannot carry a goal. It gives a per-person count for a week, with no day the week was completed, no stable reference and nothing about a single job. The offer is therefore written over Chores' own tables when they exist, and `home.ChoreSource` does not change.

### 2.2 The offer

| Field | Value |
|---|---|
| `Key` | `chores.routine` |
| `Label` | "All of a person's weekly jobs" |
| `Shape`, `Direction`, `Counting` | Total, at least, days. One week done is one tick. |
| `Unit` | Count, "weeks", no decimals, step one. |
| `For` | People. A person's set is the jobs whose own person they are; a job they only help with belongs to the other person's set. |
| `Frames`, `Periods`, `Rhythms` | Repeating; a week; a week. The goal stands alone: a week is hit or missed when it ends. |
| `Fields` | None. Whose jobs is the goal's own "who is it for". |
| `Hand` | `GoalHandNone`. No hand tick. |
| `CatchUp` | False. A week of jobs is not an amount. |
| `Integration` | Empty. The numbers are the module's own. |
| `Audience` | Empty. |

### 2.3 Readings

One reading for each week in which the person had at least one job and every one was done.

| Property | Value |
|---|---|
| `Ref` | `week:<monday>` |
| `On` | The latest day any of that week's jobs was ticked for. |
| `Value` | One. |
| `PersonID` | Whose jobs. |
| A job un-ticked after the week was complete | The reading leaves the answer and Goals voids the entry. |
| A week with no jobs assigned | No reading. See 2.7, point 2. |

So the week counts once, when the last job is done. 5 of 6 is not a tick.

### 2.4 What the goal does and does not do

| Behavior | Rule |
|---|---|
| The tile during the week | "5 of 6", then done. The seam cannot carry this today (2.7, point 1). |
| It lists no jobs | The goal's tiles and the opened goal show the count and the record of weeks. The jobs are on Chores' own tiles. |
| It adds no to-dos | Each job is already a to-do from the `chore` source. The goal adds none of its own (2.7, point 3). |
| It needs Chores | With Chores off the offer is not in the form; a goal already made reads paused. |

### 2.5 What Chores must keep and tell

- Each job occurrence, with who it was assigned to, the period it belongs to and the day it was ticked for.
- Every tick and un-tick operation's `kit.Tells` names `chores` as a topic, so Goals' sink marks the sources dirty. Chores calls nothing in Goals.

### 2.6 Template

`chores.weekly-jobs`, "Do all your jobs each week": type `chores.routine`, repeating by the week; board `goals.goal` 2x2, `goals.record` 2x1, `chores.mine` 2x2.

### 2.7 Gaps in the seam this sketch found

Settled when Chores is designed, in [04-plugin-seam.md](04-plugin-seam.md) and for every module.

| # | Gap | Direction |
|---|---|---|
| 1 | A reading exists only once a week is complete, so "5 of 6" has nowhere to travel. | An optional, unscored "so far" on an answer for the running window: a done count and an out-of count per person, shown as words. |
| 2 | A week the person had no jobs must not read as a miss. A module cannot say "leave this window out". (A week the person was away is no longer a gap: since round 12 a parent sets time away for a person or the household, and Goals skips every week it touches for every goal, this one included.) | An optional list of skipped stretches on an answer, written by Goals as rows of `goal_skips`; that needs a fourth `kind` and so a migration. A module proposing time away from what it knows (Chores' travel) is a later idea and is not built. |
| 3 | A routine goal must send no to-do of its own. | Settled, not a gap: a goal whose type's `Hand` is `GoalHandNone` sends no to-do ([04](04-plugin-seam.md), section 4.1), built in phase 7 (P7.6). It also covers Money's two offers. |
| 4 | The target is fixed at one a week; the form should not ask for it. | A fixed target on the offer, or `Suggest` with the field hidden. |
| 5 | Monthly jobs. | A `cadence` field (week or month) on the same offer, later. |

## 3. Workout (sketch, not scheduled)

> **Not scheduled.** Workout is a future module. Nothing below exists: no `internal/workout`, no `web/src/modules/workout`, no table, no integration. Strava and the StrongLifts import are no longer part of Goals. Strava has been read about and never called from this code; StrongLifts' export file has never been seen.

### 3.1 The module

| Part | Sketch |
|---|---|
| Backend | `internal/workout`, listed once in `internal/modules`. Owns its own tables for sessions (a run with its distance and time; a lifting session with every set). Goals reads none of them. |
| Frontend | `web/src/modules/workout`: its own tiles (a week of sessions, the long run), its offers' icons and panels, its templates. |
| Module id and topic | `workout` |

### 3.2 Strava, by OAuth

A `home.Integration` the module declares, in the pattern of `internal/money/service.go` and `docs/integrations.md`. `home.PlannedIntegrations` lists `strava` as planned today (`internal/home/integrations.go`) and gives way when it is declared.

| Point | Sketch |
|---|---|
| Key and secrets | `strava`; `Secrets: []string{"CLIENT_ID", "CLIENT_SECRET"}`, so `INTEGRATION_STRAVA_CLIENT_ID` and `INTEGRATION_STRAVA_CLIENT_SECRET` in the environment and nowhere else. |
| One connection per person | `OAuth.Shared` is left false. Each person connects their own account from Admin, Integrations, and a parent says whose it is. `Sync.Run` runs once for each connected person with `conn.PersonID` (`internal/outside/outside.go`), so one person's run can never land on another's number. |
| Scopes | Strava takes its scopes as one comma-delimited value. The kit joins `OAuth.Scopes` with spaces (`OAuth.Scope` in `internal/outside/oauth.go`), so they are declared as a single element, `Scopes: []string{"read,activity:read_all"}`, which the kit sends unchanged. |
| Tokens | An access token lasts about six hours. The kit already refreshes one and keeps the refresh token sealed in `integration_accounts`; the module never touches it. |
| A run | Asks for that person's activities after the last one kept, a page at a time, and upserts each by Strava's own id. Its `home.SyncReport` says what kind of session and when, never a distance and never a title. |
| A token that stops working | That person alone reads "It needs connecting again."; the others go on. |
| Limits | Per application, and the published figures disagree with each other. Nothing depends on a number; a refusal is an ordinary failed run. |
| First task when scheduled | A live connection test before any code: register an application, connect one parent by hand, and write down what Strava actually sends. The test double is built from that. |

### 3.3 StrongLifts, by a file a parent uploads

StrongLifts has no public API. Its app exports the workout log as a CSV.

| Point | Sketch |
|---|---|
| The endpoint | One operation in Workout, parent only, with the file's text, whose it is and which app it came from in the body. It tells the `workout` topic, so Goals re-reads. |
| Idempotent | A session already held is skipped. The answer says how many were read, added and skipped. The same file twice adds none. |
| Refusals | A device, a kid and a service token are refused by the capability. A file that is not that export is a 422 with a sentence. |
| Not an integration | There is no outside call, so no `home.Integration`. If the app ever offers an API it becomes a second integration with no change to the tables. |
| Not checked | The file's columns. The import is written against a real exported file when the work is scheduled. |

### 3.4 The offers

| | `workout.miles` | `workout.sessions` | `workout.best_lift` |
|---|---|---|---|
| Label | Miles run | Workout sessions | Best lift |
| Shape | Total, at least | Total, at least | Level, best |
| Counting | Sum | Days | |
| Unit | Distance, "mi", one decimal | Count, "sessions" | Weight, "lb", one decimal, step 5 |
| `For` | People | People | People |
| `Fields` | `kinds` (many): run, walk, ride | `kinds` (many) | `exercise` (one, required) |
| A reading | One per activity: its distance. Ref `activity:<the module's id>`. `Detail`: minutes. | One per session: one. Two sessions in a day count as one day. | One per day and person: the heaviest top set of that exercise that day. Ref `day:<yyyy-mm-dd>`. `Detail`: reps and sets. |
| `Hand` | `GoalHandBeside` | `GoalHandBeside` | `GoalHandBeside` |
| `CatchUp` | True: miles are an amount | False: "you can't catch up working out 3 a week" | False: a level |
| `Integration` | `strava` | `strava` | Empty: the numbers come from an upload |
| Screen half | Icon | Icon | Icon and a `Detail` panel: the plates for the next lift |

One measure per goal: a lift goal's number is the top-set weight, and reps and sets ride along as detail on the entry.

### 3.5 The duplicate rule

A run logged by hand and then synced is one run. The rule is the seam's ([04-plugin-seam.md](04-plugin-seam.md), section 4.2), and Workout only declares how close "the same" is:

- When a synced activity is first copied in, the closest live hand entry for the same person, goal and day, within the offer's `Match`, is voided and points at the synced entry. It stays in the history as voided.
- For `workout.miles` the match is a share of the distance (the seam's default is one step or ten percent). For `workout.sessions` any hand tick that day matches.
- A hand entry that day that is not close enough is left alone, and the opened goal flags "possible duplicate" for a parent to settle.
- If the synced activity is later deleted at its source, the hand entry comes back.

### 3.6 Templates

| Template id | Name | Type | Form prefill | Starting board |
|---|---|---|---|---|
| `workout.marathon` | Marathon | `workout.miles` | Repeating by the week, a race day some months out | `goals.goal` 2x2; `goals.pace` 2x1; `goals.history` 2x2; `workout.week` 2x1; `workout.long-run` 1x1 |
| `workout.three-a-week` | Work out three times a week | `workout.sessions` | Repeating, three a week | `goals.goal` 2x2; `goals.record` 2x1; `workout.week` 2x1 |
| `workout.lift` | Reach a lift | `workout.best_lift` | Open ended | `goals.goal` 2x2; `goals.history` 2x2 |

The Marathon board mixes Goals' tiles with Workout's own by id. Workout imports nothing from Goals and Goals holds nothing about a marathon.

### 3.7 Gaps in the seam this sketch found

| # | Gap | Direction |
|---|---|---|
| 1 | A training plan is a list of steps a run ticks; the seam offers totals and levels only ([04](04-plugin-seam.md), open point 1). | A second answer type when Workout is designed. |
| 2 | A marathon is naturally several goals (weekly miles, a long run, a race-day countdown); a template makes one ([04](04-plugin-seam.md), open point 3). | A container template, later. |
| 3 | An offer names one integration, but Strava is connected per person. "Not connected" must be said for the person whose track it is. | The platform's state per account, read by Goals for each track's person. |
| 4 | A reading carries no title, so an entry cannot say "Morning run" ([04](04-plugin-seam.md), open point 8). | Stays out until a name can cross without a private one crossing. |
| 5 | One measure per goal. | Settled by the owner in round 12: a second number is a second goal in the same container; extras (reps, time) are detail on an entry. |

## 4. Adding a fourth plug-in

Follow [04-plugin-seam.md](04-plugin-seam.md), section 10. Use section 1 of this document as the worked example of a module with an outside system and no hand entries, and the fake offer in `internal/example` as the one with hand entries beside it. Add a section here with the offer table, the reading table, the state table and the tests, in the same form.
