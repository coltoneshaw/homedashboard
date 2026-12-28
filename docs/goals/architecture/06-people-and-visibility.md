# 06. People and visibility: who is here, and who sees what

Status: design only. Nothing here is built. Every file cited as existing was opened on the working tree at `2a4d11b`; everything marked **new** does not exist yet. Main moved from `27fb4b5` to `2a4d11b` after this was first written: who arranges a board, a parent's key at the top of the wall and a module's pages as things are main's now, and sections 1, 3, 4, 6 and 7 say so. Round 12 made a parent's "Skip a week" into skips and time away.

This document answers two questions for Goals:

1. **Who is here?** Which person a screen is answering, how that starts and ends, and whose name goes on what is logged.
2. **Who sees what?** Which containers, goals and values a reader is sent.

Both are the platform's mechanisms. Goals adds no session, no principal, no visibility rule and no switch of its own. The platform parts this document relies on are specified in [08-shared-platform.md](08-shared-platform.md) and referred to here by id (P1 to P5, D3, D4, S3). This document says how they behave together and what Goals does with them.

Related documents: the model and its columns are [02-model.md](02-model.md); the plug-in seam is [04-plugin-seam.md](04-plugin-seam.md); widgets and boards are [05-widgets-and-boards.md](05-widgets-and-boards.md); routes, wire fields and events are [07-backend-and-api.md](07-backend-and-api.md); decisions and open questions are [10-decisions.md](10-decisions.md).

Examples use a made-up family: Alex and Jo are parents and have PINs; Fi and Wren are kids and have none.

## 1. What main has

Nothing in this section is rebuilt.

| Fact | Where on main |
|---|---|
| A request resolves to one principal: nobody, a device, a person by PIN on a device, a person through the sign-in proxy, or a service token | `internal/auth/auth.go` (`Kind`, `Principal`, `Parent`, `Is`, `Allows`) |
| Three capabilities: `CapPublic`, `CapWall` (any authenticated principal; a token needs the write scope to change anything), `CapParent` (a parent by PIN or proxy, or a token with the admin scope) | `internal/auth/auth.go` |
| A device is `wall` or `browser`, sent to the screen as `deviceKind` | `devices.kind` in `internal/store/migrations/00001_core.sql`; `internal/wire/session.go` |
| `POST /session/pin` takes a PIN and, from a face's pad, the tapped `personId`: only that person's PIN opens it, anyone else's is a wrong guess, and a person with no PIN is a 409. With no `personId` the PIN says who it is. No two people share a PIN. It needs an enrolled device and answers 403 to a proxy or token caller | `internal/httpapi/routes_session.go` (`start-pin-session`); `internal/auth/pinsession.go` (`StartPIN`, `whose`) |
| One person at a time on a device: opening a session ends any other open there | `openPinSessionTx` in `internal/auth/pinsession.go` |
| A PIN session ends after 5 minutes untouched or 30 minutes in all (`PIN_IDLE_TIMEOUT`, `PIN_MAX_AGE`). A write keeps it alive; a read does only with the header `X-HD-Active: 1`, which `lib/api.ts` sends on a read within 3 seconds of a tap or key, never on a polled route or during a sign-out (`lib/activity.ts`) | `internal/config/config.go`; `internal/auth/service.go` (`pinSessionGood`, `resolveDevice`); `internal/httpapi/server.go` |
| Wrong PINs on a device lock its pad for every PIN: 5 in any 15 minutes, 20 in any day. A kid's right PIN clears nothing, a parent's clears the 15 minutes; a parent's unlock or setting any PIN clears both | `internal/auth/pinsession.go` (`PinShortTries`, `PinDayTries`, `roomAt`); `storePinHash` in `internal/auth/credentials.go`; `docs/api.md`, "Wrong PINs" |
| Setting or clearing a person's PIN ends that person's open sessions | `storePinHash` calls `PinSessionEndForPerson` |
| Whether a person has a PIN is `people.pin_hash` being set, sent to every screen as `hasPin` | `internal/store/people.go` (`HasPin`); `internal/wire/people.go` |
| A parent signed in as themselves may set, change or remove anyone's PIN, role and sign-in name, the other parent's included, written to Admin's log by name; an admin token may not touch a parent who has a PIN; at least one parent can always sign in | `MayChangeCredentials` in `internal/auth/credentials.go` |
| Kid lock: a locked device answers 423 to every write that is not from a parent, unless the operation is marked `kit.EvenLocked()`. The web asks for a parent's PIN and sends the request again | `internal/httpapi/server.go`; `internal/kit/op.go` (`EvenLocked`, `WorksLocked`); `web/src/lib/api.ts`; `web/src/shared/board/LockHost.tsx` |
| The screen's idle seconds: the household's (default 90, 15 to 3600) or the device's own, sent as `idleSeconds`. `pinIdleSeconds` is sent too. Nothing in `web/src` reads either | `internal/store/migrations/00001_core.sql`; `internal/wire/session.go` |
| Whose a thing is: `kit.Actor`, `kit.ActFor`, `kit.OnlyOwner`, `kit.IsOwner` | `internal/kit/who.go` |
| Who sees a thing: `home.Thing`, `home.Visibles`, `kit.Sees`, `kit.SeesAs`, `Sight.Can`; rules kept by the platform and set in Admin under Visibility | `internal/home/visible.go`; `internal/kit/sight.go`; `internal/store/visibility.go`; `internal/httpapi/routes_visibility.go`; `docs/visibility.md` |
| "Which of you?" with faces | `WhoDialog`, `FacePicker`, `PinPad` in `web/src/shared/ds/people/` |
| A face in the dock is a `Link` to that person's page under the words "Tap your face" | `web/src/shared/ds/layout/Dock.tsx` |
| The only PIN prompts ask for a parent | `ParentGate.tsx`, `useAskParent.tsx`, `ParentOnly.tsx` in `web/src/shared/board/` |
| A parent says they are at the wall with the key at the top: a parent's PIN, and the screen is theirs, with every page and everything kept for the parents, until they tap it again or the PIN idles out. On a screen nobody is signed in at, what is for the parents is not drawn and nothing says there is more | `ParentButton.tsx`, drawn by `Screen.tsx`; `docs/visibility.md`, "A parent at the wall" |
| Who arranges a board is one rule on the server: a parent any board; a person their own page, `me.<id>`, signed in as themselves, unless a parent has locked it (`people.board_locked`; Admin, People, "Can arrange their own page"); nobody else. `GET /boards/{key}` answers `canArrange`, the Arrange button is drawn only when it is true and asks for no PIN, and the writes answer 403 to anyone else | `canArrange`, `mayArrange` in `internal/httpapi/routes_boards.go`; `web/src/shared/board/boardStore.ts`, `ArrangeButton.tsx`; `docs/visibility.md`, "Whose board it is" |
| A module's pages are things: each route in a manifest has a `Page` on the server, `GET /modules` sends a reader only the pages they may open, the dock and the router are built from that, and a page never gates itself. Goals has three: `goals.page` (`/goals/:personId?`), and under it `goals.page.year` (`/goals/year`) and `goals.page.reset` (`/goals/reset`), all open | `Module.Pages`, `PageThings`, `PagesFor` in `internal/modules/modules.go`; `RegistryProvider.tsx`, `useModuleSwitches.ts`; `docs/visibility.md`, "Pages" |
| Signing out | `useLeave` in `web/src/shared/board/useScreenLock.ts` |

