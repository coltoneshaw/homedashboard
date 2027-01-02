# Who sees what

Some of what the dashboard keeps is not for the whole family: a parent's own calendar, the budget, the Money page itself. This is the one place that is decided, for every module, for what it keeps and for the pages it has. A parent says who sees a thing in Admin under Visibility, the server keeps the answer, and the server leaves out of every answer what its reader may not see. A screen never hides anything for itself.

## The rule

- **The parents see everything.** A parent signed in, or a service token with the admin scope.
- **A child who has signed in** sees what is for everyone and what names them: by their PIN, or at the wall by tapping their face when they have no PIN (`POST /session/face`, `docs/api.md` section 3). A tapped face proves nothing about who is standing there, so until that child has a PIN, what is shown to them alone is tidiness, not secrecy. Kid lock stops a tapped face from changing things, but face sign-in still works on a locked wall, so only giving each kid a PIN closes it for reading.
- **The wall with nobody signed in**, and any other token, sees only what is for everyone. It is the screen a visitor reads.

Who a thing is for is the nearest rule above it, unless a rule above that is locked (below). A module lists its things as a tree (`home.Thing`, each with the `Parent` it is in), and a rule is one of three answers kept under a thing's id: `everyone`, `people` (the children named) or `parents`. To decide about a thing, look for a rule on it, then on the thing it is in, and so on up. With no rule anywhere above it, the thing's own `Open` says: true for the whole family, false for the parents alone.

`GET /visibility` says what is in force and does not leave it to the screen: each thing carries its own `rule` (if any), its `effective` audience and, when a rule above decides, `inheritedFrom`. `kit.Resolve` is the one function behind that and `Sight.Can`. A `PUT` always writes the rule it is given, even one equal to what is inherited, which is how a parent pins a child; `DELETE` goes back to inheriting.

So a rule on "Calendars" covers every calendar with none of its own, and a rule on one calendar wins over it.

## Making a module's things visible

1. **List them.** The service implements `home.Visibles`: `Things(ctx)` returns every thing, each after the one it is in. An id starts with the module's id, is steady for as long as the thing is the same thing, and matches `^[a-z0-9][a-zA-Z0-9._:-]{0,119}$`. `internal/calendar/service.go` and `internal/money/things.go` are the two there are. Where the thing comes from outside, use the outside system's own id for it and not its name: a budget group is `money.group.<YNAB's id>`, so renaming it in the budget keeps its rule.

   ```go
   func (s *Service) Things(ctx context.Context) ([]home.Thing, error) {
       out := []home.Thing{{ID: "calendar.feeds", Name: "Calendars", Open: true}}
       // ... one home.Thing per calendar, Parent: "calendar.feeds"
   }
   ```

   Nothing else is needed for Admin: `GET /visibility` gathers every module's list and the page draws it.

2. **Ask before answering.** Wherever the module reads one of its things for someone, it asks `kit.Sees` and leaves out what comes back no. The chain is the thing's id and then each thing it is in, nearest first.

   ```go
   sight, err := kit.Sees(ctx, s.deps.DB)
   // ...
   if sight.Can(true, feedThing(e.FeedID), feedsThing) { /* include it */ }
   ```

   A list leaves the row out. One thing asked for by id answers `store.ErrNotFound`, the same as a thing that does not exist.

   A list reads its rows, then hands every row's chain to `sight.Prepare` before the first `Can` about them: the rules for the whole list are then read in one query, and each `Can` reads nothing more. Without it every answer is the same, but `Can` reads once for each row that has no rule of its own (`internal/example/example.go`, `list`). The chain is the module's own tree: `TestChainsFollowTheThings` holds every chain the source spells out to the `home.Thing`s its `Things` lists (each next id is the thing's `Parent`, it ends at the top, and a literal `open` is the thing's own `Open`), so a chain cannot skip a thing it is in, or that thing's rule, a locked one included. A source that is handed its viewer and not the request uses `kit.SeesAs`.

   A reader may be told one thing about what they were not shown: that there is more for the parents. `sight.Kept()` is the only way a module learns it: true once any `Can` of this `Sight` has answered no, and always false for a parent. A list answer may copy it to one boolean, read after the last `Can`, and the screen shows at most one quiet line, "More for parents · PIN". Nothing else is sent: no count, no names, no placeholder. Whoever is sent a thing is sent its values whole, and since a screen never hides what the server sent, nothing is blurred. One thing asked for by id carries no such hint; it is not there.

3. **Test it.** Give the thing to one child and read it as the wall, as that child, as another child and as a parent (`internal/calendar/calendar_test.go`, `internal/money/read_test.go`).

A module never reads `visibility_rules` and never writes this rule again. The one rule it may ask for is a new thing's audience, through `kit.Show` (below).

## A thing's audience as it is made

