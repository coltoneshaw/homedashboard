# Who sees what

Some of what the dashboard keeps is not for the whole family: a parent's own calendar, the budget. This is the one place that is decided, for every module. A parent says who sees a thing in Admin under Visibility, the server keeps the answer, and the server leaves out of every answer what its reader may not see. A screen never hides anything for itself.

## The rule

- **The parents see everything.** A parent signed in, or a service token with the admin scope.
- **A child who has signed in** sees what is for everyone and what names them.
- **The wall with nobody signed in**, and any other token, sees only what is for everyone. It is the screen a visitor reads.

Who a thing is for is the nearest rule above it. A module lists its things as a tree (`home.Thing`, each with the `Parent` it is in), and a rule is one of three answers kept under a thing's id: `everyone`, `people` (the children named) or `parents`. To decide about a thing, look for a rule on it, then on the thing it is in, and so on up. With no rule anywhere above it, the thing's own `Open` says: true for the whole family, false for the parents alone.

So a rule on "Calendars" covers every calendar with none of its own, and a rule on one calendar wins over it.

## Making a module's things visible

1. **List them.** The service implements `home.Visibles`: `Things(ctx)` returns every thing, each after the one it is in. An id starts with the module's id, is steady for as long as the thing is the same thing, and matches `^[a-z0-9][a-zA-Z0-9._:-]{0,119}$`. `internal/calendar/service.go` and `internal/money/things.go` are the two there are.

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

   A list leaves the row out. One thing asked for by id answers `store.ErrNotFound`, so a reader learns nothing about what they were not shown. A source that is handed its viewer and not the request uses `kit.SeesAs`.

3. **Test it.** Give the thing to one child and read it as the wall, as that child, as another child and as a parent (`internal/calendar/calendar_test.go`).

A module never reads `visibility_rules` and never writes this rule again.

## What is under it today

| Thing | Listed in Admin | Held by the server |
|---|---|---|
| Calendars, and each calendar on the wall | Yes | Yes: the calendar's events are left out of every read |
| The budget: its groups and categories | Yes | Nothing to hold yet: Money has no endpoint that reads them out |
| Accounts | Yes | The same |

Money's rules are kept and wait for its endpoints; the screens that draw Money today draw sample numbers.

## What it does not do yet

- **Changing, not seeing.** Who may change a thing is still `kit.ActFor`, `kit.OnlyOwner` and the endpoint's own capability. A second answer beside each rule ("may change") would bring it here.
- **Roles.** A rule names children one by one. A named group of people would be a fourth `audience`.
- **What a screen shows of itself.** A dock entry, a page and a widget are not things yet, so the Money icon shows for everyone and the page asks for the PIN. Listing them as things, and one endpoint that tells a screen what its reader sees, would let the shell leave them out.
- **Goals** keep their own "parents only" switch.