What main lacks, and [08-shared-platform.md](08-shared-platform.md) adds: a face tap that means "this is me" (P3), a way in for a person with no PIN (P1), a helper that says who did a thing and who entered it (P2), a client idle timer (P4), the device rule for the no-PIN tap (P5), the hide-numbers eye (D3), the "More for parents" hint (D4), and a first visibility rule written in the transaction that creates a thing (S3).

## 2. Who is here

### 2.1 The rule

A screen has one person here, or nobody. **Tapping a face says "this is me" and does nothing else.** It never opens a page, on any screen. Being here is a real session on the server, so three things are one mechanism:

- what that person is sent (`kit.Sees`),
- whose name is written on what they log (`kit.Actor`, `kit.DoneBy`),
- when it ends (the session's own limits and the shell's idle timer).

Anyone can look without being here. A person is asked who they are only when they log or change something.

### 2.2 What a face tap does

| Who is here | Face tapped | On the wall (`deviceKind: wall`) | On any other device (`browser`) |
|---|---|---|---|
| Nobody, or a kid | A kid with no PIN | That kid is here at once: `POST /api/v1/session/face` (**new**, P1) | That kid's PIN pad; a kid with no PIN cannot be here on this device (P5) |
| Nobody, or a kid | A kid with a PIN | A PIN pad titled with the kid's name; here when `POST /session/pin` answers | The same |
| Anyone | A parent other than the one who is here | That parent's PIN pad, always | The same |
| A parent | A kid | The parent **acts for** that kid; nothing is sent (section 2.4) | The same |
| A parent | Their own face | Ends acting for a kid, if they were; otherwise nothing | The same |

Notes on the table:

- **The PIN says who it is.** `start-pin-session` takes no person. A pad titled "Alex" that is given Jo's PIN signs Jo in, and the mark goes on Jo's face. The shell reads who is here from the session answer, never from which face opened the pad.
- **A kid with no PIN who taps another such kid's face becomes that kid.** No PIN exists to stop it. Kid lock, or giving the kids PINs in Admin, is what stops it. This is already main's rule for the wall (`kit.ActFor`).
- **A parent always needs a PIN.** There is no one-tap way to be a parent, on any device, whether or not that parent has been given a PIN yet. A parent with no PIN cannot be here; setting one in Admin is the way forward.
- **Has a PIN is the one fact a face reads.** It is `hasPin` on each person from `GET /people`. Goals adds no flag, column or setting for it. When a parent gives Fi a PIN, Fi's face asks for it from the next read, and his open face session ends in the same write.

### 2.3 The face session (P1)

`POST /api/v1/session/face`, operation `start-face-session`, body `{ personId }`, `auth.CapWall`, `kit.EvenLocked()`, `kit.Quiet`. It calls **new** `auth.Service.StartFace(ctx, deviceID, personID)`, which opens a session through main's `openPinSessionTx`: the same `pin_sessions` row, the same `hd_pin` cookie, the same limits, one session per device. The principal is a PIN principal with the kid role, so `kit.Sees`, `kit.Actor`, `kit.ActFor` and the capability check read it unchanged. There is no new principal kind, no new capability and no migration.

It is refused, each with a sentence:

| Refused for | Sentence |
|---|---|
| A person who has a PIN | "Type your PIN." (409) |
| A parent, with or without a PIN | "A parent needs a PIN." (409) |
| A person who is not active | "That person is not here any more." (409) |
| A device whose kind is not `wall` (P5) | "On this screen you need a PIN." (409) |
| No enrolled device: a browser that is not enrolled, a proxy sign-in, a service token | "A face only works on an enrolled screen." (403), as `start-pin-session` answers its own |