A module that makes a thing which must start narrower than where it is (a goal made from Money's offer is for the parents and nobody else) says so with `kit.Show`, inside the transaction that writes the thing's row. It is the one way a module writes a rule, and it writes it through the platform:

```go
err = s.deps.DB.InTx(ctx, func(tx store.Tx) error {
    row, err = createGoal(ctx, tx, made, now)
    if err != nil {
        return err
    }
    return kit.Show(ctx, tx, kit.LockedToParents(), true, goalThing(row.ID), containerThing(row.ContainerID))
})
```

- **Same transaction.** The rule commits or rolls back with the row: a failed create leaves no rule, and the thing is never there for a moment for more people than asked. A reader whose `Sight` was read just before the create cannot be shown it by the rule above it either: `Can` reads the rules on a thing's chain again the first time it is asked about a thing it has no rule for, and the row it is asking about was read after that rule committed.
- **Its own thing.** The thing's id must start with the id of the module whose write this is. The platform knows that, not the module; another module's thing, or a call outside a write, is `kit.ErrNotYours`, a 500 that names nothing. A test reads every call in the modules' source and checks the id where the source says it.
- **Narrower, and only at creation.** `kit.ParentsOnly()`, `kit.LockedToParents()` and `kit.OnlyPeople(ids...)` write a rule; `kit.Everyone()` writes none, so the thing inherits. The people named must be in the family now ("One of those people is not in the family.") and able to see what the thing is in ("Those people cannot see where this goes."), both 422. Who can see what it is in is worked out from the `open` and chain the module hands Show, so they must be exactly what its own reads ask `Sight.Can`: a module that passed `open` true for a thing closed by default could name a child its reads would never show it to. Under a locked thing only the parents get through. A thing that already has a rule is refused: Show never replaces a parent's rule. A seed (`kit.ShowAtStart`, never a request) passes `kit.EveryoneRule()` for a thing under a narrower rule that the sample family should all see: it writes an everyone row, only where the thing has no rule yet, and a locked rule above still wins; Show treats it as `kit.Everyone()`.
- **Then a parent's.** After it is made, the thing's rule is a parent's to change in Admin like any other, with one exception: a **locked** rule (`kit.LockedToParents()`) is for the parents for good, and so is everything in the thing.
  - `PUT /visibility/{thing}` with anything but `parents`, on the locked thing or on anything in it, answers 409 "This is for the parents only and cannot be opened", whoever the parent or admin token. The route knows what a thing is in from the modules' `home.Visibles` lists, the same chain `GET /visibility` resolves.
  - `DELETE` of the locked rule answers the same 409. `DELETE` of a rule on something in it is allowed: that thing falls back to the lock.
  - The lock is held where every answer is decided, not only at the route: `kit.Resolve`, behind `Sight.Can` and `GET /visibility`, gives the parents alone to everything under a locked rule, whatever a nearer rule says. A rule written before the lock, or one the route could not see (its module was off), never opens anything under it.
  - No route unlocks a rule. `GET /visibility` marks it `isLocked`, and a thing under it says `inheritedFrom` the locked thing even when it has a rule of its own.
  - A rule on something the locked thing is in never reaches it, because its own rule is nearer.
- **Whoever may make it.** Any caller the operation lets make the thing may ask, a child included: keeping something for the parents as it is made shows nobody anything. Whether a child may make it at all is the module's own rule.
- **Gone with the thing.** The module calls `kit.Forget` in the transaction that deletes the thing's row, which drops its rule, locked or not. A rule left on an id nothing uses shows nothing to anyone. If such an id were used again, `kit.Show` would refuse to make the new thing (the id already has a rule), so the create fails and nothing is shown to anyone.
- **In the log.** What Show wrote is a fact on the write's own line in the log ("shown: goals.goal.12 to parents (locked)"), next to the answer the write got.

## Pages

A page is a thing too, in the same tree, on the same Admin screen, under the same rule. Someone who may not see a page is not told of it: it is not in their dock, and its address is "Page not found", the same as an address nothing answers.

- **The server lists them.** Each module in `internal/modules` declares its `Pages`: the path of each route in its frontend manifest, the page it is `Under`, and whether it is `Closed` (the parents' alone) until a parent says otherwise. A test holds that list equal to the manifests' routes (`TestThePagesMatchTheFrontend`, through `docs/catalogue.json`). A module's first page is the thing `<module>.page`; a page under it is `<module>.page.<key>`, in it, so a rule on Goals covers "Our year" unless that has one of its own.
- **The server decides.** `GET /modules` answers each module with `pages`: the paths whoever asked may open, already cut down with `kit.Sees`. Nothing is sent about a page that was left out.
- **The shell draws the answer.** `RegistryProvider` keeps only the routes the server listed, and a module whose first page is not among them has no dock entry. Nothing in the browser decides who sees a page, and a page never checks for itself: `MoneyPage` is a plain `BoardPage`. Until the server answers, the shell uses what it last said to this screen.
- **A core module's pages are not things.** Each person's page is always there: it is the wall. Admin's page is `ParentsOrWallOnly`: `GET /modules` sends it to a parent (`auth.Principal.Parent()`: signed in by PIN or the proxy, or a token with the admin scope) and to an enrolled screen with nobody signed in, and not to a signed-in kid, a token that only reads, or a browser nobody enrolled. The bare wall is sent it because the page asks a parent for their PIN ("Admin needs a parent"). It is not a thing, so no parent can open it to others, and it is what the server lists, not the gate: Admin's endpoints refuse a reader who is not a parent on their own. A kid signing in at the wall refetches everything, so Admin goes away, and it is back when they sign out; an address the server did not list is "Page not found".
- **Adding a page** is one route in the manifest, one `Page` beside it in `internal/modules`, and `make catalogue`. It is open unless it says `Closed`.

A page and what it shows are separate things. Hiding the Money page from a child does not hide a category they were given, which a tile on their own board can still be linked to; and opening the page to them shows them only the categories they were given.

### A parent at the wall

The wall with nobody signed in is everyone, so what is for the parents is not on it; at most a list says, in one quiet line, that there is more for the parents (`Kept`, above). The key at the top of every wall screen is how a parent says they are there (`ParentButton`): their PIN makes the screen theirs, with every page and every category, until they tap it again or the PIN runs out from nobody touching the screen. On a phone signed in through the proxy, a person is already who they are.

A parent's own face in the dock is a second way in: it opens a PIN pad titled with their name, and only their PIN opens it: anyone else's PIN, the other parent's included, is a wrong guess that counts toward tries left and the lock. The session it gives is the same one the key gives, and the key (which names no one) still takes any parent's PIN. Either way their face is ringed, and Done or the key again signs them out. A parent who is here and taps a kid's face acts for that kid without a PIN; they are never the other parent without that parent's PIN (`docs/modules.md`, "Who is here").

A parent may reset the other parent's PIN from Admin (`auth.MayChangeCredentials`, the owner's ruling) and then sign in as them, so what is kept to one person is kept from the children and the wall, not from a parent who resets that PIN. The reset is written to Admin's log, naming who did it and for whom.

## Tiles

A tile on a board is a kind of widget, and the server decides who is sent it, as it does for a page.

- **The server lists every widget.** Each module in `internal/modules` declares its `Widgets` beside its `Pages`: the widget's id as its manifest gives it, and `Seen`, who may see a tile of it. `Seen` empty is everyone who sees the board. `Seen` naming a page's path (of any module) is whoever may open that page as it is, so that page's rule in Admin decides: a parent who opens the page to someone opens its tiles to them too, and only them. `Seen` of `modules.ParentsAlone` is the parents alone, and no rule opens it: it is for a widget whose route answers only a parent. A child's own screen at a page (`KidName`) does not open the page's tiles. A locked rule on the page, or on a page it is under, keeps its tiles for the parents, whatever rule is below it. A widget no module lists is the parents' alone. `TestTheWidgetsMatchTheFrontend` holds the list equal to the manifests through `docs/catalogue.json`, and a widget the frontend marks `isParentsOnly` is one with a `Seen`; `TestATiedWidgetIsNoLooserThanItsPage` holds each tie to exactly its page's readers. `modules.Registry.SeesWidget` is the one test.
- **Today's ties.** Money's nine tiles for a parent (`money.used`, `money.days`, `money.budget`, `money.spending`, `money.went`, `money.savings`, `money.year`, `money.waiting`, `money.coming`) and `goals.money` are tied to `/money`, which starts closed. Every one of them draws for a reader the page is opened to: they read `GET /money/budget` and `GET /goals`, which send that reader shares of what they may see and say when there is more for the parents, never a 403. A widget whose route refuses every reader who is not a parent is the parents' alone, not tied to a page: `chores.travel` reads `GET /chores/trips`, which answers only a parent, so it stays the parents' even when a parent opens the Travel page to others. Money's kid tiles and every other widget are for everyone who sees the board.
- **`GET /boards/{key}` sends a reader only the tiles they may see.** The others are left out of the answer; the tiles left in keep their order and nothing is moved for them. A tile set to give way to a tile left out is sent with no schedule, exactly as a tile that never had one. A board with no tile its reader is sent answers as one nobody arranged (`isArranged` false), for every reader, a parent included, so the screen draws its starting layout: a board saved with no tiles, one that holds only tiles they may not see and one a person put back all read the same. Nothing else is sent about a tile left out: no count, no gap. A tile of a module that is off is left out for everyone but a parent, as its pages are; a parent is sent it, to arrange the module before it is switched on, and every other tile. `savedAt` is when anyone last saved the board, a parent's change to a tile the reader may not see included; it says when, not what.
- **A tile naming a thing is held to the thing.** A tile whose settings name a goal, a list, a parent's training or a number to follow is sent to a reader only when they may see that thing as well as the widget. A module whose widgets name its rows implements `home.TileSeer` (`NamingWidgets`, `HiddenTiles`): goals by `seriesId`, fitness by `personId`; the platform answers for `lists.list` by `listId`. A tile with a `follow` is held to that number through the same batched `kit.MayReadAll` as `showWhen`. A thing that is gone hides its tile exactly as one the reader may not see, so the answer never says which. A tile that names nothing yet is sent. Each kind is read once for the whole board, however many tiles name it, and a parent is never held back by it. `chores.person` has no hook: the person it names is only whose stars it shows in a race every reader sees. `TestEveryTileThatNamesAThingIsSeen` reads `docs/catalogue.json` and holds every widget with such a setting to a hook, a follow, or a written reason.
- **A write keeps what the writer was not sent.** A person arranging their own page sends only what they were sent. What they send is checked as if it were the whole board, so a schedule naming a tile they were not sent is refused with the same sentence as one naming a tile that is not there. The server then reads the stored board under its lock, in the same transaction as the write, and puts each tile they were not sent back at the place it had, byte for byte: its id, widget, size, settings, schedule and its order among the others. The tiles they sent are kept exactly as sent. A tile sent back with no schedule where its stored one gave way to a hidden tile keeps the one it had. Two changes only a parent can see: a hidden tile whose id the writer sent moves aside to a fresh id (`<id>-2`), and what gave way to it follows; and a hidden tile that gave way to a tile the writer took off closes up instead, because the replacement is gone. A tile of a widget they may not see, of one no module lists, or naming a thing they may not see or that is gone, is refused with one sentence for all. A parent may keep a tile of any widget.
- **Putting a board back keeps them too.** A person's `DELETE` keeps only the tiles they were not sent, alone: it reads to them as no arrangement, so they see their starting layout, and to a parent as those tiles. On a board that already reads to them as no arrangement it answers 404 and writes nothing, as on a board nobody saved, whether or not it holds tiles they may not see. A parent's `DELETE` forgets the board.
- **`GET /modules` says which widgets.** Its `widgets` lists, for whoever asked, every widget they may see, from the same test, those of a module that is off included only for a parent. A screen builds a board nobody has arranged, and its gallery, from that list.
- **Nothing else names a tile.** `board.updated` carries only topics, and the catalog lists kinds of widget, never what is on a board.

The board behind a page is the page's. `GET`, `PUT` and `DELETE /boards/{key}` answer a reader who may not see the board as a key nothing answers, 404. A module's own key (`money`) is seen by whoever may open its first page as it is. A child's own screen at a page (`money.kid.<id>`) is seen by that child alone among the children, while the page or their own screen is open to them, never by a brother or sister; by a parent; and by the wall and tokens by the page's own rule. Any other key under a module is seen by whoever is sent one of its pages. A core module's boards (Today, each person's page) are everyone's. A person's page for someone a parent set inactive reads to anyone but a parent as the page of someone who never was: nobody arranged it, and nobody but a parent arranges it.

## What a tile that shows when says

A tile may carry `showWhen`: it is drawn only while a number another module gives stands a certain way (`docs/api.md`, "A tile shown by a number"). The number is a thing with its own readers, so the tile is held to them.

- **Who is sent it.** `GET /boards/{key}` sends a tile with `showWhen` only to a reader who may read its number (`kit.MayReadAll`, one batched read for every such tile on the board, asked on every request; a saved `showWhen` is never trusted later, since a parent may hide the thing after it was saved). To anyone else the tile is left out as in Tiles above: the board is byte for byte the board without it, a tile in its place `whileOff` closes up, nothing counts it, and a save or a delete by that reader keeps it as it was. A save naming a number the writer may not read is refused with one sentence for every reason.
- **What it says.** A tile that is sent carries `shown`: `shown`, `hidden` or `unknown`, never the number, a name or a status. A parent is also told why a tile is `unknown` (`reason`: the module is off, the number or its person is gone, the read was slow or failed); anyone else gets the state alone.
- **How it is read.** The server reads the number with nobody signed in, so the answer cannot depend on who asked; a contract test holds every number a tile may follow to the same answer for the wall, two children and a parent as for nobody. The answer is kept for 30 seconds, per number, day, test and line, and dropped at once when the number's module tells a change. It holds only the state. It is looked at only after the reader's own may-read check has passed, so whoever filled it first decides nothing about who is told.
- **No new event.** Nothing is published because a tile with `showWhen` exists or because its answer changed. A read that finishes late fills the cache and tells nobody; the screen asks again itself.
- **Kid lock and Away.** `GET` is a read, so a locked wall reads it without a PIN, and the save is the ordinary `PUT /boards` write. The away gate hides `/boards` entirely.