**What a face session proves, and what it is trusted with.** A tap proves nothing about who tapped, and is not meant to: the wall is the family's shared screen. A face session is therefore trusted with exactly what the bare wall was already trusted with, narrowed to one person: reading what is for everyone and what names that kid, and logging that kid's own things. It is never offered to a person who has a PIN, never to a parent, and nothing that needs a parent accepts it. A visitor at an unlocked wall who taps Fi's face sees what a parent has shown to Fi, values included, and can tick Fi's things as Fi. They cannot see what is the parents', open Admin or arrange a board. "Shown to one kid" is tidiness, not secrecy, until that kid has a PIN. The day a parent sets one, the same rule becomes a real one with no other change.

### 2.4 A parent acting for a kid

A parent who is here taps a kid's face and acts for that kid, with no further PIN, until Done, the idle time, or a tap on the parent's own face.

- The server session stays the parent's. One device holds one session; starting the kid's would end the parent's and ask for the PIN again on the way back. Acting is the screen's own state (`useHere().actingFor`, **new**, P3), sent as the person on each write.
- The dock says so plainly: the kid's face is ringed, the parent's face keeps a small mark, and the dock reads "Alex for Fi".
- What the screen is sent meanwhile is what a parent is sent, which is everything.
- What is logged meanwhile is the kid's, entered by the parent (section 3).
- "My page" opens the kid's page.
- **A limit.** Inside the idle time, a kid who walks up after the parent has walked off and taps his own face is shown as "Alex for Fi", not as himself. What he ticks is still his, marked as entered by Alex, and what is the parents' alone is still on the screen. Done is how a parent leaves the wall.

### 2.5 A parent is never the other parent

Tapping the other parent's face always opens that parent's PIN pad. With the right PIN, main's one-session rule ends the first parent's session and the second is here.

The key at the top of the wall (`ParentButton`, on main) is a second way for a parent to be here and stays as it is: it takes any parent's PIN, and the session says which parent. A parent who came in by the key is here exactly as one who tapped their face: their face is ringed, Done is shown, and the key again or Done both sign them out (P3).

A parent can still **record an entry for the other parent** without being them: from the opened goal, on that parent's own track. The entry is for that parent and entered by the one who is here, and this is the one case where the screen says "entered by" on the row. On a shared or household track each parent logs as themselves, so the "Who did it?" list never offers the other parent there.

Both parents see everything. Goals has no goal that is private to one parent and does not call `kit.OnlyOwner`.

### 2.6 The dock: Pages, My page, Done

The dock's faces stop being links (P3). Beside them, where main writes "Tap your face":

| Button | Shown | Does |
|---|---|---|
| **Pages** | Always | Lists one link per person, to the place the screen gives its faces (`faces.href`): a person's day from most screens, a person's goals from the Goals pages. It changes nobody: opening Jo's page does not make anyone Jo, and nobody is asked for a PIN to look. A PIN decides only what is on the page |
| **My page** | Only while someone is here | Opens the page of whoever is here, or of the kid a parent is acting for |
| **Done** | Only while someone is here | Ends being here (section 2.9) |

The face of whoever is here is ringed on every page. The ring, the three buttons and the acting line are the shell's; no Goals page draws them.

### 2.7 When nobody is here: "Who is it?"

A control that needs a person goes through the shell's `useAskWho(purpose, { personIds, isParentNeeded })` (**new**, P3):

- If whoever is here is in the list, it runs at once.
- If nobody is here, it asks "Who is it?" with main's `WhoDialog`, showing the people who may log this thing and then the parents. Tapping a face there is the same act as tapping it in the dock, PIN included. That person is then here, the write goes through, and the next taps ask nothing.
- If somebody is here whose thing it is not, the control says whose it is ("This one is Wren's") and offers the same faces. Nothing is logged for the wrong person by a slip. A parent who is here is the exception for a kid's thing (section 3).
- If only a parent will do, it says so and offers the parents' faces.

The server does not know in advance who will tap, so each track's read carries the list of people who may log it as themselves and whether a parent is needed. The field names are fixed in [07-backend-and-api.md](07-backend-and-api.md). The screen matches the list against who is here; the server checks again on the write. The client never decides by role.

### 2.8 A PIN on anything that is not the wall (P5)

The one-tap face is the wall's alone. `StartFace` refuses a `browser` device, and on one the shell shows a PIN pad for every face.

| Device | A kid with no PIN | A kid with a PIN | A parent |
|---|---|---|---|
| Wall | One tap | PIN | PIN |
| Enrolled browser (a phone or laptop) | Cannot be here | PIN | PIN |
| Proxy sign-in (no device) | Is whoever the sign-in is linked to; no faces to tap | The same | The same; a parent for reading and managing, and for logging only when the sign-in is linked to a person |

A proxy sign-in with no linked person has no person to write down (`Principal.PersonID` is zero and `kit.Actor` answers false). It may look, and manage if it is in the parent group, but a log is refused with a sentence that says to link the sign-in in Admin.

**Open.** Whether a proxy sign-in must also type a PIN before a per-person write. Main cannot start a PIN session for a proxy caller, so requiring it means enrolling the phone as a `browser` device. The owner's wider idea, full sign-in on every device that is not the wall, is parked as a platform idea and not designed here. See [10-decisions.md](10-decisions.md).

### 2.9 How being here ends

| Trigger | What ends |
|---|---|
| **Done** | Being here, acting for a kid, and the session a face tap or a dock PIN opened |
| **The screen is idle** for its idle seconds (`session.idleSeconds`: 90 unless changed, 15 to 3600, per device or household) | The same as Done. `useIdle` (**new**, P4) is driven by pointer and key events |
| **Another face takes over**: a kid's face tapped where a kid was here, or a parent's PIN typed | The earlier session, by main's one-session rule |
| **A tap on the parent's own face** while acting for a kid | Acting only; the parent is still here |
| **The server's limits**: 5 minutes with no write, 30 minutes in all | The session, as the backstop for a screen whose timer never fired |
| **A PIN is set or cleared** for the person | That person's open sessions |