What is left, and accepted:

- **A reader who may read the number learns which side of the line it is on.** They could read the number itself.
- **Reads are bounded.** All the reads a board needs share 600 ms; what is not back by then is `unknown`. Only a reader who may read a number waits for it: a board with a tile they may not read calls no module.
- **Timing for a tile a reader may not read.** Its cost is the batched may-read check: the module's switch and, for a number kept by a thing, its Reveals, the module's things and the rules, a few database reads. A reader sent no tile with `showWhen` reads nothing more than that. Closing it fully would mean timing every board to a fixed budget, which costs every board. Measured on the test database, `GET /boards/today` as a child, 1,000 timed reads after 50 to warm up, three rounds each:

  | board | median | p90 |
  | --- | --- | --- |
  | one tile they may read and three plain ones | 3.80 to 4.01 ms | 4.98 to 5.32 ms |
  | the same, plus a tile they may not read | 3.83 to 3.90 ms | 5.08 to 5.29 ms |
  | three plain tiles | 2.28 to 2.45 ms | 2.82 to 3.53 ms |
  | the same, plus a tile whose number is for parents only | 2.26 to 2.83 ms | 2.65 to 3.88 ms |
  | the same, plus a tile whose number is kept by a thing they may not see | 2.50 to 2.73 ms | 3.28 to 3.47 ms |

  One more hidden tile on a board that already reads costs nothing that can be timed, nor does a parents-only number. A board whose only such tile is kept by a thing is about 0.2 ms slower at the median, measured beside the server: the one rules read `sight.Prepare` makes so that a rule just changed is seen. The module switches come from the read the board already made for its widgets, and the people are read only for numbers the reader may read. A parents-only number is inside the noise. Nothing holds a module's things between requests to save the rest: a held list could still say yes after a parent removes a thing or changes its default on another copy, before the event arrives, and a board never says yes where `kit.MayRead` would say no. The time left separates only a board with a number the reader may not read, one bit, and would need many samples across the network to see.
- **A line is its own read.** The cache is per number and line, so tiles that follow one number with different lines each read it. It is bounded: 16 such tiles on a board, 600 ms, only numbers the reader may read, and each save is a write a parent can see.

## Notices

A notice has an audience: everyone, parents only (`kit.ForParents()` when a service raises it), or named people and the parents (`kit.For(personIDs...)`). It does not point at a `home.Thing`. The reader test is one rule, `store.NoticeReader`: the audience includes the reader (`auth.Principal.NoticeReader()`), and the reader may open a page of the module the notice is from. `home.NoticeReaderFor` puts the two together for the list, the counts, the clears and the phones, so a kid the calendar page is closed to is sent none of its notices. The live stream names no notice, only the topic to read again, and asks the audience alone. A parent reads every notice. A person signed in as themselves reads a notice that names them: a kid by PIN, by tapping their face at the wall, or through the proxy. A brother or sister, the wall with nobody signed in and a token that is not an admin's never read a notice for named people, and are not told one exists. A notice that names nobody active (its people were removed or set inactive) is the parents' alone, never everyone's. The rule is the page's rule: the server never sends a reader a notice they may not see, and a screen never hides what the server sent. The list, the counts the web works out from it, the clear by id (a 404 for a notice the reader may not read, like an unknown id), the clear by type and subject (what the reader may read only, still a 204) and the live stream all follow it, and the stream decides at each event for parents or named people by whoever is signed in on that screen then, not when it opened. A widget never filters by audience. `docs/api.md`, Notices, has the details.

A notice about a thing goes to exactly who may see the thing, or fewer, never wider. Calendar's time-to-leave alert is the case there is: it is for everyone when the wall with nobody signed in may see the event's calendar, for the people the calendar is given to and the parents when it is given to named people, and for the parents when it is narrower still (`docs/api.md`, Calendar).

A phone that gets notices belongs to one person, and only that person, signed in on it, can turn them on (`internal/push`; `docs/api.md`, "Notices on a phone"). Who has them on is for parents: `GET /push/subscriptions`. The phone itself is told only whether they are on there, and where a phone is reached is sent to no one, parents included.

### What a phone says

A phone draws a notice on its lock screen, where anyone who picks it up can read it, signed in or not. So a phone is never told what a notice says. A service gives each type of notice it wants on phones one fixed line (`home.PushLiner`), and a type with no line never leaves the house. The registry refuses a line with a number, a place for a value or a line break at start. The lines today are the calendar's, "Time to leave", and the movies', "A film is ready": never which film, or who asked for it.

**Sensitive: every new entry in a `PushLines()` needs a security review.** Ask of the line, and of the fact that it comes at all: is it fine for anyone in the house to see on a lock screen? `TestEveryLineForPhones` lists every one, so a new line cannot come in without a change there.

## Away

While a parent has said the household is away, a wall shows nothing of it: the time, urgent notices for everyone, and the way back in with a parent's PIN (`docs/api.md`, section 3, "Away"). It comes before every rule on this page: a parent signed in at the wall is hidden from too.

It hides from the `wall` kind of device only. These are not hidden from:

- a phone or laptop, signed in as a person or enrolled as a `browser` with nobody signed in;
- a service token;
- a browser signed in through the household sign-in with no wall cookie.

So enroll a wall as a wall, and never sign its browser in to the household sign-in (`docs/kiosk.md`, section 5).

## What is under it today