Rules that follow:

- The shell ends a session that a face tap opened, a kid's as well as a parent's, so whoever walks away is gone before the next person walks up.
- A parent who signed in another way (the key at the top of the wall, Admin behind `ParentOnly`, a parents' action on a tile) is shown as here for as long as that session lasts, because the server will write their name on anything logged and is sending that screen everything.
- Every read is asked again when a session starts or ends, as `useStartPin` does today. Everything the screen holds was fetched as someone else. This is also what takes the parents' things off the wall when a parent leaves.
- A page may ask for a longer stay with `stay="long"` on `Page` (**new**, P4), which keeps whoever is here for `pinIdleSeconds`. The weekly reset page (`/goals/reset`) uses it, because a family talking through a goal is not touching the glass.
- The Admin field for the idle seconds is part of P4 and saves through main's `PUT /settings`.

**Open.** The server ends a session after 5 minutes with no write, and a read does not count unless it carries `X-HD-Active: 1`. A person who reads for longer than that without logging loses the session while the shell still shows them as here. With the default 90 idle seconds this needs five minutes of touching without one write, which is rare at the wall and likely on a `stay="long"` page. Recommendation: the shell sends the header on reads while `useIdle` has seen input, and treats a session answer with nobody signed in as Done. This is a platform decision for P4.

### 2.10 Kid lock wins

Kid lock is the platform's and runs in the middleware before any Goals rule. On a locked device every write that is not from a parent answers 423, whoever is here.

- A face can still be tapped on a locked screen: `start-face-session` is `kit.EvenLocked()`, as signing in by PIN and signing out are.
- A log from a kid's session then answers 423. `lib/api.ts` asks for a parent's PIN and sends the same request again as the parent, with the kid as the person, and signs the parent out afterwards. The entry is the kid's, entered by the parent.
- The parent's PIN ended the kid's session, since a device holds one. The shell starts the kid's face session again when the parent's is gone. For a kid with a PIN it cannot; that kid is simply no longer here.
- Goals handles none of this. A Goals handler never sees a 423 and never marks an operation `EvenLocked`.

### 2.11 Wrong PINs

The platform's rule (`docs/api.md`, "Wrong PINs"): 5 wrong PINs in any 15 minutes, or 20 in any day, lock that device's pad for everyone, parents included. The count is per device, not per person. A child guessing can lock the wall's pad. A parent unlocks it from another device in Admin, or setting any PIN clears it. Goals reads nothing about it.

## 3. Whose name goes on an entry

Every hand entry is somebody's act. Two people are recorded: who it is **for** and who **entered** it. The columns are in [02-model.md](02-model.md); the helper is `kit.DoneBy(ctx, people, personID)` (**new**, P2), which a Goals write calls before its own rule.

| The request comes from | `kit.DoneBy` answers |
|---|---|
| A signed-in kid, by face tap or PIN | The kid, whoever the request names; entered by the kid |
| A signed-in parent naming nobody | The parent; entered by the parent |
| A signed-in parent naming a person | That person; entered by the parent. This one case covers acting for a kid, a tap on a kid's own row, and recording for the other parent. The server cannot tell them apart and need not |
| A screen with nobody signed in | Refused: "Tap your face first." |
| A service token | Refused: there is no person to write down |

The person is a field of the write. No header says who is here.

Main's `kit.ActFor` lets the bare wall act for anyone, and it stays as it is for the modules that use it. Goals is stricter in two ways: somebody has to be named, and a kid is named only on what is theirs.

After `DoneBy`, Goals applies its own rule (**new**, `internal/goals`, a function that returns `home.ErrForbidden`, as `docs/building-a-module.md` prescribes). The goal must first be one the caller may see, or the answer is 404.

| Track | Who may log it as themselves | Who it is for | Who entered it |
|---|---|---|---|
| One person's own track | That person | That person | Whoever is signed in |
| A shared track (several equal owners) | Any owner | The owner who logged | Whoever is signed in |
| A household track | Anyone who is here | **The household**, never the person who tapped | Whoever is signed in; kept for the record only, and never shown as credit |
| A track of a goal whose offer forbids hand entries (`GoalHandNone`, [04-plugin-seam.md](04-plugin-seam.md)) | Nobody; the tile shows the offer's "Open in ..." link | | |

A parent may log any track they can see, for themselves or for a kid they name. A parent names the other parent only on that parent's own track. Owners of a shared goal are equal; there is no first owner.

**Changing and removing an entry.** Any hand entry can be edited or removed at any time by the person it is for, by whoever entered it, or by a parent. Every edit is recorded ([02-model.md](02-model.md)). An entry that came from a module (origin `source`) is never changed by hand; it is corrected where it came from. A household entry has no person it is for, so it is whoever entered it or a parent. That last sentence is this document's reading of the rule and is listed in [10-decisions.md](10-decisions.md).

**Managing.** Creating, changing, moving, putting away and repeating a goal or a container, changing a goal's source, skipping a window ("Skip this week") and setting time away are a parent's: `auth.CapParent` on the route. A parent skips or sets time away for themselves, for a kid or for everyone; a kid asks a parent. Any past, running or coming window can be skipped, and each skip and each time away is kept with who made it, when and an optional reason, and can be undone by a parent ([02-model.md](02-model.md), section 10). Arranging a board is not Goals' to decide: it is the platform's `canArrange`, and because no Goals board is a person's own page (`me.<id>`), it comes to the same thing, a parent. Letting a kid change their own goal needs a permission layer (grants), which is sketched in [../build/phase-09-later.md](../build/phase-09-later.md) and not built.

## 4. Who sees what

### 4.1 The platform's rule, unchanged

From `docs/visibility.md` and `internal/kit/sight.go`:

- **The parents see everything.** A parent signed in by PIN or proxy, or a service token with the admin scope.
- **A kid who has signed in** sees what is for everyone and what names them. A kid here by a face tap is a signed-in kid.
- **The wall with nobody here, and any other token,** sees only what is for everyone.

A rule is one of three audiences kept under a thing's id: `everyone`, `people` (the kids named) or `parents`. The nearest rule above a thing decides. With no rule anywhere above it, the thing's own `Open` does.

### 4.2 Goals' things

The goals service implements `home.Visibles` (**new** for Goals; the interface exists). `Things` lists, each after the thing it is in:

| Thing | ID | `Parent` | `Open` |
|---|---|---|---|
| All of Goals | `goals.everything` | none | true |
| A container, put away or not | `goals.container.<id>` | The container it is in, or `goals.everything` | true |
| A goal, put away or not | `goals.goal.<id>`, where the id is the one that stays the same when the goal is done again ([02-model.md](02-model.md)) | Its container | **true, for every goal** |

Goals' pages are things too, but not ones the goals service lists: the platform lists them from `Module.Pages` in `internal/modules/modules.go` and shows them first in Admin, Visibility.

| Thing | ID | `Parent` | `Open` |
|---|---|---|---|
| The Goals page (the main page and a person's) | `goals.page` | none | true |
| "Our year", "Sunday reset" (on main) | `goals.page.year`, `goals.page.reset` | `goals.page` | true |
| A container's page, "Put away" (**new** routes, [05](05-widgets-and-boards.md)) | `goals.page.container`, `goals.page.put-away` | `goals.page` | true |

- **A page and what it shows are separate things**, as `docs/visibility.md` says of Money. Hiding the Goals page from a kid takes Goals out of their dock and makes its addresses "Page not found"; it does not hide a goal they may see, which a tile on their own page still draws. Opening the page shows a reader only the containers and goals they may see. No Goals page checks who may open it, and Goals draws no PIN gate in front of anything: a parent at the wall taps the key at the top or their face.
- **There is no rule by type.** Every goal is treated the same, a goal that reads the budget included. Nothing in Goals branches on a type key, a module or a money unit to decide who sees a goal. The person making the goal decides.
- **The container tree is the tree of things.** A rule on a container covers every container and goal inside it that has none of its own. A rule on one goal wins over it. The chain handed to `Sight.Can` is the goal, then each container up, then `goals.everything`.
- **Ids are steady.** A goal that is done again or moved keeps its thing id, so its rule stays with it. Put-away goals and containers stay listed, so bringing one back shows it to whoever saw it before. Both id forms fit the platform's pattern `^[a-z0-9][a-zA-Z0-9._:-]{0,119}$`.
- **A container can be the parents' alone.** Its name and note are then left out for everyone else.
- **A goal seen inside a container that is not.** The nearest rule decides, so a parent can show one goal from a container the kids do not see. The goal is listed under the nearest container above it that the reader may see, or at the top, and the path sent with it stops there. No name the reader was not shown is sent.
- **A goal from a module's offer** is seen by the goal's own chain and nothing else. The module's thing for what was picked is not consulted ([04-plugin-seam.md](04-plugin-seam.md), section 8).

Goals never reads `visibility_rules`. Every read asks `kit.Sees` once and uses the `Sight` it returns. A list leaves out what `Can` refuses. One goal or one container asked for by id that the reader may not see answers `store.ErrNotFound` (404).

### 4.3 "Who sees it" on the form

The form for a new goal or a new container has one field, "Who sees it":

| Choice | What is written |
|---|---|
| "The same as <container>" (the default) | No rule. The form says in words who that is |
| "Everyone" | A rule with audience `everyone` |
| "Parents only" | A rule with audience `parents` |
| Some of the kids, picked by face | A rule with audience `people` and those kids |

- **The form starts from the container.** A goal inherits unless its maker says otherwise.
- **A module's offer may prefill.** An offer with `Audience: GoalAudienceParents` makes the field start on "Parents only" ([04-plugin-seam.md](04-plugin-seam.md)). For an unlocked offer it is a starting answer, never a rule: the person making the goal can change it before saving, and nothing checks it afterwards. When they widen it, the form says once what that means: "Everyone who sees this goal sees its amounts."
- **An offer that reads real amounts locks it.** Money's two offers set `Goal: OutputGoalLocked`: the field shows "Parents only" with no way to change it, `create-goal` refuses anything else, and no later write may widen the goal or its container. Requirements FIN-2 and FIN-3 and [the Money README](../../money/README.md) send real amounts to nobody but a parent ([10-decisions.md](10-decisions.md), R12.6; [phase 8](../build/phase-08-money-plugin.md), section 4.2).
- **The rule is written in the transaction that makes the thing**, through `kit.Show(ctx, tx, thing, audience, personIDs)` (**new**, S3), so a goal the parents want to themselves is never on the wall for the moment between two requests. `kit.Show` writes and does not read.
- **Afterwards**, who sees it is changed where every module's is: Admin, Visibility (`put-visibility`). A goal's settings say in words who sees it and link there. They hold no switch.

### 4.4 Whoever sees a thing sees its values

A reader either may see a goal, with its target, its entries and its amounts, or is not sent the goal at all. There is no second rule that sends a percent in place of an amount, no "unlocked for amounts" state, and no read that takes a switch for values.

A parent who types their PIN at the wall is sent everything, at once, with nothing further to open. It stays on that screen until Done or the idle time. The hide-numbers eye (section 5) is for that moment.

Consequences for what Goals computes:

| Where | Rule |
|---|---|
| A container's roll-up | Counts only the tracks of goals this reader may see. A kid sees the container as if a hidden goal were not there. A container holding only hidden goals reads as an empty one. A roll-up never adds amounts across goals, so it holds none |
| A list of entries across goals | Entries of a goal the reader may not see are not in the list. The rest are whole |
| Numbers Goals publishes for other tiles (`metrics`, a `MetricSource` over Goals' own endpoint; B6) | Fetched as the reader, so the server has already left out what they may not see. Nothing in the browser holds a number back: a tile linked to a goal its reader is not sent shows what was typed in |
| A module's own tile on a goal's board | Keeps that module's rules. Putting `money.budget` on a goal's board shows it to nobody new |

What never carries a value, because none of these is a reader who was shown the goal: the server's log, the platform's log in Admin, an event and so a webhook, a notice, an error message, and the words of a to-do. `quantity.Quantity` has no `String` and logs as `[amount]` for this reason ([03-scoring.md](03-scoring.md)).

### 4.5 Moving a thing to a wider place warns

A rule set on the goal itself moves with it. A rule the goal only inherited does not: a goal moved out of a container the parents keep to themselves, into one everyone sees, is seen by everyone from the next read. The same holds for a container moved under another.

The server says so before it happens. A move that would show the bare wall something it does not see before the move answers 409 with a sentence ("Moving this shows it to everyone. Move it anyway?") unless the request carries an acceptance flag (name fixed in [07-backend-and-api.md](07-backend-and-api.md)). The check asks the platform's rule twice, with `kit.SeesAs` for a viewer with nobody signed in, on the old chain and the new. It reads no rule itself. A move that hides something asks nothing.

**Not covered, by this document's call.** A move that widens only from "the parents" to "one named kid" does not warn, because the check compares what the bare wall sees. Listed in [10-decisions.md](10-decisions.md).

## 5. The hide-numbers eye (D3)

An eye button sits at the top of every wall screen, in the shell's tools beside `SchemeToggle` and `LockButton`.

| Gesture | Effect | Ends |
|---|---|---|
| Tap | Shows or hides every figure on this screen | On the next tap, or when the session ends |
| Long press | **Holds** this screen hidden | Only on another long press. It survives sign-out and a reload |

- While hidden, every `Figure` (**new**, `web/src/shared/ds/base/`) draws a mark of the same width in place of its digits, and a drawing keeps its shape with no numbers on it. Every Goals widget draws amounts and counts through `Figure` and is tested in its hidden form ([05-widgets-and-boards.md](05-widgets-and-boards.md)).
- **It is screen-only and not a protection.** Nothing is sent, nothing is fetched differently, nothing is dropped from the cache. The numbers are in the browser. The control's hint says "Hides the numbers on this screen. They are still here." What protects a thing is who may see it (section 4).
- **It is for visitors in the room**, and for a wall a family wants to keep quiet about figures whoever is here.
- "Per screen" means per device. The hold is kept in the browser with `remember` from `web/src/lib/remembered.ts`; there is no migration.

**Open, carried from [08-shared-platform.md](08-shared-platform.md).** The eye is shown to everyone, since every reader has figures on screen. Releasing a hold asks for a parent's PIN through `useAskParent`. Both are that document's calls and await the owner.

## 6. "More for parents · PIN" (D4)

When a list or a board left something out for a reader who is not a parent, the screen shows one quiet line, or a tile-sized form of it: **"More for parents · PIN"**. Tapping it asks for a parent's PIN, and the screen is read again as that parent: the same act, through the same `useAskParent`, as the key at the top of the wall.

**Settled in P3.2: the line stays and `docs/visibility.md` is amended** (one bit, no count, no names, no blur). It disagreed with main on purpose: since `2a4d11b`, `docs/visibility.md` says of the wall with nobody signed in that "nothing says there is more", and the key at the top is how a parent says they are there. The owner confirmed this hint in round 11, before main wrote that sentence. [08](08-shared-platform.md) D4 and [10-decisions.md](10-decisions.md) carried the question: keep the line and amend `docs/visibility.md`, or let the key be enough and drop D4. The owner's rule: whoever can see a thing sees its values; at most a quiet "More for parents · PIN" line.

What it carries:

- **One bit:** there is more. `Sight` records whether any `Can` call in the request answered no; `sight.Kept()` (**new**) reports it, and the Goals list answer copies it to one boolean (`isMoreForParents`).
- **No count.** Not "3 more".
- **No names.**
- **No blur and no placeholder.** Nothing about the hidden things is sent.

Why it is built this way:

1. **A blurred goal would have to be sent.** Blurring is the screen hiding what the server sent, which `docs/visibility.md` forbids: "A screen never hides anything for itself." Data in the browser is readable by anyone at the browser.
2. **A count gives the hidden things a shape.** "2 more" beside a container named Money says more than the family chose to say. One bit says only that a parent's PIN would change this screen.
3. **Without any hint, a hidden goal is forgotten.** A parent at the bare wall sees a list that looks complete. The line is the reminder that it is not.
4. **It is the platform's, not Goals'.** Calendar feeds and Money hide things from the wall the same way and can use the same part.

Where it appears and where it does not:

| Case | Hint |
|---|---|
| A parent is here | Never: `Kept` is false for a parent whatever is asked |
| Every `Can` answered yes | Absent |
| A list or board read where something was left out | Shown once for that list or board |
| One thing asked for by id that the reader may not see | No hint. The answer is 404 and the page says it is not there |

`docs/visibility.md` says a reader "learns nothing about what they were not shown". This sends one bit, so that doc is amended in the change that adds `Kept`. The owner confirmed the hint.

**Open.** The bit cannot tell "the parents' alone" from "shown to another kid". At the bare wall, a goal shown only to Fi also raises "More for parents · PIN", although Fi's face would reveal it. The words are still true, since a parent's PIN shows everything. Recommendation: accept it; a second bit would say something about whom a hidden thing names.

## 7. Who can do what

Columns: **Bare** is a screen with nobody here. **Kid, tap** is a kid with no PIN, here by a face tap on the wall. **Kid, PIN** is a kid with a PIN, on the wall or an enrolled browser. **Parent** is a parent here by PIN, or a proxy sign-in in the parent group linked to a person. **Parent for kid** is a parent acting for a kid; the session is the parent's. **Token** is a service token; where the scope matters it is named.

| Action | Bare | Kid, tap | Kid, PIN | Parent | Parent for kid | Token |
|---|---|---|---|---|---|---|
| See what is for everyone | Yes | Yes | Yes | Yes | Yes | Yes |
| See what names this kid | No | Yes | Yes | Yes | Yes | Admin scope only |
| See what is the parents' alone | No | No | No | Yes | Yes | Admin scope only |
| See the values of anything seen | Yes | Yes | Yes | Yes | Yes | Yes |
| Shown "More for parents · PIN" when something was left out | Yes | Yes | Yes | Never | Never | The flag is in the answer; false for admin scope |
| Log on their own track | Asked "Who is it?" first | Yes | Yes | Yes | For the kid, entered by the parent | No |
| Log on a sibling's track | No | No (403); but can tap the sibling's face and be them | No (403) | n/a | n/a | No |
| Log on a shared track they own | Asked first | Yes | Yes | Yes | For the kid, if the kid is an owner | No |
| Log on a household track | Asked first | Yes; credits the household | Yes; credits the household | Yes; credits the household | Yes; credits the household, entered by the parent | No |
| Log for a kid | No | No | No | Yes, any track of the kid's that the parent sees | Yes, that is what acting is | No |
| Record for the other parent | No | No | No | Only on that parent's own track, shown as "entered by" | n/a | No |
| Edit or remove a hand entry | Asked first | If it is for them or they entered it | The same | Any hand entry | Any hand entry | No |
| Change an entry that came from a module | No | No | No | No | No | No |
| Create, change, move, put away or repeat a goal or container | No | No | No | Yes | Yes (the session is the parent's) | Admin scope |
| Choose who sees a thing | No | No | No | Yes | Yes | Admin scope |
| Skip a window of a goal ("Skip this week"), for themselves, a kid or everyone on the goal; undo a skip | No | No | No | Yes | Yes | Admin scope |
| Set time away for themselves, a kid or the whole household; undo it | No | No | No | Yes | Yes | Admin scope |
| See a goal's skips and who is away (who and which days) | Yes, for goals they see | Yes | Yes | Yes | Yes | Yes |
| See the reason typed on a skip or time away | No | No | No | Yes | Yes | Admin scope |
| Arrange a Goals board; see its "Add a widget" square (the platform's `canArrange`: every Goals board is the family's) | No | No | No | Yes | Yes | n/a |
| Arrange their own page, `me.<id>`, and put Goals tiles on it | No | Yes, unless a parent locked it | Yes, unless a parent locked it | Yes | Yes | n/a |
| Tap the eye; long-press to hold | Yes | Yes | Yes | Yes | Yes | n/a |
| Release a held eye | Parent's PIN | Parent's PIN | Parent's PIN | Yes | Yes | n/a |
| Any change on a kid-locked screen | 423, then a parent's PIN | 423, then a parent's PIN | 423, then a parent's PIN | Yes | Yes | Not a device; unaffected |

Notes:

- "No" for a token on logging is `kit.DoneBy` refusing a caller with no person. A token reads at any scope, and reads as a parent only at the admin scope.
- A proxy sign-in with no linked person reads and, in the parent group, manages; it cannot log (section 2.8).
- The server cannot tell "Parent" from "Parent for kid". The difference is the person named on a write and what the dock says.
- A kid with no PIN on a device that is not the wall has no column: they cannot be here there.

## 8. What Goals adds, and what it must not

Goals adds:

- `Things` on its service (`home.Visibles`), and a `kit.Sees` call in every read.
- A call to `kit.DoneBy` and one rule function for logging, one for changing an entry.
- `kit.Show` in the create transactions.
- The move check with `kit.SeesAs`.
- The per-track list of who may log, and the list flag for the hint.
- Log controls that go through `useAskWho`, and amounts drawn through `Figure`.

Goals must not:

| Must not | Because |
|---|---|
| Gate a page, or decide who may arrange a board | Who may open a Goals page is the server's answer (`pages` on `GET /modules`); who may arrange is the server's answer (`canArrange` on `GET /boards/{key}`). Goals draws both and asks for no PIN of its own |
| Read or write `visibility_rules`, or keep a "parents only" column or switch | The rule is the platform's; `docs/visibility.md` loses its line "Goals keep their own parents-only switch" |
| Decide who sees a goal from its type, its module or its unit | There is no rule by type |
| Hide on the screen something the server sent, blur included | A screen never hides what the server sent; the eye is the one screen-only switch and it protects nothing |
| Send a count or a name of what was left out | The hint is one bit |
| Read whether a person has a PIN, or handle a 423 | Settled when the session starts; kid lock is the platform's |
| Decide on the client by role | The server sends what may be done; the server checks again |
| Take who is here from a header or from client state alone | The person is a field of the write and is read through `kit.DoneBy` |
| Put a value in a log, an event, a notice, an error or a to-do's words | None of those is a reader who was shown the goal |
| Draw the ring, the dock buttons, the PIN pad or the eye | They are the shell's |

## 9. Tests

Platform tests for P1 to P5, D3, D4 and S3 are listed with each part in [08-shared-platform.md](08-shared-platform.md). The Goals tests this document requires, on `moduletest.New(t)`:

| Test | Holds |
|---|---|
| `TestAGoalIsSeenByWhoItIsFor` (**new**, the test `docs/visibility.md` prescribes) | A goal is shown to Fi alone; a container is the parents' alone with one goal inside shown to everyone; a goal that reads the budget is made on "Parents only", and widening it, at create or later, is refused (R12.6). Every read, both seams (to-dos, dates), the published events and the published numbers are read as the bare wall, as Fi by a face tap, as Wren, as a parent, and as a token at each scope. Fi and the parents get his goal and nobody else does. The goal inside the hidden container is listed at the top with no path. A hidden thing asked for by id is 404. No count and no name of what was left out is in any answer; the flag is true exactly where something was left out. A parent who sees the budget goal gets its amounts whole |
| `TestWhoMayLogAGoal` (**new**) | Log, edit and remove as the bare wall (refused with "Tap your face first." whoever is named), as a kid by face tap, a kid by PIN, a parent as themselves, a parent naming a kid, a parent naming the other parent, a proxy parent with no linked person, and a token at each scope; against the kid's own track, a sibling's, a shared track the kid owns and one they do not, a household track, a goal the kid may not see (404) and a goal whose offer forbids hand entries. Only the allowed ones write. Each entry has the right person it is for and the signed-in person as who entered it; a household entry is for nobody. Giving a kid a PIN refuses their face session. The same calls on a kid-locked device answer 423 for everyone but a parent |
| `TestMovingToAWiderPlaceWarns` (**new**) | A move that would show the bare wall more answers 409 without the flag and succeeds with it; a move that hides, or changes nothing, asks nothing |
| `TestNoAmountInALogOrAnEvent` (**new**) | Sentinel values in targets, entries and notes never appear in the server log, `GET /logs`, a published event or a notice, across every write, a refused write and each job |
| Web, `renderModule` | Each log control runs at once for whoever is here, asks "Who is it?" when nobody is, and names the owner when it is someone else's; a parent acting for Fi sends Fi; every widget has a hidden-numbers form; the hint is absent for a parent and when the flag is false |

`TestEveryOperationHasACapability` and `TestEveryOperationEnforcesItsCapability` (`internal/httpapi/auth_test.go`) pass unchanged.

## 10. Repo docs this changes

| Doc | Change | With |
|---|---|---|
| `docs/visibility.md` | A kid "who has signed in" includes one whose face was tapped, and what that does and does not prove; that such a kid arranges their own page at the wall; a parent's own face beside the key at the top; remove "A kid arranging at the wall" and "A child at the wall" from what it does not do yet; the one bit of the hint, and its sentence "nothing says there is more" (if D4 stays); `kit.Show`; Goals in the table of what is under the rule; remove "Goals keep their own parents-only switch" | P1, P3, D4, S3, and the Goals read API |
| `docs/modules.md` | What a face does; Pages, My page, Done | P3 |
| `docs/api.md` | `start-face-session` | P1 |
| `docs/testing.md` | How a test says who is here | P3 |
| `README.md` and `docs/plan.md`, where they say wrong PINs are counted per person or that a wall session lasts 90 seconds on the server | Corrected to the code | P1 |

## 11. Open points

Each is recorded in [10-decisions.md](10-decisions.md).

| # | Point | Recommendation |
|---|---|---|
| 1 | Must a proxy sign-in type a PIN before a per-person write, given "a PIN on anything that is not the wall"? | Leave as main has it until the owner decides the wider "full sign-in off the wall" idea |
| 2 | A kid with no PIN cannot be here on a phone | Accept; giving the kid a PIN is the way in |
| 3 | Who sees the eye, and who may release a hold | Everyone sees it; a parent's PIN releases a hold |
| 4 | The hint cannot tell "parents only" from "shown to another kid" | Accept |
| 5 | A read does not keep a session alive, so a long read ends it on the server before the shell knows | The shell sends `X-HD-Active: 1` on reads while there is input |
| 6 | Who may edit or remove a household entry | Whoever entered it, or a parent |
| 7 | The move warning compares only what the bare wall sees | Accept; a move from "parents" to "one named kid" does not warn |
| 8 | A parent acting for a kid still has every parent control on screen, and a kid who walks up inside the idle time inherits them | Accept; Done is how a parent leaves. Kid lock covers a wall left alone |
| 9 | Settled in round 12: skipping a window and time away are a parent's, for themselves, a kid or everyone | Built so |
| 11 | "More for parents · PIN" against main's "nothing says there is more" (section 6) | Settled in P3.2: the line stays and `docs/visibility.md` is amended |
| 12 | A person cannot arrange their own Goals page: `goals.person.<id>` is a family board to the platform | Accept; changing it is a change to `canArrange` in `internal/httpapi/routes_boards.go`, a platform step that is not planned |
| 10 | Once kids have PINs, letting a kid change their own goal needs grants | Phase 9, not scheduled |