| Thing | Listed in Admin | Held by the server |
|---|---|---|
| Calendars, and each calendar on the wall | Yes | Yes: the calendar's events are left out of every read |
| The budget: its groups and categories | Yes | Yes: `GET /money/budget` sends a reader only the categories they may see (a child: what is for everyone and what names them, never less than the wall), with `isMoreForParents` when one was left out, and that one answer is what the Money tiles draw and what a tile or a goal can be linked to |
| Transactions and bills (`money.ledger`) | Yes | Yes: `GET /money/coming` and `GET /money/review` send a reader who may not see it no items and no counts at all, never an empty list or zeros, with `isMoreForParents` |
| Money in and out (`money.flow`) | Yes | Yes: `GET /money/budget` carries `flow` only for a reader a parent has given it, and no `flow` member at all for anyone else |
| Accounts | Yes | Yes: `GET /money/accounts` sends a reader only the open accounts they may see, with `isMoreForParents` when one was left out, and `balanceCents` only to a parent; no ref or number goes out |
| The pages of every module that can be switched off | Yes | Yes: `GET /modules` sends a reader only their pages, and the dock and the router are built from it |
| The house (`house.all`) and its parts: lights, scenes, speakers, cameras and signals (doors, garage, heat, laundry, bins) | Yes | Yes: `GET /house` leaves out each part its reader may not see and says only `isMoreForParents`; a change to a thing in such a part is a 404 |
| The star race in Chores (`chores.race`), and each person in it (`chores.race.<id>`) | Yes | Only the race: `GET /chores` leaves a person's weekly totals, change on last week, places, who is just ahead (`behindNext`, which also never names a person the reader may not see) and four weeks out for a reader who may not see them, and out of the family's total, the places and last week's winner. Not their jobs: the jobs, each job's stars, what is done, `leftStars`, `leftToday`, `canTick`, `GET /stars` and `GET /todos` are the family's and are always sent Apart from any rule, places are for parents: a reader who is not a parent (a kid, the wall with nobody signed in, a token without the admin scope) is sent the stars and no `place`, `placeLastWeek`, `starsChange`, `behindNext`, week `place` or `lastWeekWinner`, absent from the JSON, and the people in the family's own order. A parent signed in at the wall by PIN is a parent |
| Trips on the calendar (`chores.trips`), under the Chores page | Yes | Chores' trips on the calendar, all-day. Open to the family and the wall until a parent says otherwise; a service token of any scope is never sent them, because they say when the house is empty. A trip is not hidden on the Travel page, which only parents open |
| Goals: all of them, each container, and each goal (one thing for a goal and every goal that does it again) | Yes | Yes: every Goals read leaves out what its reader may not see, one asked for by id is a 404, a list says only that there is more for the parents, and a goal's path stops below the nearest container its reader may not see |
| A parent's training in Fitness (`fitness.people`, and each active parent `fitness.person.<id>`) | Yes | Yes: closed until a parent opens it. A reader who may not see a person is sent nothing of them: the week, the history, the strength list and one workout by id leave them out (404 by id), their goal offers are parents only, and the line a workout puts in their log follows the same thing |

Money's page starts closed. A child signed in as themselves has their own screen at it, a thing of its own, `money.page.kid` ("A child's own Money screen"), under `money.page` and open: with no rule they are sent `/money` in `GET /modules` and answered `GET /money/kid`, and the nearest rule decides, so a parent who sets the page or that screen to the parents, or to other people, takes it from them in both places. The parents' board and the budget stay closed to them. Every other page starts open. Goals start open, but for a goal made from an offer that locks its audience (`Goal: OutputGoalLocked`: Money's and Fitness's): the lock is written as the goal is made, and `PUT /visibility` with anything but `parents`, or `DELETE`, answers 409 on it. No goal type or unit alone makes a goal the parents'; any other goal is theirs alone only by a rule a parent sets.

The budget is closed until a parent opens it: with no rule, the wall and the children are sent none of it. A group is a thing of its own (`money.group.<id>`): a category given on its own, in a group that is still the parents', is sent with no group name (`group` is `""`) and no row in `groups`, and counts only in the whole budget (`total`). A category is sent as a share (percent of its limit used, percent of the way to its target), and an amount only to a parent: a parent signed in by PIN at the wall (until the PIN runs out), through the proxy, or a token with the admin scope. The family view, a locked wall with nobody on it, a child and any other token are sent shares and nothing else, and the amounts are not in their JSON at all: the server never puts them there, and no visibility rule can open them. The same answer carries five more shapes, each over the categories the reader may see and no others: `spending` (each day of the month as a share of the busiest day), `savings` (the pots, month by month, as a share of the highest month and of their targets, with `neededOfTarget`, the share each month had to hold to be on time for the dates they are due), `went` (each limit's share of the month's spending, with `lastMonthPercent` beside it, left out when nothing was spent last month), `goals` (each pot with a target: `due`, `forecast` and `lateMonths`, and what a month adds against what a month needs, as `addsPercent` and `needsPercent` of the target) and `biggestDays` (the five days that cost the most this month and the categories each went on). A goal's due date is the month its "balance by a date" target names in the budget app; a goal with none has no `due`, `lateMonths` or `needsPercent`. For a parent each of them also carries its money in whole cents: `amounts` on a category, a group and the whole budget (`spentCents` and `limitCents` for a limit, `savedCents` and `targetCents` for a pot), `spentCents` on a day of `spending` and on a day of `biggestDays`, `savedCents`, `targetCents` and `neededCents` on a month of `savings`, and `addsCents` and `needsCents` on a goal. When a parent's PIN runs out the next read is shares only; the shell fetches again when it ends (`useSessionEnds`).

Money in against money out (`flow` on the same answer) is a thing of its own, `money.flow`, at the top level beside Transactions and bills and not under the budget, because a share of the family's income says more than any category does: a parent who gives someone the whole budget has not given them this. With no rule only the parents are sent it; a reader it is not given gets no `flow` member at all. Its share (`inOutPercent`) goes to whoever it is given; its amounts (`inCents`, `outCents`) only to a parent, whatever the rule. No reader but a parent is sent any amount in cents anywhere in Money, so nobody else holds a number to work income out from the share.

One category's money, `GET /money/categories/{ref}`, is amounts, so it is refused to everyone who is not a parent by the same rule that leaves amounts out elsewhere: 403, with the same body for a real ref and a made-up one. For a parent it answers the latest month kept (what is left, and the amounts as on the budget) and 404 for a category the budget hides or does not have. It is how a project's screen shows the category linked to it: a project stores only the ref, and sends it only to a parent (`docs/projects.md`, Money).

A number a tile is linked to follows the same answer. The frontend has no "parents only" switch for one: a tile can be linked to any number its reader is sent, and shows what was typed in to a reader who is not sent it (`docs/widgets.md`).

A budget group read before groups were kept by YNAB's id has none until the budget is next read (within the hour): until then its categories are listed straight under Budget.

Which week of the chores board: `GET /chores?date=` answers a reader who is not a parent for this week and the week just closed, so the reset page works on the wall (the owner's word, 26 Dec, q853). Older weeks and weeks ahead are a parent's. What a reader is sent inside a week follows the rules above, and writes are unchanged.

## A module's settings

`GET /modules/{id}/settings` is open to the wall but sends a parent the whole object and anyone else only the keys the module lists in `Module.OpenSettings` (`internal/modules`), which is none by default: a new setting is closed until it is listed. A screen that must read a setting at the wall lists its key, and a test holds each listed key to a `<name>Settings.ts` of the module. A module that is switched off lists none. A setting a parent can hide, such as Idle's album, is never listed: the module sends it itself, only to a reader who may see it.

## Whose board it is

Who sees something is this document. Who arranges a board is a second, smaller rule, kept beside the boards (`canArrange`, `internal/httpapi/routes_boards.go`) and not a visibility rule:

- **A person's page is theirs.** The board `me.<id>` belongs to that person. Every other board (Today, Money, a module's page) is the whole family's.
- **A board a parent made is the parents'.** A parent makes, names and removes boards (`/made-boards`); a name is the household's, so a second board with the same name, case and padding aside, is a 409 "There is already a board called <name>." on make and on rename; each is a thing `board.<key>` in Admin, Visibility, starting for the parents alone (or Everyone, if the maker said so). Only parents arrange, rename or remove one, even a child who may see it; a reader who may not see it gets 404 on every route for it, as for a key nothing answers. Removing one takes its arrangement and its rule and touches nothing its tiles showed. A board a module holds under one of its things (`made_boards.under_thing`, today a project's), and a list likewise (`lists.under_thing`), has no rule of its own and is not in Visibility: it follows that thing's chain (`kit.UnderChain`), and a rule put on it is refused (409).
- **A parent arranges any board.** A person arranges their own page, signed in as themselves. Nobody else arranges anything: not a brother or sister, not the wall with nobody signed in, not a token without the admin scope.
- **A kid signed in by their face is themselves.** At the wall they arrange their own page, unless a parent has locked it, and nothing else.
- **A parent can lock a kid's page** (Admin, People, "Can arrange their own page"; `people.board_locked`). Nobody starts locked. A locked kid's page is arranged only by a parent.
- **The server says and the server holds.** `GET /boards/{key}` answers `canArrange` for whoever asked, and the Arrange button is on the screen only when it is true. `PUT` and `DELETE` are refused with 403 for anyone else.
- **It is not kid lock.** Kid lock is about the screen: a locked screen answers 423 to any change and asks for a parent's PIN. This is about the person, on any screen.

## Lists

The platform list (`kit.Lists`, the owner's plan in q1119) keeps every rule below in the kit, so a route only calls it and no route can skip one.

- **Who sees a list** is its thing, `lists.<id>` under `lists.everything`, closed as made, with the audience its maker chose. A list of an `Open` kind (the grocery list) has no rule as made, so everyone sees it until a parent sets one; a parent can hide it that way. A reader who may not see it gets 404, as for a list that is not there. A list whose module is switched off is not there.
- **A list held under a module's thing** (a project's, a contact's gift list) has the thing's chain and no rule of its own, and its module also answers whether the reader sees the thing (`home.HeldSeer`, `docs/lists.md`, "Held lists"). Both must say yes; the module only narrows, and no module, an error or a gone thing is not seen. A kind that `StaysHeld` keeps its lists out of `GET /lists`, list tiles and Today.
- **Who may add** is the list's own setting: anyone (the bare wall too), someone signed in, or a parent. On a person's list `kit.ActFor` holds as well, so a kid never adds to a brother's or sister's list. A row given to a person is likewise `kit.ActFor` that person.
- **Who may tick or untick** is whoever may add, and on a row given to a person, that person and a parent (the owner's answer q1125). A kid may tick a sibling's row on a list they may add to, on the list and from Today; a list only parents add to is the way to hold each kid to their own (q1125, q1141). The bare wall ticks only where it may add.
- **Who may change or remove a row**: the one who added it while it is open, or a parent. A ticked row, a row the wall added and giving a row to someone are a parent's.
- **Who sees a made list** (`POST /lists`): everyone when it is for everyone, else its person and the parents, else the parents. Changing either rewrites the rule. Only a summary with `canEdit` (a parent's) carries `whoAdds` and `isForEveryone`; a kid's `GET /lists` never does.
- **On Today** a row given to a person (the to-do source `list`) is shown only to a reader who may see its list, and ticked there by the same rules as on the list, with someone signed in as every source asks (the bare wall gets "Tap your face first"). A list under a project follows the project's rule. A parent naming someone else for it gets 409.
- **A price on a row** is what a person typed, not Money's data. Who sees it is who sees the list, and who may set it is who may add or change the row. Today's `list` source never carries it.
- **Who may make, change, put away and clear a list**: a parent. A reader who may not see the list gets 404 before the parent check. A module that keeps a list of its own makes it at its seed or start with `MakeAtStart`, which refuses any request and anyone signed in. A `ModuleManaged` kind (the grocery list) is made and put away only by a parent inside its own module's write (`MakeTx`, `ArchiveTx`, `BringBackTx`, `RenameTx`, `ShiftDaysTx`); the `/lists` routes never change it or put it away, a parent's request included (409).

## Saved project templates

A template a parent saved from a project (`docs/projects.md`, "Saved templates") is the parents' alone: a kid and the bare wall are sent only the templates built in, from `GET /projects/templates`, and every route that reads one template, saves, changes or removes one is a parent's (403 to anyone else). A saved template carries the row names and note lines of a project that may have been shown to the parents alone, and it has no rule of its own to follow the project's, so it is closed to all but the parents. Saving reads the project as the parent sees it: one they may not see answers 404.

## Contacts

A contact marked `isParentsOnly` goes to parents alone: a kid, the bare wall and a read token do not get it in `GET /contacts`, get 404 by id, and get none of its dates on the calendar or Today. The rest follow one thing, `contacts.all`, open to start. There is no thing per contact: the stored flag is the one truth (`docs/people.md`). A contact's private part (phone, email, address, notes) goes only to a parent signed in as a person, only by id; for anyone else, a token of any scope included, the `details` key is absent (`docs/people.md`, "The private part"). Keeping in touch (the rhythm, the marks and the log of calls and visits) follows the same rule, as the `touch` key (`docs/people.md`, "Keeping in touch").

## What it does not do yet

- **A kid arranging at the wall.** A kid arranges their own page where they are signed in as themselves: their phone, through the proxy. At the wall the Money screen asks for that kid's own PIN: the PIN call takes a `personId`, only that kid's PIN opens it, and a sibling's or parent's PIN counts as wrong toward the lock. A kid with no PIN set is refused with a 409 (a parent sets one in Admin).

- **Changing, not seeing.** Who may change a thing is still `kit.ActFor`, `kit.OnlyOwner` and the endpoint's own capability. A second answer beside each rule ("may change") would bring it here.
- **Roles.** A rule names children one by one. A named group of people would be a fourth `audience`.
- **A widget as a thing of its own.** A tile is tied to a page or is everyone's (Tiles, above); no parent sets a rule on a kind of widget by itself.
- **A board's defaults on the server.** A board nobody arranged is drawn from its page's `defaults` in the web. The web takes those from `GET /modules`' `widgets` (the frontend's work, t511), so a default tile is drawn only for whoever may see it.
- **A page asked for directly.** The server sends the same app to every address, and the app then draws "Page not found" for a page its reader was not sent. The address is not refused before the app loads, so the browser's address bar still shows it.
- **A screen that was never enrolled.** It is nobody, and every read refuses it. It is drawn with every page and none of their contents, as it was before.
