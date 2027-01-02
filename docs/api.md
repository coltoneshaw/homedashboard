# The API scheme

How the JSON API is shaped, and how to add to it. The machine-readable half is `api/openapi.json`, which is written from the routes and held current by a test; this is the half that says why and how.

**The list of routes is `api/openapi.json`, and `web/src/lib/routes.ts` is the same list as typed keys. This file is the scheme, not the list.** The routes it names are worked examples, and a module's own section names the ones it explains. To read the list: run `make openapi` to rewrite both from the code, then find an operation by its `operationId` (`list-people`, `get-board`), by its tag (the module's name: `Calendar`, `Chores`, `Boards`) or by its path. Each operation carries its summary, its inputs and the answers it can give. The boards endpoints (`internal/httpapi/routes_boards.go`) are the worked example throughout.

## 1. Where things live

| What | Where |
|---|---|
| Tables | `internal/store/migrations/0000N_name.sql`, Up and a Down that runs |
| SQL and stored types | a module's in `internal/<module>/queries.go`, the platform's in `internal/store/<area>.go`; both run only through the store's helpers |
| Request and response bodies | `internal/wire/<area>.go` |
| A module's routes and handlers | in the module's own package (`internal/<feature>/`), as a `Routes(api huma.API)` method on its service |
| The platform's routes | `internal/httpapi/routes_<area>.go`, listed in `areas()` in `routes.go` |
| The parts every route is built from | `internal/kit`: `kit.Op`, `kit.Status`, `kit.Describe`, `kit.OwnedBy`, `kit.Fail` |
| What a handler reads and writes with | `internal/kit`: `kit.IDPath`, `kit.DayRange` (`from`, `to`) and `kit.ForPerson` (`personId`) as inputs; `kit.ParseDate`, `kit.Date`, `kit.DatePtr`, `kit.Ptr` |
| How a table and a query are written | `docs/sql.md` |
| What a service asks the platform for | `internal/kit`: `kit.Raise` and `kit.Clear` (notices), `kit.Record` (the log), `kit.Settings` (the module's settings) |
| A whole module's service to copy | `internal/example`, walked through in `docs/building-a-module.md` |
| The list of modules | `internal/modules` |
| Generated TypeScript | `web/src/lib/wire.ts` (`make types`) |
| The OpenAPI document | `api/openapi.json` (`make openapi`) |

An area's types are its own. A handler turns store types into wire types; a store type never goes on the wire, and a wire type never goes into SQL.

## 2. URLs and operations

- Everything is under `/api/v1`. Paths are plural nouns in lower case: `/people`, `/people/{id}`, `/boards/{key}`.
- Something that belongs to one thing nests one level: `/people/{id}/pin`. No deeper.
- An action that is not a plain write is a noun under the thing: `/todos/{source}/{id}/done`.
- The operation id is `verb-noun` in kebab case, and reads as the generated client's function name: `list-people`, `create-person`, `update-person`, `delete-person`, `get-board`, `put-board`.
- Every operation is built with `kit.Op(id, method, path, summary, tag, capability, ...)`. There is no other way to register one, so none exists without a summary, a tag and a capability. The tag is the area's name and groups it in the document.

| Verb | Means | Answers |
|---|---|---|
| `GET` | read; never changes anything | 200 |
| `POST` | make a new thing; the server names it | 201 and the thing |
| `PUT` | replace the thing at this address, whole | 200 and the thing |
| `DELETE` | remove it | 204 |

There is almost no `PATCH`. A change sends the whole input again, so the server never guesses which fields were meant: a date or note left out is cleared. The two exceptions are `PATCH /goals/{id}` and `PATCH /tasks/{id}`, which change only the fields they send.

### Framing

Every response carries `X-Frame-Options: DENY` and `frame-ancestors 'none'`: no page, ours included, may put the wall in a frame. The one exception is the theme preview. A request whose cleaned path starts with `/preview/` answers the app's page with `SAMEORIGIN` and `frame-ancestors 'self'`, so the wall may frame it and another origin still may not. Anything a frame reads from that address (`?trial=`, `?scheme=`) is read by the browser only; the server ignores it. Do not serve anything else under `/preview/`.

## 3. Who may call

Each operation names one capability:

| Capability | Who |
|---|---|
| `auth.CapPublic` | anyone |
| `auth.CapWall` | an enrolled device, a signed-in person, or a service token (a write needs its write scope) |
| `auth.CapParent` | a parent's PIN, a parent signed in through the proxy, or a service token with the admin scope |
| `auth.CapHomeAssistant` | the Home Assistant link token alone (scope `homeassistant`) |

**The Home Assistant link token** (`docs/house-link.md` section 19) reaches only the operations on `homeAssistantRoutes` (`internal/httpapi/houselinkgate.go`), by exact method and path: `GET /house/link` and `GET /house/link/facts`. Every other operation, a public one included, answers it 403 "This is not for a Home Assistant token.", and `CapWall` and `CapParent` never admit it. A parent reads it with `GET /house/link/token` (when it was made, by whom, when last used; never the token), makes it with `POST /house/link/token` (a PIN every time; the token is in the answer once and only its hash is kept; a new one revokes the old) and revokes it with `DELETE /house/link/token`. Both writes tell `token.revoked` on `tokens`, and both go in Admin's log without the token or its hash. `POST /tokens` refuses the scope, and `GET /tokens` and `DELETE /tokens/{id}` do not see it. `GET /house/link/status` (a parent) is Admin's look at the link: the token, linked or not, connected since or down since, the caller address, both versions, how many things it sent and the last refusal (`code` one of `already_linked`, `version`, `too_big`, `too_fast`, `not_protocol`, `revoked`, with its sentence). Every field is always sent, null when it does not apply. The link's side comes from the service holding it (`home.LinkReporter`), in memory on the copy that holds the link, and the address is never stored.

**A proxy sign-in on an enrolled screen.** A wall's browser behind the sign-in proxy sends both the proxy's headers and the screen's cookies. The proxy says who (the person and role, as above), and the screen's device rides along: its kid lock and away mode hold for the proxy's person as for anyone at that screen, and its PIN session is not read. A proxy kid or a proxy user linked to nobody is answered 423 on a locked screen, and a parent is not stopped by kid lock, as with a PIN. A PIN or face sign-in and locking the screen stay refused under the proxy, as with no screen.

Reading what the wall shows is `CapWall`. Changing how the household is set up is `CapParent`. Something a child does at the wall (ticking a chore) is `CapWall`.

A PIN is how a person says who they are at an enrolled screen, and it is all they say: `POST /api/v1/session/pin` takes `{ "pin": "1234", "personId": 3 }`. With `personId` (a face's pad sends it) only that person's PIN opens it: anyone else's PIN, a parent's included, is a wrong guess, and a person with no PIN is a 409. Without `personId` (the parent key) the PIN says who it is and signs in whoever it belongs to, so no two people may have the same PIN (setting one that is taken is a 409). Wrong PINs are counted for the screen, not for a person (see "Wrong PINs" below). `parentOnly` refuses a right PIN that is not a parent's without signing anyone in; it is what every "a parent's PIN" prompt sends.

### Wrong PINs

Each wrong PIN on a screen is kept as a row of its own (`pin_misses`), not as a count that a right PIN sets back to zero. A screen takes a PIN only while both windows have room:

| Window | Wrong PINs | Emptied by |
|---|---|---|
| any 15 minutes | 5 | time, or a parent's right PIN |
| any 24 hours | 20 | time, a parent's unlock, or any PIN being set |

- A kid's right PIN empties nothing, so knowing one PIN buys no guesses at another. A parent's right PIN empties the 15 minutes only, so a parent's own typos do not hold them up.
- Every check of a PIN on a screen counts here: `POST /session/pin` (plain, with `parentOnly`, with `personId`), the `X-Parent-Pin` header, and the kid lock's question, which is the header. The setup code, claim codes and "that PIN is taken" when setting a PIN keep counts of their own.
- A guess of any length (1 to 64 digits) is hashed, counted and answered the same, those too short or too long to be anyone's PIN included, so no answer says how long a PIN is. Only setting a PIN asks for 4 to 8 digits.
- A person whose PIN matched but who was made inactive, or given a new PIN, before the result was recorded is a wrong PIN: the same answer and the same row.
- Full: 429 with Retry-After until the first try opens, and the PIN is not looked at. The sentence is the same whatever PIN was sent, with the time in the household's zone: "Too many wrong PINs. Try again after 6:40 PM." for the 15 minutes, and "Too many wrong PINs on this screen. Try again after 6:40 PM, or unlock it from Admin on another device." for the day (with the day, "after 6:40 PM on Thu, Dec 24", when it is not today). The wrong PIN that fills a window is a 401 with the same sentence.
- Guesses in flight count against the room before they are hashed (the hash runs with no row locked), so parallel guesses cannot pass either cap.
- When a screen fills its day, Admin's log gets one warning, once a day for that screen: "Living room wall: 20 wrong PINs in a day". It never names a PIN or a person.
- `GET /devices` gives a locked screen `pinLockedUntil`. A parent on another device opens it with `POST /devices/{id}/pin-unlock`, which forgets its wrong PINs in both windows and is written into Admin's log. The locked screen cannot unlock itself by PIN: the header there is answered 429 like any other PIN. A parent already signed in on it some other way can.
- A household with one screen and no other device waits out the window, or a parent runs `homedashboard pin reset <name>` on the host: setting any PIN forgets every screen's wrong PINs.
- At 20 a day, a 4-digit PIN with two parents takes about 170 days on average from one screen. A family's typos (about 3 a day for 60 sign-ins) stay far below 20. There is no household-wide cap: one kid could then lock PIN sign-in on every screen.

A kid with no PIN says who they are at the wall by tapping their face: `POST /api/v1/session/face` takes `{ "personId": 3 }` and opens the same session a PIN opens (the same `hd_pin` cookie, the same limits, one person per screen), so everything that reads a signed-in kid reads it unchanged. It is the wall's alone, and only for a kid with no PIN. Everyone else is refused with a sentence, each a 409: a person who is not active ("That person is not here any more."), a screen that is not the wall ("On this screen you need a PIN."), a parent, with or without a PIN ("A parent needs a PIN."), and anyone who has a PIN ("Type your PIN."). A caller with no screen under it, a proxy sign-in or a service token, is answered 403 ("A face only works on an enrolled screen."). Giving a kid a PIN ends their open sessions, a face's included, and from then on their face asks for it. A tap proves nothing about who tapped: it is trusted with what the bare wall already was, narrowed to one kid, and kid lock or a PIN is what closes that.

A browser that is not enrolled can set itself up with the setup code the server prints (README, "Starting from nothing"). `POST /api/v1/session/setup/check` takes `{ "setupCode": "K7QM-3XPD-HR4T" }` (case, spaces and dashes ignored) and says which form comes next, `{ "firstParent": "new" | "existing" }`, without spending the code. `POST /api/v1/session/setup` takes the code with `name`, `color` (a lower-case hex such as `#9ec9ff`; the same rule as a person's color, 409 "Someone else is already that color." when taken) `timezone` (an IANA zone name, 422 as for `PUT /settings`) and `householdName` (cleaned and refused as for `PUT /settings`, and checked before the code is, so a bad name spends no code and counts as no guess; the household then starts at onboarding step `family`, or `household` with no name), all four used only when `firstParent` is new and ignored otherwise (left out, the first parent gets the next default color and the zone stays as it is), then `pin`, `deviceName` and `kind`, makes this browser a device and signs a parent in on it (201, `hd_device` and `hd_pin`). The code is checked first and every way of being wrong answers one 404, "That code does not work. Use the newest one the server printed.": wrong, lapsed, dead from guesses, none printed, and a screen already enrolled. An address gets 5 wrong codes or PINs in 15 minutes, then 429 with Retry-After; 20 wrong codes, or 5 wrong parent PINs, in all kill the code, from however many addresses. Both routes are public, and an enrolled browser gets 409. The code lives in Postgres as a hash (`setup_codes`), is never logged, and exists only while no device does, so any copy of the server redeems the code the leader printed and wrong guesses on any copy add up to the same caps. An address is counted as itself, or as its /64 for IPv6, for the 15 minutes of its window only, and never appears in a log or an error; behind a reverse proxy all guesses may be one address, and the cap of 20 on the code is then the limit that matters. A copy that starts leading the jobs prints a fresh code, and the one before gets the same 404 as any wrong code.

A screen that is not enrolled asks for a claim code with `POST /session/claim` and then asks about it with `GET /session/claim` every 3 seconds. A code counts toward the caps, and can be typed by a parent, only while its screen has asked within the last 90 seconds and it is under 10 minutes old, so a closed browser frees its place. One address (an IPv6 /64 as one) may hold 6 such codes and the house 50; past that, 429 "Too many codes. Try again in a few minutes." A browser that asks again with its cookie has its old code replaced, never a second one beside it. A parent's wrong codes are capped at 5 in 15 minutes.

### Kid lock

A parent can lock a screen (`PUT /api/v1/session/lock`, `{ "isLocked": true }`). The lock is the device's, is in the session answer as `isLocked`, survives a reload, and ends only when a parent unlocks it.

- Locking a screen ends any PIN session on it: whoever locks it leaves it to the kids, and a parent signs in again or sends the pad's PIN for a write.
- A locked screen answers every read as before, and **423** to any write that does not come from a parent, whatever the operation's capability. This is checked once, in front of every operation; an endpoint does nothing for it.
- The writes it still takes from anyone are signing in, with a PIN or a face, signing out, and enrolling a device with a link (`POST /session/device`), marked `kit.EvenLocked()`, and three that are not changes at all: `POST /speech/say`, which answers audio and writes nothing (the owner's word, 24 Dec), `POST /voice/hear`, which answers the things a typed sentence asked for and writes nothing (the owner's word, 25 Dec), and `POST /voice/listen`, which hears a spoken sentence through an in-house service only, answers the words, writes nothing and keeps the audio nowhere (the owner's word, 25 Dec); all three are `kit.Reads`, held by a test that it writes, tells and records nothing. Adding what was placed, `POST /voice/confirm`, is an ordinary write: 423 and the PIN prompt on a locked screen. Nothing else should be. A locked screen that takes a link for another device stays locked: the lock goes with the screen. A kid signed in by their face on a locked screen is still answered 423. So is a proxy kid, or a proxy user linked to nobody, on a locked screen (section 3, "A proxy sign-in on an enrolled screen").
- The app turns a 423 into a question: `lib/api.ts` asks for a parent's PIN, sends the same request again as them, and signs them out, so each change asks again. No hook, tile or module handles a 423 itself.

### Away

A parent can say the household is away (`PUT /api/v1/away`, `{ "away": true }`). Every wall then hides the household until a parent says it is back. `GET /away` says since when and who; `GET /session` carries `away` for every reader.

- **It is about walls.** A wall is a device enrolled as a `wall`, whoever is signed in on it. A phone, a `browser` device, a service token and the household sign-in in a browser that is not a wall are answered as before.
- **What an away wall may still call** is `awayRoutes` in `internal/httpapi/awaygate.go`, by exact method and path. A route not on the list is hidden, so a new route starts hidden. Adding one needs a security review.

  | Route | While away |
  |---|---|
  | `GET /session` | only what the clock page needs |
  | `GET /away`, `PUT /away` | read it, and end it |
  | `GET /notices` | only urgent notices for everyone |
  | `DELETE /notices/{id}` | only one of those |
  | `GET /health` | unchanged |
  | `GET /events` | `away.changed`, and that an urgent notice for everyone came or went |

- **Everything else under `/api/v1` is a 404**, the same bytes as a path that does not exist, whatever the method. That includes signing in at the wall, so the app never offers a PIN pad for it.
- **At the wall it ends with a parent's PIN on the write itself**, in `X-Parent-Pin`. Without one a wall is answered 403 `parent_needed`, kid locked or not.
- **Turning it on or off ends every PIN session on every wall.** The screen reads `GET /session` again after the write and does not take the answer as a sign-in. While away it also reads it every 30 seconds, in case it missed the event.
- **From the host**, `homedashboard away off` turns it off when no parent can. It tells the open screens and writes one line in Admin, Logs. There is no command that turns it on.

### A parent's PIN on the pad

A screen sends a parent's PIN with a write in the `X-Parent-Pin` header. It is the answer to both refusals a parent can undo: a 403 whose `type` is `parent_needed` (section 5) and a 423 from a locked screen. The screen sends the same write again with the header.

- On an enrolled screen the server checks the PIN with every step `POST /session/pin` with `parentOnly` takes (`auth.Service.ActAsParent`, the same code): the screen's wrong PINs and its windows ("Wrong PINs" above), the match that finds whose PIN it is, and the role read again under the person's row lock. A wrong PIN here and one at sign-in are one count. Checking costs the same whether or not the PIN is anyone's.
- A right parent's PIN runs that request as the parent: `kit.Actor`, `kit.ActFor`, `kit.DoneBy` and the Admin log see the parent (the log line says "a parent PIN for this request"), a `CapParent` operation is allowed and a locked screen takes it, so it is never answered 423.
- **At a screen nobody is signed in on, that is not kid locked, it also signs the parent in there**, as `POST /session/pin` would: a PIN session is opened in the same transaction that records the right PIN, the answer to that very write carries the `hd_pin` cookie (HttpOnly, SameSite=Strict, the sign-in cookie), and the server tells `session.signed_in` on the `session` topic (section 6), so every open screen reads `GET /session` again and the dock on this one shows the parent's face and Done. Both happen once the PIN is accepted, whatever the write then answers: a write refused with a 422 still leaves the parent signed in. From there the parent is signed in like any other: the session ends after `PIN_IDLE_TIMEOUT` (5 minutes) without input, at Done, when someone else signs in on that screen, when the screen is kid locked, when their PIN, role or sign-in name changes or they are made inactive, and after `auth.ParentPinMaxAge` (2 hours) however busy they are.
- With a kid or another parent signed in, or on a locked screen, the PIN covers that one write only: no session opens or ends and no cookie is set or cleared, and the next request is whoever was there. A parent unlocks a locked screen first.
- A parent already signed in who sends it anyway is checked all the same, and the request runs as whoever the PIN is: a session never skips the check.
- Refused, each with the sentence sign-in uses: a wrong PIN is 401 ("Wrong PIN. 3 tries left."), a locked-out screen is 429 with Retry-After and the sentence above, a right PIN that is not a parent's is 403 ("That is not a parent's PIN.") and is counted as sign-in counts it. None signs anyone in.
- Answered 400 before the PIN is looked at, so not a guess: the header on a read (`GET`, `HEAD`, `OPTIONS`: "A parent PIN only goes with a change."), on an operation open to anyone or marked `kit.EvenLocked()` (setup, claiming a screen, enrolling, signing in and out: "This does not take a parent PIN.", so it cannot add to or step around their own counting; a parent-only write that takes a code of its own, such as `POST /devices/claims`, takes the header for who the parent is and still counts its code as before), more than one `X-Parent-Pin` line, and a value that is not digits. Digits no PIN could be (3 of them, or 9) are a wrong guess, not a 400.
- From a screen that is not enrolled, a proxy sign-in with no enrolled screen under it, or a service token there is no screen to count a guess against, and the header is ignored: the answer is what it would be without it. A proxy sign-in on an enrolled screen counts against that screen, and a right PIN covers the one write and signs nobody in.
- The header is taken off the request at the outermost layer (`takeParentPIN`, `internal/httpapi/parentpin.go`) before the request logger, the audit or a handler sees the request, and is never in a log, an error, a notice, the Admin log or an answer. It is read only from the request's own headers. A reverse proxy in front of the server must not log request headers either.
- The OpenAPI document declares it as the `parentPin` security scheme, not as a parameter of each operation, so a generated client treats it as a credential and never puts it in a typed request or a query key.
- The app's side is one place, `lib/api.ts`, with the pad in the shell (`ParentPinHost`, beside the kid lock's `LockHost`); no hook, tile or module handles it, and `useChange` callers change nothing. A write answered 403 with `type` `parent_needed` asks "Parent's PIN" and sends the same write once more with the header. A wrong PIN (401) or a kid's PIN (403) shows the server's sentence on the pad and takes another. A 429 shows its sentence with Close and takes no more PINs. Any other answer is the write's own and goes to the caller. Closing the pad gives the caller the first refusal unchanged. A plain 403 without the type is not asked about.
- The app sends the header on that retry only: never on a read, never on the first try, never on signing in or out, setup, enrolling or claiming a screen (`/session/...` but `/session/lock`, and `/devices/claims`). Each request builds its own headers, so the PIN goes with that one request. It is kept in no store, state that outlives the pad, storage, log, error or query key. Two writes refused at once ask one after the other, and each PIN goes with its own write.
- The kid lock's 423 still signs a parent in with `POST /session/pin` and out again after the change. A write that meets both is asked about once each, never in a loop.

### A write a typed PIN stands behind: `kit.NeedsPIN`

Some writes must have a typed PIN behind them, never a script holding a token. Such an operation is marked `kit.NeedsPIN()` beside `auth.CapParent`; `authenticate` (`internal/httpapi/server.go`) then asks `kit.PINSuffices`, the one rule, after the capability check. It is met by:

- **a parent signed in on this screen by their PIN.** A parent's PIN session exists only because their PIN was typed on that screen (a face never signs in a parent), and only real input keeps it alive: `PIN_IDLE_TIMEOUT`, 5 minutes, ends it, and polling does not count;
- **a parent's PIN on this request** (`X-Parent-Pin`, the rules above), from a bare screen or a kid's;
- **a parent the household sign-in names, with no enrolled screen.** That is a request on which the proxy itself named a person, with its secret, from a trusted address (`resolveSSO` in `internal/auth/service.go`); it has no pad to type into. A household sign-in that is not a parent's is refused by the capability check.

Without one of them a bare screen or a kid gets the 403 with `type` `parent_needed`, which `lib/api.ts` answers with the pad. **A service token** is refused with a plain 403, whatever its scope.

`kit.NeedsPIN(kit.EveryTime)` is stricter: only a PIN on the request itself, or the household sign-in, will do. A parent signed in is answered the same `parent_needed` 403 and the pad asks them, every time. The pad's PIN for one at a bare screen still signs the parent in, as for any write; with a kid signed in it covers the one write.

**What a session left open allows.** A screen a parent left signed in passes the session-or-PIN writes (typing or clearing a key, moving an integration's address, a parent's yes or no on a film) for anyone who reaches it, until 5 minutes pass without input or someone taps Done, as it already passed every other parent write. The household chose that over typing the PIN for each save. Moving an address clears the keys typed for the old one unless keys are sent with it, so a stored key does not follow it to another host. What changes a way in asks every time.

| Side | Operations |
|---|---|
| a session or a PIN (`kit.NeedsPIN()`, `kit.RequirePIN(ctx)`) | `set-integration-secret`, `clear-integration-secret`, `set-integration` when it changes an `Address` field or sends a key, and a parent's yes or no on a film (`say-yes-to-movie-film`, `say-no-to-movie-film`) |
| a PIN every time (`kit.NeedsPIN(kit.EveryTime)`) | `set-person-pin`, `clear-person-pin`, `create-api-token`, `make-house-link-token`, and `subscribe-push` when the person is a parent |

`TestEveryPINWriteIsOnADeclaredSide` (`internal/httpapi/pinpad_test.go`) holds every `kit.NeedsPIN` and `kit.RequirePIN` to the side it declares, so a new one has to choose. The first PIN of a household is never stuck behind this: first-boot setup takes it on its own public route, a parent with a PIN types theirs to set another's, and the household sign-in is not asked. A parent's PIN is still theirs alone to change (`auth.MayChangeCredentials`), as before.

The Admin log for such a write says how the writer signed in: "enrolled screen with the PIN" or "household sign-in". Two operations under Integrations take it on the route:

| Endpoint | Body | Answers |
|---|---|---|
| `PUT /integrations/{key}/secrets/{name}` | `{"value": "..."}`, 1 to 4096 characters | 200 with the integration as `GET /integrations` shows it, after the check that follows the save (see "A save checks it" below). 404 for an integration or a name it does not declare, 409 while the environment holds it ("It is set in the environment, which wins. Change it there.") or the server has no seal key ("Keys cannot be kept here until the server has a seal key (INTEGRATIONS_SEAL_KEY)."), 422 for a value with a control, zero-width or other hidden character (not echoed) |
| `DELETE /integrations/{key}/secrets/{name}` | none | 200 with the integration, checked again, also when nothing was typed and also while the environment holds the secret (the typed row is removed). 404 as above |

`PUT /settings` (a parent) takes any of `timezone`, `householdName`, `resetWeekday`, `dinnerTime`, `idleSeconds`, `latitude` with `longitude`, `clearPlace`, `phoneQuietHours` ("Notices on a phone", below; only a parent is sent it): a field left out is kept as it is, a value sent is checked as before, and an empty body changes nothing. `householdName` is cleaned (hidden marks dropped, outer spaces cut, runs of spaces made one): nothing or only spaces clears it, a name with no letter or digit in it or over 40 characters is a 422. It reaches every reader as `householdName` on `GET /settings` and `GET /session`, empty until it is set; `GET /session` carries it for an enrolled screen, a PIN or proxy sign-in and any service token, and never for a browser nobody has set up (that body has no `householdName` key). A change writes one Admin log line, and only when the name changed. `onboardingStep` (`household`, `family`, `screen`, `done`) moves first-time setup: a parent moves it among the first three either way and to `done`, which is final (409 from `done` to anything else). It is on `GET /session` for a parent's session only (a parent by PIN or the household's sign-in, or an admin service token), with `onboardingPending` (true until `done`). A wall with a screen already is `done`. `done` is final in the database too: a write that asks for another step leaves it `done`.

`PUT /integrations/{key}` takes `{"settings": {...}, "secrets": {"NAME": "value"}}` (`secrets` optional, write-only) and keeps both in one transaction, all or nothing; the answer is the integration plus `secretsCleared`, never a value. 422 for a key that is empty, over 4096 characters, hidden-character or not declared (not echoed); 409 for a key the environment holds or no seal key. It takes the PIN the same way, once, when the body carries any key or changes a field marked `Address`: the handler asks `kit.RequirePIN(ctx)` where the change is decided, which reads the request's own principal and whether a PIN came with it. A change to any other field needs none. Each field in the answer says `isLink` (a link address a parent copies or opens), `isAddress` (the rule above: marked `Address` or keyed `address`) and `isPickedAlone` (a field that checks its value, so it is refused in the same save as a new address or a key), always sent. `POST /integrations/{key}/test` runs one at a time per integration and at most one every 5 seconds: 429 "A test is already running. Wait for it to finish." or "Tested a moment ago. Try again in a few seconds."

A module may add routes under `/integrations/<its key>/` in its own `Routes`, parent only, where they need its own words (Immich's album list and preview, `internal/idle/albums.go`).

Both tell `integration.changed` on `integrations`. The value is never returned, logged, put in a notice or echoed in an error: a request that fails validation is answered with where and why and never the value refused, on every route (`internal/kit/novalues.go`). `docs/integrations.md` section 1 is the rest of it.

### Whose thing, and who did it

The capability settles whether the caller may use the endpoint. Two questions in `internal/kit/who.go` come after it, and a module asks them rather than writing its own:

- `kit.ActFor(ctx, personID)`: may this request change something that is this person's? A parent, the wall with nobody signed in and a token may; a signed-in kid only for themselves.
- `kit.DoneBy(ctx, people, personID)`: for a write that is somebody's act (a logged run, a tick that earns stars), who to write down as having done it, and who entered it. Stricter than `ActFor`: a signed-in kid is themselves whoever is named; a signed-in parent is themselves for `0` and may name anyone else, staying as who entered it (an inactive person is a 409, nobody's id a 404). The wall with nobody signed in is a 409 "Tap your face first.", a proxy sign-in linked to no person a 409 "Link this sign-in to a person in Admin to log.", and a service token a 403. The sentences are the kit's; a module does not word them again.
- A parent who signed in through the household sign-in (the proxy) and is linked to no person has no one to write down, so a write that needs a doer answers 409 with the sentence "Link this sign-in to a person in Admin to log." The web shows that sentence as it comes. A parent linked to a person is never refused this way.

The person is a field of the write that needs it (`personId`); no header says who is here. On a locked screen a kid's write comes back as the parent's with the kid named, so it is written down as the kid's, entered by the parent.

## 4. Payloads

- JSON, camelCase keys.
- A body is a named struct in `internal/wire` with a doc comment on the type and on any field that is not obvious.
- Naming: `Thing` is what is read, `ThingInput` is what is written, `ThingList` is a list.
- **A list answers as an object with one plural key**, never a bare array, so a field can be added beside it later: `{"people": [...]}`. An empty list is `[]`, never `null`.
- Validation is tags on the wire struct (`minLength`, `maxLength`, `minimum`, `maximum`, `pattern`, `maxItems`, `enum`). An `enum` tag carries a matching `tstype` union; a test fails when the two disagree. The same rule is also a constraint in the schema: the tag gives a good answer, the constraint makes it true.
- A new wire type is added to the list in `internal/wire/wire_test.go`, which builds its schema so a bad tag fails there and not at start-up.

- **A list in a query is comma separated** (`?ids=3,4,5`, huma's default for a slice; the typed route calls it a `string`). Bound it on the wire struct: `minItems`, `maxItems`, `uniqueItems`, and `minimum` for each item. `GET /goal-series` is the one so far.

Spellings that are the same everywhere:

| Thing | Spelling |
|---|---|
| An id the server made | a positive integer |
| A key a person or the code chose | lower case, digits, `.`, `_`, `-` (`today`, `me.3`, `goals.goal`) |
| An instant | RFC 3339 string |
| A calendar day | `YYYY-MM-DD` |
| Money | whole cents as an integer in a field whose name ends `Cents` (`priceCents`), never a float |
| A goal's value | whole thousandths as an integer, in a field whose name ends `Milli` (`valueMilli`, `targetMilli`); a fraction is a float from 0 to 1 |
| A yes or no | `isX` or `hasX` |
| JSON kept for someone else without reading it | `json.RawMessage` in Go, `unknown` in TypeScript; give it a size limit |

"Nothing there yet" is not an error when the screen has a sensible thing to show. `GET /boards/{key}` for a board nobody arranged answers 200 with `isArranged: false`.

### From a Go type to the screen

One chain, generated at each step and held current by a test, so the screen cannot disagree with the server:

| Step | Where | Made by |
|---|---|---|
| The rows | the query's own type, beside the query | written by hand; never leaves the server |
| The body | a struct in `internal/wire`, with its validation tags | written by hand; the handler converts the query's type to it |
| The body, in TypeScript | `web/src/lib/wire.ts` | `make types` |
| The operation: its path, parameters, body and answer | `api/openapi.json` | `make openapi`, from the routes as registered |
| The operation, in TypeScript | `web/src/lib/routes.ts` (a route that answers bytes, such as a picture, has `response: Blob` and is listed in `BytesRoute`; `api()` takes `JsonRoute`, the rest): `'PUT /people/{id}': { path: { id: number }; body: PersonInput; response: PersonDetail }` | `make openapi` |
| The call | `api('PUT /people/{id}', { path: { id }, body })` in a named hook | typed by the table |

A route that does not exist, a missing path part, a body of the wrong shape and an answer read as the wrong type are compile errors. A body declared outside `internal/wire` cannot be typed, and the test that writes the table refuses it.

## 5. Errors

Every error is the same problem document (`application/problem+json`): `title`, `status`, `detail`, and `errors` listing each field that failed validation. `detail` is a sentence a person at the wall can read.

| Status | When |
|---|---|
| 401 | no one is signed in |
| 403 | signed in, and not allowed |
| 404 | no such thing |
| 409 | the request is well formed and the state of the house refuses it: a name taken, a thing still in use, not enough stars |
| 422 | the request itself is wrong: a field missing, too long, the wrong shape |
| 500 | ours. The body says `internal error` and nothing else; the cause is in the log |

**`type` says what a screen can do about a 403.** Every answer is a problem document, and the standard `type` member is its machine-readable code. Today it has one value: `"parent_needed"`, on a 403 that a parent would not get. It comes from the capability check (a `CapParent` route, a reader on an enrolled screen with nobody signed in or a kid signed in) and from a module that checks for a parent by hand and returns `kit.NeedsParent()` (goals, and arranging a board a reader may not arrange). `kit.NeedsParent()` takes no argument: `kit.Fail` sets the type only when the reader's principal `CanStepUp()` (an enrolled screen, or a kid signed in on one, the same test as the capability check), and answers a proxy sign-in or a token with the plain 403 and the same sentence. A module never writes its own 403 for it. It is not sent on a 401 (the screen is not set up), a 423 (kid lock, marked by its status), a token, a proxy sign-in, a 409 or 422, or any 403 a parent would also get. The app reads it once, in `lib/api.ts`: it asks for a parent's PIN and sends that one write again with the PIN in `X-Parent-Pin` (section 3, "A parent's PIN on the pad", where the app's side is); at a bare unlocked screen that signs the parent in there. Any other `type` is absent.

**A 409 may carry a `type` too, where a screen must tell two refusals of one route apart without reading a sentence.** A module refuses with `kit.RefuseAs(type, sentence)`, never with a status. The type is fixed lowercase snake_case in code. `RefuseAs` refuses an empty type, a type that is not snake_case and any type the platform sends itself (`kit.PlatformTypes`, today `parent_needed`): such a call answers a plain 500, logged at ERROR with the caller named, and a test walks every `RefuseAs` in the tree. Today: `"recipe_changed"` on `POST /meals/groceries/from-recipe`, when `ingredientIds` names ingredients the recipe no longer has (the screen offers Reload). `"color_taken"`, `"name_taken"` and `"device_name_taken"` on the routes that make or change a person or a screen (`POST /people`, `PUT /people/{id}`, `POST /session/setup`, `POST` and `PUT /devices`), so a form puts the sentence under its color or its name. The same route's other 409, a full list, has no `type`. Also `"onboarding_done"` on `PUT /settings`, when `onboardingStep` asks to leave `done`. The two 422s for `householdName` (`PUT /settings` and `POST /session/setup`) name the field: `errors[0].location` is `body.householdName`. A 409 made with `kit.Refuse` has none.

**A 429 or a 503 may carry a `type` the same way.** `kit.TryLaterAs(type, sentence, wait)` is a 429 with `Retry-After` and `kit.Unavailable(type, sentence, cause)` a 503 for a route whose service is not answering; the sentence names no host and quotes nothing the outside system said, and `cause` goes to the request's log row (code `upstream_unreachable` for a service that did not answer) and never to the client. The type follows the rules of `RefuseAs`, and the same test walks every call. A 503 is logged under `upstream_unreachable`.

A handler does not build these by hand. It returns `kit.Fail(ctx, log, err)`, the one mapping from a store or domain error to an answer. A module says no with `kit.Refuse` (409), `kit.Invalid` (422, for a rule the tags cannot express) or `kit.When` (its own sentence for a store error). The rest a handler says by who is asking or what is asked for, each with its own sentence: `kit.Unauthorized` (401, a wrong PIN or a code that ran out), `kit.Forbidden` (403, "Only Sam can change this."), `kit.Missing` (404, a thing with a sentence of its own; a plain "Not found" is `store.ErrNotFound`) and `kit.TryLater` or `kit.TryLaterAfter` (429, the second also sends `Retry-After`). `docs/building-a-module.md` section 8 has the table.

Every response carries `X-Request-Id`. The same id is on the request's log line and on the line written for a 500, so a failure a person reports can be found.

**The request line.** One log line per request (not the container's `/healthz`): `request_id`, `method`, `path` (the path alone: the query string, headers, cookies, tokens and bodies are never logged), `route` (the matched pattern without its method, such as `/api/v1/goals/{id}`, or `unmatched` for a path no route took, so a probe's path is not logged twice), `status`, `bytes` (the size of the body sent), `duration`, and `page` when the browser sent a `Referer`: the Referer's path only, with no host, query or fragment, cut at 120 characters and with control and invisible characters dropped, because it is text the caller chose. Group a log by `route`, and by `page` for what one screen asks for.

## 6. Events

Every open screen holds one stream (`GET /events`, server-sent events). When something changes, the server says which areas changed, never what changed; each screen reads those areas again with its own permissions. So a kid's wall and a parent's phone both stay current, and neither is sent anything it may not see.

A write says what it tells on its own operation, and the platform publishes it once the handler has answered without an error:

```go
kit.Op("water-plant", http.MethodPut, "/plants/{name}/watered", "Say a plant was watered", "Plants",
	auth.CapWall, kit.Tells("example.watered", "example"))
```

Every write is one of three, and `TestEveryWriteSaysWhatItTells` refuses one that has not said:

| Option | For | The handler |
|---|---|---|
| `kit.Tells(event, topics...)` | nearly every write | publishes nothing. The platform does, after success, and a refused write tells nobody |
| `kit.Touches(topics...)` | a write whose event depends on what happened: raising a notice is `notice.raised` or only `notice.updated` | publishes for itself (through `kit.Raise`, `kit.Clear`, `kit.Sync`, `kit.Check` or the bus). `Touches` names the areas so the screen that made the change still reads them again |
| `kit.Quiet(why)` | a write that changes nothing another screen shows: signing in | publishes nothing, and says why |
| `kit.Reads(why)` | a POST that only asks, because the question must not sit in a URL (`POST /plants/find`) | it is also `kit.Quiet`; the request log treats it as a read: no row for a 2xx or the route's own 4xx (404, 409, 422, 429), a row still for a refusal about who asked (401, 403, 423; it is not `kit.EvenLocked`, so a locked screen is answered 423) and for a 5xx, with the path and never the body. Registering it with `kit.Tells` or `kit.Touches`, or on a GET, panics at start. It must only read: the platform runs the handler with `store.ReadOnly` (a store write fails with `store.ErrReadOnly`, a 500) and `TestAReadsHandlerReachesNoWrite` walks every handler for a write; neither sees a publish or an outside call, so read the handler |

- The event is `thing.happened`. It is what a webhook subscribes to.
- A topic is the root of a query key on the frontend. A module's topic is its own id; the platform's are in `web/src/lib/queryKeys.ts`. Choose it by asking "which queries are now stale".
- The topics are generated into `web/src/lib/routes.ts` (`routeTopics`) by `make openapi`, and `useChange` reads them: a change made at one screen refetches the same areas there that the stream refetches everywhere else. Nobody pairs a write with query keys by hand.
- An event leaves the house as a webhook only when it has a body. A handler gives its operation's event one with `kit.Says(ctx, payload)`; most do not.
- A job has no request, so it publishes on the bus itself: `s.deps.Bus.Publish(ctx, events.Event{Type: ..., Topics: ...})`.
- The platform tells one event no operation declares: `session.signed_in` on `session`, when the pad signs a parent in at a bare screen (section 3, "A parent's PIN on the pad"). It goes out once the session is made, whatever the write it came with answers. It has no body and names nobody, since every screen hears it: it only says "read the session again", and each screen's `GET /session` says who is on it.

**When "it changed, read it again" is not enough.** It costs one small request per change per screen, which is nothing for a family's handful of screens and keeps permissions in one place. It is the wrong tool for something that changes many times a minute (a light being dimmed, a speaker's position). That is a second message type on the same stream carrying the data itself, for the owning module's screens to write straight into their cache; it is not built, and `docs/integrations.md` section 9 marks where it goes.

### A read the same for every reader

When the person signed in at a screen changes, the screen drops every answer it holds at once, so nothing one reader was sent is drawn for the next, and fetches again as the new reader. A read whose answer is the same for every reader of a screen (the weather, the sun, the news, the stocks, the goal types, the themes, the server's health) says so with `kit.SameForEveryone()` on its `kit.Op`; its answer stays on the screen through the change and is not asked again. It says the answer is the same, not that it never changes: the read is still refetched on its topics. It changes no header (no `Vary`, no shared cache).

- `make openapi` writes the marked routes into `web/src/lib/routes.ts` (`routesSameForEveryone`). `api()` notes an answer from one of them (`lib/sameAnswer.ts`); a value a hook builds from it is not noted, and is dropped like any other.
- The server refuses the mark at start on anything but a GET a wall may read, and on a route with a path or query parameter that names a person.
- `TestSameForEveryoneIsTheSameForEveryone` (`internal/httpapi/same_test.go`) reads every marked route as the bare wall, two children, a parent by PIN and a parent through the household sign-in, with visibility rules set and kid lock off and on, and refuses one whose status or body differs. A route it refuses stays unmarked: the route is not changed to fit.
- The bare wall is not a smaller view of a signed-in reader (Admin's page is listed to it and not to a kid, and many answers carry fields that differ by reader), so a sign-in over a bare wall drops answers too.

### Whose an endpoint is

Every operation is the platform's or one module's. The endpoints a module's service registers are that module's; the ones in `internal/httpapi` are the platform's; `kit.OwnedBy("goals")` on one operation says it for an operation that is registered somewhere else. The OpenAPI document carries it as `x-module`.

- A module a parent has switched off answers `404` with "That part of the dashboard is switched off." on every one of its operations. Who may call is checked first, so someone who is not let in learns nothing about what is on.
- Its to-do sources leave everyone's list and the left counts, and cannot be ticked.
- Its background jobs skip their runs, and pick up again when it is switched back on. No restart either way.
- Its services are stopped (`Stop`), and started again (`Start`) when it is switched back on. A module that is off when the server starts is not started.
- What the module holds is kept. Its tables stay migrated whether it is on or off. Core modules (Today, People, Admin) and the platform always answer.

### A module's settings

Configuration that does not deserve a table goes in the module's settings object, not in a new endpoint:

```
PUT /api/v1/modules/meals/settings
{ "settings": { "store": "Costco" } }
```

The server keeps the object and hands it back; its shape is the module's. A `PUT` merges at the top level: a key that is sent replaces the one kept, a key sent as `null` is removed, and a key that is not sent is kept. So a form sends only what it knows. A key's value is replaced whole (`phone` included), and the size limit is on the merged object. The answer is the merged object. On screen it is read with `useModuleSettings('meals', parse)` from `shared/board/useModuleSettings.ts` (export it from `shared/board` when the first module uses it), where `parse` returns the defaults for anything it does not recognize. Give a setting its own table and endpoint once it has rows, an order, or something else that refers to it.

### Notices

Anything that wants the family's attention is a notice, raised through one endpoint so the dock, the faces and the alerts all agree:

```
POST /api/v1/notices
{ "type": "house.doorbell", "subject": "front", "kind": "event", "level": "attention",
  "title": "Someone is at the front door", "expiresInSeconds": 120 }
```

- `type` is `module.name`; the module must be one in `internal/modules`.
- Who raises: a parent (PIN, proxy or an admin token) or a service token with the write scope, which is how an outside source such as the doorbell or the garage does it. A kid, or a screen with nobody signed in, is refused with the platform's 403 `This needs a parent.` (`parent_needed` at a screen, so the app asks for a PIN and a right `X-Parent-Pin` raises it as that parent). A read token cannot write at all. Taking one down is not narrowed by who raised it: any reader who may see a notice dismisses it, for everyone it is for (below).
- A type whose module is `admin` is the platform's own (`admin.integration`, `admin.pinDayFull`) and is refused with 422 for every caller, a parent and an admin token included; only `kit.Raise` inside the server raises one. This is the rule, not a list, so a new `admin.` type is covered.
- `kind` is `standing` (a count that stays: dock and face) or `event` (a moment: drawn over every screen).
- `level` is `attention` or `urgent`. Urgent is drawn over every screen whatever its kind.
- **Put what the room needs to read in the `title` of an urgent notice**, never only in the `detail`: "Water leak in the basement". While the household is away a wall shows only urgent notices for everyone, and is sent only their `id`, `level`, `title`, `kind` and `createdAt` (section 3, "Away").
- `personId` makes it one person's. `count` is how many things it stands for.
- **The log** is the record beside the notices, and the audit of who did what. `GET /logs` (parents) is newest first, narrowed with `level` (the levels to include, with commas: `debug`, `info`, `warn`, `error`; left out, everything but `debug`), `code`, `source`, `module`, `kind`, `subject`, `q` and `limit`; `GET /logs/export` is the same entries as a JSON Lines file, oldest first. Three things write to it, all through `kit.Record`, and no endpoint does: the server, for every change made through the API (and any request that ends in a 5xx), refused ones included; the platform, for every read of an outside system; a module, for its own work. An entry names who did it, a person who has since been made inactive included: this is the parents' record, not a screen that offers someone as current. A notice asks for attention, a log entry keeps a record.
  - Every entry is one record, the same on the screen and in the export: `time`, `level`, `message`, `code`, `error`, `source` (`api`, `sync`, `service`), `module`, `kind` and the two as `caller` (`calendar.sync`, `platform.update-settings`), `actor` (`system`, `person`, `device`, `token` or `anonymous`, with the person and the screen), `ip`, `requestId`, `durationMs`, `fields` and `calls`.
  - `debug` is something that worked and changed nothing, `info` something that worked, `warn` something that was refused, `error` something that failed. A `warn` or an `error` always has a `code`, and nothing else has one.
  - The codes are fixed, in `internal/kit/codes.go`: `invalid`, `unauthenticated`, `forbidden`, `not_found`, `conflict`, `locked`, `rate_limited`, `not_configured`, `upstream_refused`, `upstream_revoked`, `upstream_unreachable`, `timed_out`, `internal`. Filter on these, never on the words of a message. A new kind of failure gets a new code there, not a string in a module.
  - A module sends `rate_limited` with `kit.TryLater`, a 429 with a sentence for the person at the screen.
  - Nothing a request carried is kept (no body, query or header), and a query is cut from an error's message. An error built from a secret would still be kept, so never build one.
- A module's own service raises one with `kit.Raise` and takes it down with `kit.Clear`; the endpoint is the same function behind a handler.
- **Audience.** A notice is for everyone, for parents only, or for named people (and the parents). A service raises a parents-only one with `kit.Raise(ctx, deps, params, kit.ForParents())`; `POST /notices` always raises one for everyone, and has no audience field. The audience is part of a notice's name: the same type, subject and person for everyone and for parents are two notices, and a raise through the endpoint can never change, replace or answer with a parents-only one. A reader is a parent when `auth.Principal.Parent()` says so (a parent by PIN or proxy, or a token with the admin scope), the same test `kit.Sees` uses.
  - **Named people.** `kit.Raise(ctx, deps, params, kit.For(personIDs...))` puts up a notice for those people and every parent: a parent always reads one, as a parent may read anything a kid may. The named set is part of the notice's name (stored as `people_key`, the sorted ids, with the people in `notice_people`): the same set again changes the notice, another set is another notice, and a source that changes who it is for takes the old one down. `kit.For` with nobody, with an id that is not a person, or with `kit.ForParents` is an error. A person who is removed takes their name off, and a notice left naming nobody is taken down in the same transaction; one whose people are all inactive is a parent's alone, never everyone's. `POST /notices` cannot raise one.
  - **Who reads it.** One rule, `store.NoticeReader` (from `auth.Principal.NoticeReader()`), asked by `GET /notices`, both dismiss routes, the live stream and the face counts: a parent; or a person signed in as themselves (a kid by PIN, by tapping their face, or through the proxy) who is named. A brother or sister, the wall with nobody signed in, and a token that is not an admin's are told nothing. At the bare wall a notice for named people is not shown at all, as for any private thing of a person (`docs/visibility.md`); the kid reads it on their phone, or at the wall after tapping their face (the alert over the screen, the count on their face and any tile that names its type).
  - **On the wire.** `personIds` on a notice names the active people it is for, to every reader who may read it; it is absent for everyone's and parents' notices, and an inactive person is never in it. A notice for named people counts on `personId`'s face (`leftCount`, `GET /todos` `list.notices`) for that reader only when they may read it. A new one is written to the person's log for parents only.
  - **Dismiss.** A named person or any parent takes it down, for everyone it names. Anyone else gets 404 on `DELETE /notices/{id}` and 204 with nothing taken down on `DELETE /notices?type&subject`.
  - **The stream.** The event of a notice for named people is sent only to a connection whose reader is a parent or named at that moment (`events.Event.People`, non-nil marks it; an empty list is for parents alone), so no one else learns that one was raised, changed or cleared. When one clear takes down an everyone notice with others, one open event covers them.
  - These notices are parents-only: `admin.integration` (an outside system is not answering; the subject is its key), `admin.jobs` (this copy of the server cannot run its timer jobs because the database refused the connection they need; the subject is `leader`, and it is taken down when the copy leads) `admin.pinDayFull` (a screen took a day of wrong PINs; the subject is the device id, the title names the screen and the count, and it never names a PIN or a person) and `admin.bus` (this copy of the server cannot listen for the other copies' changes; the subject is `bridge`, and it clears when the listener connects). `admin.pinDayFull` expires when the screen's window reopens, and the device unlock and removing the device clear it; a second fill after an unlock raises it again. Only routes a parent can call clear them.
  - `GET /notices` sends everyone's notices, and the parents-only ones only to a parent. The wire has no audience, and the web never filters: the server never sends a reader a notice they may not see. Counts, dock badges, faces and tiles are worked out from that list, so they follow. A widget never filters by audience either: a tile that carries a type which is sometimes for parents simply shows a kid no count.
  - `DELETE /notices/{id}` of a parents-only notice by a reader who is not a parent is a 404, the same as an id that is not there. `DELETE /notices?type&subject` by one takes down only what is for everyone and still answers 204, so it says nothing about the rest.
  - The live stream marks a parents-only notice's events (`events.Event.Parents`, set by `kit.Raise` and `kit.Clear`) and sends one only when the reader is a parent at the moment it is sent: the connection's screen is looked up then, without touching its session, so a parent who signs out, idles out or is replaced by a kid gets no more of them on the connection that is still open, and one who signs in starts to. A token or a proxy sign-in keeps what it was when it opened. It costs one lookup per parents-only event per open connection. Webhooks get every notice whatever its audience; a parent sets them up in Admin.
  - **A revoked token.** Revoking a service token (`DELETE /tokens/{id}`) ends every stream that token opened at once, on every copy: the `token.revoked` event crosses the bridge with no token in it, and each stream a token opened asks the database whether its own is still live, then ends without sending it. Other streams hear the event as usual.
- The same `type`, `subject` and `personId` (and audience) again changes the notice that is up. Take it down with `DELETE /api/v1/notices/{id}` or `DELETE /api/v1/notices?type=...&subject=...`.
- **A dismissal stays.** When a person takes a notice down, they have seen it. The same notice (type, subject, person and audience) raised again stays down, and `kit.Raise` puts nothing up and tells nobody. The dismissal ends when the source clears it (`kit.Clear`, which a module calls when the thing is fixed) or when the notice would have expired. After that the next raise puts it up again. So a sync that fails every run is told once; once it works and then fails again, it is told again.
  - Whose dismissal holds. A parent's holds, and so does a person's on a notice for them alone. A child or the wall with nobody signed in only takes a notice for everyone down until the next raise.
  - Who counts as the source. `DELETE /notices/{id}` is always a dismissal. `DELETE /notices?type&subject` is the source's clear only for a service key: a signed-in person or a screen who calls it makes a dismissal, the same as by id, so nobody can make a dismissal look like a clear.
  - `POST /notices` comes back. An outside system (the doorbell, the garage) raises once per event, so each raise through the endpoint is a new moment and is put up even after a dismissal (`kit.ComesBack`). A module raises with it only for the same reason.
  - The state that matters stays on its own row. Admin's Integrations reads an integration's own status, so it stays red while the integration fails, whether the `admin.integration` notice was dismissed or not.

### Notices on a phone

A person can turn on notices on their own phone, sent through the browser's push service (Apple, Google or Mozilla). `internal/push` holds who gets them and sends them. A phone is a device of kind `browser`, and one device gets one person's notices.

| Endpoint | Who | What |
|---|---|---|
| `GET /push` | the wall | `{enabled, publicKey?, thisPhone: {subscribed}}`. `publicKey` is what the browser subscribes with and is no secret. `enabled` is false, with no key, when the server cannot send |
| `PUT /push/subscription` | a person signed in on this device by face or PIN, for themselves | `{endpoint, keys: {p256dh, auth}}`; answers as `GET /push`. The same person again replaces what was there. A parent's takes their PIN on the request every time (`kit.RequirePIN(ctx, kit.EveryTime)`); a kid's takes none |
| `DELETE /push/subscription` | the person it is for, or a parent | 204. 404 when notices are not on here |
| `GET /push/subscriptions` | parents | `{enabled, missing, phones, types}`: each phone's person, device, service and times. `missing` says what the server lacks: the key, the seal key or an https `PUBLIC_URL`. `types` is each type of notice a phone can be told of: `{type, module, line, phone}`, `phone` false when a parent switched it off |
| `DELETE /push/subscriptions/{id}` | parents | 204 |
| `POST /push/deliveries` | the phone a push went to, signed in or not | `{token}`; answers `{line}`, never cached. 404 for any other device or token, and an hour after it was sent |

- **Refused with 403:** a screen with nobody signed in, the household's sign-in, a service token, a wall, and a parent's PIN typed over someone else's session (it would put one person's notices on another's phone).
- **Refused with 409:** notices not set up; a phone that is on for someone else; an address another device already holds. The last says the same whoever holds it, and moves nothing. A device that was removed, or whose person is inactive, does not count as holding one.
- **Refused with 422:** an address that is not exactly a known push service's (`webpush.ParseEndpoint`), or that has a query. Edge on Windows gives an address with a query, so it cannot get notices: a known limit.
- **429** after five in an hour from one device, counted in memory per copy.
- **Kid lock** holds for all of them: a locked screen answers 423.
- **The address is a secret.** Whoever has it can find the phone at its push service. It and the browser's keys are sealed, each bound to its column and device, and are in no answer, log, error or notice. `TestAnAddressIsNeverShown` holds it.
- **When they end by themselves.** In the same transaction as the change: the device is removed, made a wall, given a new token by a parent, enrolled again with a link or claimed; or the person is removed. The `push.sweep` job takes away those of an inactive person, those the seal key no longer opens, and those made with another `VAPID_KEY` that nobody renewed in 30 days. Signing out and the PIN running out end nothing, and neither does a key missing from the server.
- **What leaves the house.** `push.send` runs every 10 seconds on one copy. For each new notice it writes one delivery for each phone whose person `GET /notices` would send the notice to, and only when the notice's type has a line (`home.PushLiner`; `docs/visibility.md`, "What a phone says"). The push is a random token, encrypted to that one browser and padded to one size. The push service learns that a phone got something, when, and whether it was urgent.
- **What the phone shows.** Its service worker trades the token for the line. Who may read the notice is asked again then, so a notice that ended, or is not for that person now, answers "Something new on the wall." A locked screen answers 423, and the worker shows that same line by itself.
- **What is dropped, never held.** A notice older than 10 minutes. One that ended before it was sent. A push past six in an hour or thirty in a day for one phone. All but urgent ones in the quiet hours: `phoneQuietHours: {enabled, start, end}` in `GET` and `PUT /settings`, a parent's to read and set, 22:00 to 06:00 at first. A change of a notice's count is not a new notice.
- **Switches.** A module's settings carry `phone: {"<type>": false}` for a type no phone is told of. A save that leaves `phone` out keeps it, as it does any key. A module that is off tells no phone anything.
- **When a push fails.** 429, a 5xx or no answer is tried again after 30 seconds, 2 minutes and 10 minutes, each with a new token. 404 and 410 remove the phone. 400, 401 and 403 count against it, and five in a row over a day remove it. A redirect is never followed.
- **What Admin's log says.** One line for a run that sent or removed something, with the two numbers. Never an address, a token, a key or the notice.
- **The log.** Turning them on or off is a line in the person's own log (private), naming the device and who did it.

### A person's log

What happened for one person, newest first, kept 30 days: the Log sheet on their page. It is not Admin's log (`GET /logs`, the parents' audit, above): it holds plain sentences for the family, and the platform writes it.

**Who writes it.** No handler inserts a row. A write says what it logs for a person with `kit.Logs(ctx, kit.LogLine{PersonID, Kind, Title, Thing, Private, Link})`, from its handler or anything the handler calls, and the platform stores the lines once the write answers without an error, then publishes `log.added` on the `log` topic after the write's own event, which it leaves as it is. A refused or failed write logs nothing, and a read never logs. Who did it is whoever is signed in (`kit.Actor`), kept only when it is not the person. `kit.Raise` writes a new notice about a person into their log itself (kind `notice`, the notice's title), for the notice's audience: a parents-only notice is a parents-only entry, and its `log.added` goes to parents only.

- `Private` makes an entry the person's own: only they and the parents are sent it (audience `person`), whatever its `Thing`. Rewards bought, spun and refunded use it, as `GET /rewards/redemptions` is parents only.
- `Title` is made on the server: plain, American spelling, nothing the thing's own screen does not already show, no secret and no money.
- `Thing` is the `home.Thing` the entry is about, or empty for what every reader is sent anyway (a chore job, the star bank, a reward). Set it whenever the title names something a parent can hide.
- `Link` is the module and id the screen opens.

What logs today: a chore ticked and taken back (`chores`, no thing: jobs and stars are the family's); a to-do given, added, moved to someone, ticked and taken back (`me`, thing `me.tasks.<person>`); a reward bought, won on the wheel and given back (`rewards`, no thing); a check-in on a goal for a person, also by a step or a tick on the list (`goals`, thing the goal's series); a new notice about a person and one taken down (kind `cleared`, "Cleared: " and the title, for the notice's audience); a to-do removed (kind `removed`, no link); a goal made for a person on it who did not make it (kind `made`, thing the goal's series); a film asked for (`movies`, kind `ask`, thing the films or the seven-up shelf). Not yet: a star adjust (it names nobody).

**Reading.** `GET /log?personId=&before=&limit=` answers `{entries, more, hasNew, seenAt?}`. Each entry is `{id, personId, at, module, kind, title, byId?, link?: {module, id}, isParents, isNew}`.

- Anyone who may read the person's page may read their log, as `GET /todos?personId` (the bare wall and a brother or sister included), and each reader is sent only what they may see: an entry about a thing they may not see by `kit.Sees` (the thing's chain from the modules' `home.Visibles`, the chain `GET /visibility` resolves) is left out, exactly as the thing is; an entry for parents goes to a parent only; an entry about a thing no module lists now (gone, or its module switched off) goes to a parent only. Left out means absent: never a placeholder and never a reworded title.
- Newest first by id (ids rise with time). `limit` is 1 to 100, 50 by default. A page is filled with entries the reader may see, reading on past the rest in chunks of 100 rows and at most 2000 rows a request; `more` is true only when another entry this reader may see is left, or when the 2000 rows ran out first. `before` is the last id of the page before; any id works, one that never was or one the reader may not see, and is only compared, never looked up, so it tells nothing apart.
- What ids reveal: they come from one sequence for the whole family, so a gap between two ids a reader is sent says that something was written for someone in between, not for whom, what or whether it was hidden. That is no more than the live stream already tells every screen.
- `isNew` is always sent, and true exactly for the entries that make `hasNew` true for this reader: the person themselves, signed in as themselves, reading an entry they may see that is newer than they last looked (or than the log keeps, if they never have) and that somebody else did (or the server, or a bare wall). Their own acts are never new to them. It is false for every other reader (a parent, a sibling, the bare wall, a token), so nobody learns when the owner last looked.
- `hasNew` is true when any entry the person may see is `isNew`, on this page or not: one function decides both, and it reads back through the log in chunks, at most 2000 rows, so hidden entries newer than a visible one do not hide it. `seenAt` is sent to the person alone. Every other reader gets `hasNew: false` and no `seenAt`.

**Seen.** `PUT /log/seen {personId, upTo}` moves the person's mark to `upTo`, the time of the newest entry the screen showed, never back and never past now. Only the person, signed in as themselves (`kit.OnlyOwner`); 403 for anyone else, a parent on a kid's log with or without a PIN on the write included, so a parent looking does not clear a kid's dot. It tells `log.seen` on the `log` topic, so the dot clears on the person's other screens. It is a write like any other: a kid-locked screen answers 423 (the platform's lock, no special type), and a screen should not call it while locked (the dot stays until the person looks from a screen that is not locked). Every refusal is a flat 403 whose type is never `parent_needed`, so a screen never brings up the PIN pad for it: a sibling, a parent, a parent with a PIN on the write, the bare wall and any token. The route is `CapWall`, which the gate never answers `parent_needed`, and `kit.OnlyOwner` refuses with the plain 403.

**Kept.** A daily job (`log.purge`) deletes entries older than 30 days, at most 5000 a run. The 30 days is a constant (`kit.LogKeep`) until the household settings carry it. A person removed takes their log with them; one who did something for another is kept as nobody.

### Themes

Which theme the wall is drawn with is the server's answer, so every screen agrees:

```
GET /api/v1/themes
{ "active": "christmas", "shown": "",
  "themes": [ { "key": "everyday", "isCustom": false },
              { "key": "christmas", "isCustom": false, "run": { "from": { "month": 12, "day": 1 }, "to": { "month": 1, "day": 1 } } },
              { "key": "custom-3", "isCustom": true, "name": "Our winter", "copiedFrom": "christmas",
                "look": { "ground": "#eef6ee", "primary": [ten shades], "accent": [ten], "active": [ten],
                          "banner": { "fill": [ten], "greeting": "Happy holidays" }, "decoration": "lights" } } ] }
```

- `active` is the one a parent is showing (`shown`), else the first whose run today is in, else `everyday`.
- A run is the same days every year, both included, and may cross the new year. `PUT` and `DELETE /themes/{key}/run` set and stop it; Everyday has none.
- `PUT /themes/shown` picks a theme over the dates and `DELETE /themes/shown` hands the choice back.
- The presets are `themes.Keys`, held equal to the design system's presets by a test, and their look is the design system's: it is never on the wire.
- A custom theme is a preset a parent copied and changed. Its key is `custom-<n>`, never a preset's, and its `look` is on the wire in the shape of a `WallPreset` (`web/src/shared/ds/theme/presets.ts`): every color `#rrggbb` in lowercase, each ten-shade color palest first. `POST /themes` copies (`copiedFrom`, `name`, `look`: the preset's look as the screen copied it), `PUT /themes/{key}` replaces the name and look whole, `DELETE /themes/{key}` removes it. A household has at most 12. A name or greeting holding a control or invisible format character (NUL, a newline, a bidi override) is refused, a name may not be a preset's name or key, and two never share a name, whatever the case.
- The server holds a custom theme legible when it is written, by the rules the design system's test holds the presets to (`internal/themes/legible.go`, contrast at least 4.5 to 1, what is on at least 60 degrees from red, coral, yellow and the accent). A look that fails is a 422 naming the pair: "The active color is too faint on the page." Deleting one that runs by date or is shown now is a 409 saying which. A delete locks the row before it looks, and a pick or a run locks it before it writes, so the two never both land.
- Every change needs a parent and publishes `theme.changed` on the `themes` topic. The day job publishes the same topic at local midnight, which is how a run begins and ends by itself.

## 7. What a module's service can bring

A module's backend is one or more services, listed under the module in `modules.New`. A service says what it brings by what it implements; nothing else lists it.

| Implement | To bring |
|---|---|
| `Routes(api huma.API)` | endpoints, served under the module and off when it is off |
| `Jobs() []worker.Job` | background jobs, which skip their runs while the module is off |
| `Start(ctx) error`, `Stop(ctx) error` | what it does when its module comes on and goes off: at boot, at shutdown, and the moment a parent flips the switch. The log names each (`starting module module=goals`) |
| `Seed(ctx, *seed.Env) error` | sample rows for `make seed`, through the store only |
| `Handle(ctx, events.Event) error` | every event, before the screens hear it |
| `Integrations() []home.Integration` | the outside systems it uses, shown in Admin and reached with `kit.Connect`; one that declares a `Sync` gets its job, log and failure notice from the platform (`docs/integrations.md`) |
| `GoalOffers() []home.GoalOffer` | things that can become goals, and the numbers for them (`docs/building-a-module.md`, "Offering something as a goal"; the seam is `docs/goals/architecture/04-plugin-seam.md`) |
| `home.TodoSource` | things for people to do, in the shared list and the left counts |
| `home.DateContributor` | dates on the calendar (`kind` `travel`, `special_date`, `goal` or `project`). A date may name the page a tap opens (`home.Event.Page`): one of its module's own pages with no parameter, one with a single `:id` filled with a whole number (`/people/7` for `/people/:id`, kept when the reader may open that page: the module sends only dates the reader may see, so what the number names is already theirs; the number must be the date's own thing, which the server does not check), or the page of a board it holds (`BoardsKit.Page(key)`, the route `kit.MadeBoardPage`). The platform sends it as `page` on `CalendarEvent`, `DayItem` and `PlanItem` only when the reader may open it, by the answers `GET /modules` and `GET /boards/{key}` give; anything else is left out. A stored event has no page |
| `home.DinnerPlanner` | plans a night's dinner inside the caller's transaction (`PlanNightTx`), taking the date and nothing that names the asker; the night is titled in Meals' own words; Meals answers it, Projects asks, and a switched-off Meals answers `off` |
| `home.EventSource`, `WeatherSource`, `DinnerSource`, `ChoreSource`, `YearSource` | what Today and the other shared screens read |

A service is built from `home.Deps` (the store, the clock, the bus, the logger, the secrets for outside systems) and reads other modules only through `deps.Src`, never by importing them.

### Outputs: numbers a tile can follow

An output is a number a module gives (`home.Output`, its label and its `Number`); every goal offer is one, and `Outputs() []home.Output` adds those that are not. The platform answers for every output, so a module writes no route for them.

`GET /outputs` (any reader, a bare wall included) is the picker's list: `{"outputs": [...]}`, each with `key`, `module`, `label`, `blurb`, `kind` (`number`), `for` (`household`, `people`), `isParentsOnly`, `unit` (as `GET /goal-types` sends it), `shape` (`total` or `level`), `windows` (`today`, `week`, `month`, `year` for a total, none for a level), `isByDay` (true for a total the platform adds up from its `Read`, with no `Now` of its own: it can answer a week or a month day by day) and `fields` (`key`, `label`, `help`, `kind`, `isRequired`, `choices`). An output of a module that is off is left out, and so is one whose outside system is not connected. One that is `ParentsOnly` is sent to a parent alone. Each field's choices are what this reader may see: the module cuts them itself, and the platform asks again of each choice that names a thing (`kit.Listed`, then `Sight.Can` with the thing's own open default), so a slip in a module shows nobody what is hidden from them. It is not for parents only, because a person may arrange their own page.

An output with a number per person (`for` holds `people`) also sends `personIds`: the active people, in the family's order, this reader may read it for with nothing picked, so a picker offers only them. Each is asked as `kit.MayRead` asks, in one batch for each output (`kit.MayReadEach`: the module's switch, its things and the reader's rules read once), so `GET /outputs/read` answers each listed person and no one else. A person set inactive or removed is never listed. It is left out for a household's number, and when the reader may read it for nobody. An output for people only (`for` has no `household`) that this reader may read for nobody is left out of the list, as a `ParentsOnly` one is; one that is for the household too stays, with no `personIds`.

For a parent the list is narrower than `kit.MayRead`: a person is listed only when every chain the output reveals for them is a chain of things the module lists (`kit.Listed`), the test anyone else already passes, so `fitness.miles` lists the people who have a Fitness thing. `GET /outputs/read` is unchanged.

A reader who may open none of a module's pages still gets its outputs, by their fixed label: the page rules decide which screens open, and the thing rules (`kit.MayRead`) decide what is read.

`GET /outputs/read` (any reader, a bare wall included) is one read for every followed number on a board. The one `ask` in the query is a JSON array of 1 to 32 `OutputAsk` (`key`, `picked`, `personId`, 0 or left out for the household's, `window` for a total, and `byDay`); `outputAsks` in `web/src/lib/outputAsks.ts` writes it. The server refuses it whole with 422 when it is over 16384 bytes (checked before it is parsed), is not one array, is empty or longer than 32, or has a field `OutputAsk` does not have. It is a GET so a locked wall reads it without a PIN. The answer is `{"answers": [...]}`, one for each ask in the order sent, each with `key`, `standing` (`ok`, `empty`, `stale`, `partial`, `failed`, `unavailable`), `name`, `unit`, `valueMilli`, `ofMilli`, `words`, `status` (`tone`, `words`), `asOf`, `detail`, `days` and `facts`. For each ask the platform finds the output, checks its module is on and the person is in the family now (one who has left is gone, as one never there), asks `kit.MayRead`, and then checks the ask fits: a total needs a window and a level takes none, a person is named only for people's numbers, and `byDay` is asked only of an output whose `isByDay` is true, over a week or a month (422 for the whole read). `Now` (`home.Number.Now`) answers the number as it stands, whatever the window. The reads run side by side, each within two seconds; one that fails, panics, runs out of time or answers out of shape (a standing not `ok`, `stale`, `empty` or `partial`, or stale without `asOf`) is `failed`, and the rest still answer. To anyone but a parent, off, gone and not theirs are one answer: `unavailable` with "This is not available." and no `reason`. A parent gets `reason` (`off` or `gone`) and a sentence that says which. An output with no `Now` is a total: `home.NowOver` adds up its module's `Read` over the window, within the same two seconds. It answers `empty` with no value when nothing was read, never a zero that looks real, and `partial` when some of what was picked has gone.

`GET /outputs/readers` (parents only; a kid and the wall get 403) tells a parent who would not see a tile that shows only when a number says so. The one `ask` in the query is one `OutputAsk` as JSON, held to the same rules as each ask of `GET /outputs/read` (16384 bytes, checked before it is parsed; no unknown field; one object, not an array; 422 through `kit.Invalid`, and 422 when the ask does not fit its output). The answer is `{"personIds": [...], "wall": bool}`: the active people, in the family's order, and whether a wall with nobody signed in, who may read it. It is not a second rule: for each person it builds the `Sight` that person would have (`kit.SeesAs` with `kit.ReaderOf`, and `kit.BareWall` for the wall) and asks `kit.MayRead`, so it equals what `GET /outputs/read` answers when asked as each of them. A `ParentsOnly` output answers the parents only and `wall` false. A module that is off, an unknown key or a person who has left is refused with 409 and the read's own sentence to a parent.

A tile's total is so far: the board read ends a window at today in the household's time, so a reading dated after today, such as a scheduled spend later this month, is not counted until its day comes. A tile sits beside day squares that end today, and the two must agree. A goal is different: it counts every reading in its period, since it asks what the whole week or month came to, and Goals does not read through `home.NowOver`.

With `byDay`, the answer also has `days`: one `{on, valueMilli}` for each day from the window's first day to today, oldest first, a day with nothing at 0. `home.NowOverByDay` makes the days and the total from the same read, so `valueMilli` is what the same ask without `byDay` answers. A total that adds amounts (`GoalCountSum`) gives the day's sum, and the days add up to `valueMilli`. One that counts days (`GoalCountDays`) gives 1000 for a day with any reading and 0 for a day with none, so the days count to `valueMilli`. `days` is sent only when `byDay` was asked and the standing is `ok`, `stale` or `partial`; an `empty`, `failed` or `unavailable` answer has none. Who may read is asked first, as for any ask, so `days` tells nobody more than the total would. The 400-day window and 5,000-reading limits hold.

With `days` comes `facts`, what the days say in words for under the day squares: `[{label, words}]`, at most one of each label in the order `weekday` (the weekday whose days add up to the most, the earlier in the week on a tie; left out when that is nothing), `week` (the last seven days against the seven before, from the fourteenth day of the window) and `biggest` (the first day with the most, as "Sun 6"; left out when the most is nothing). The platform works them out once, `home.DayFactsOf`, and the output's module gives the words, `home.Number.DayWords`; an output that gives none has the platform's (`home.DefaultDayWords`: "Most on Sundays", "Less than last week", "More than last week", "Same as last week", "Top day: Sun 6"). `facts` is left out when there are no days or nothing to say. They ride on the days, so they tell nobody more than the days do. `GET /money/budget` sends the same facts for its Spending as `spendingFacts`, in Money's words, worked out from each day's `percent` and never from an amount, so a reader sent only shares learns nothing more.

With an output that has `Months` (`home.Number.Months`), an answer that is not empty also has `months`: one `{month, valueMilli}` for each month kept, oldest first, this month last. Who may read it is asked first, as for the value. A choice in `fields` may carry `tag`, a word the picker groups or labels by: Money's categories say `pot` or `limit`.

**Old links, kept for good.** A tile saved before outputs follows a plain string (`money.category.<ref>`, `money.flow`). An output that understood such a string says so in `home.Output.OldLink`, and `home.ResolveOldLink` turns it into the ask it stands for, in one place: `GET /outputs/read` takes the string as `key` with nothing picked and answers exactly as the new ask would (the answer's `key` is the string as sent), and the uses endpoints count such a tile as the new ask. A string no output takes is gone. Saved boards are never rewritten and nothing migrates them, so this resolver is not leftover code: it stays as long as a board may hold an old link. Money's are `oldShareLink` and `oldFlowLink` in `internal/money/shares.go`.

### A tile that starts a row: `isRowStart`

A board tile may carry `isRowStart` (`PUT /boards/{key}`, sent back by `GET /boards/{key}`), a boolean left out when false. It says this tile begins a row: the tiles before it are packed as before and nothing after it moves up into space left before it. On the first tile it means nothing and is saved as false, quietly. It is stored in `board_items.starts_row`. Who may set it is who may arrange the board. A layout with none reads exactly as it did. The flag belongs to its tile: a tile a reader is not sent (`showWhen`, visibility) takes its flag with it, and the next tile does not inherit it.

### A tile shown by a number: `showWhen`

A board tile may carry `showWhen` (`PUT /boards/{key}`, sent back by `GET /boards/{key}`): `ask`, one `OutputAsk` as `GET /outputs/read` takes it, `byDay` refused; `test`, `over` or `under` `valueMilli` (in thousandths of the output's unit, required for these two and refused for the others), `attention` (the number's status asks for attention; only an output whose Now gives a status) or `any` (a value that is not zero); and `whileOff`, `closeUp` or `replace` with `replaceWith`, as in a tile's `schedule`. It is stored in `board_items.show_when`. Who may set one is who may arrange the board: a person on their own page, for a number they may read. A board holds at most 16 tiles with one, at most 32 distinct numbers, and one `showWhen` is at most 1024 bytes of JSON.

The save is held to the same check as a read, for every tile with one in one batched read. To anyone but a parent, every reason they may not read the number (no such output, its module off, for parents only, not theirs to read, a person gone from the family) is the one 422 for a tile they cannot add, "a tile on this board is not one you can add", the same bytes each time. Only after that is the ask held to its output, with a sentence that says what is wrong. A parent is told every reason, and may send back unchanged a `showWhen` whose number has gone or is off.

`GET /boards/{key}` sends a tile with `showWhen` only to a reader who may read its number. To anyone else the tile is left out, and the board is byte for byte the board without it; a tile in its place `whileOff` closes up instead of naming it. A save or a delete by that reader keeps it as it was. A save tells nothing new: the board's own event.

Each tile with `showWhen` that is sent comes with `shown`, on `GET /boards/{key}` and on a save's answer: `{"state": "shown" | "hidden" | "unknown", "reason"?: "off" | "gone" | "slow" | "failed"}`. It is out only (`readOnly`) and a save ignores it. Only a clear no is `hidden`. An ok or partial number is put to the test (`any` is not zero, `over` and `under` against `valueMilli`, `attention` is a status of attention or alert); an empty one is `hidden` to `any` and `unknown` to the rest; a stale one, one that failed and one not back in time are `unknown`. To a parent, a number whose module is off or whose output or person is gone is `unknown` too, with why; anyone else is not sent that tile. `reason` goes to a parent only. The board sends no number, name or status, only the state.

The server reads the number only after the reader has passed `kit.MayRead`, so nothing calls a module for a reader who may not read it. It reads with nobody signed in, as a job does, and the whole board waits at most 600 ms for its reads together: what is not back is `unknown` (`slow`), and the read goes on to fill the cache without telling anyone. The cache is in each process, 30 seconds, keyed by the output, pick, person, window, the household's date, the test and its line; it holds the state and nothing else, two readers asking at once share one read, and any event whose topic is the number's module drops that module's answers (`internal/httpapi/board_shown.go`). A number answers every reader the same (the outputs contract test reads it as the wall, a kid, another kid, a parent and nobody).

### What uses a module or a thing

`GET /modules/{id}/uses` and `GET /visibility/{thing}/uses`, for the warning before a parent switches a module off or hides a thing. Parent only, a read, 404 for an id that is not there. The answer is `{goals: [{id, title}], hiddenGoals, tiles}`.

- Goals come from the service that offers `home.GoalUser`, so the platform never reads Goals' tables. For a module they are the goals with a live source on it, each once. For a thing they are the goals whose live source's pick names the thing or one it is in (through the output's `Reveals`). Goals the asker may not see (`kit.Sees`) are counted in `hiddenGoals`, not named.
- Tiles are counted by the platform from every board, each once. For a module: tiles of its own widgets, and tiles whose settings `follow` (an output ask, or a metric key) is one of its outputs. For a thing: tiles whose `follow` reads it. A tile of the thing's own widget is not counted.
- A module that is off answers the same. Hiding a thing does not pause goals: they still use it and still show.

### The plus button

`GET /plus` (the wall, a bare one included) and `PUT /plus` (a parent; kid lock applies, no extra PIN) carry `{"actions": [{"id": "meals.grocery", "on": true}]}`: one list for the household, in its order. `PUT` replaces it whole. An `id` is what a module's manifest registers on the screen: a lower-case module id, a dot and a name, 3 to 64 characters, at most 64 entries, none twice (422). The server knows no action by name, so an id it has never seen is kept as sent. The screen ignores an id it does not have, and shows an action that is not in the list at the end, on, unless its manifest starts it off. Because `PUT` replaces the whole list, the screen must send back the entries it does not draw, in their places, such as those of a module that is switched off. The list is empty until a parent sets it. It only orders and hides: who may add each thing stays each module's own rule on its own endpoint. A change publishes `plus.changed` on the `plus` topic.

## 8. Adding an endpoint

1. **Migration.** A new numbered file. Constraints for every invariant. A Down that works with rows present.
2. **Queries.** Types and functions in the module's `queries.go` (the platform's are in `internal/store/<area>.go`), each one of the store's four helpers, as `docs/sql.md` lays out. Test them against a real database with `storetest.Open(t)`. Add a round-trip seeder for the new tables beside the migration tests (`registerRoundTrip` in `internal/store`, as `themes_test.go` does), so the test that rolls every migration down has rows in them.
3. **Wire.** Types in `internal/wire/<area>.go` with validation tags. Add them to `wire_test.go`.
4. **Routes.** For a module: a `Routes(api huma.API)` method on its service, in its own package, registering with `kit.Op`, and every write saying what it tells (`kit.Tells`, section 6). That is all; the server finds it. For the platform: `routes_<area>.go` with a `register<Area>`, added to `areas()` in `routes.go`. A new module is one entry in `modules.New`. Path parameters are fields on the input struct itself; huma does not read them from an embedded struct.
5. **Test.** One test through HTTP: the happy path, who is refused, each bad input, and what was published.
6. **Generate.** `make types` and `make openapi`. Commit `wire.ts` and `api/openapi.json` with the change.
7. **Frontend.** A read is a named hook in a `.ts` file using `api()` with the module's own keys (`keysFor`); a write is `useChange`. Drawn through `QueryState` or `WidgetTile`.
8. `make check`.

## 9. Changing an endpoint

- Adding an optional field, an endpoint or an enum value the client can ignore is free.
- Removing or renaming a field, tightening validation, or changing what a status means breaks every screen that has not reloaded. The wall is one binary serving its own frontend, so it is allowed, in one change that moves both sides, with the diff of `api/openapi.json` in review saying exactly what moved.
- `/api/v1` becomes `/api/v2` only if something outside this repository comes to depend on it.

## 10. Tasks

### A person's list

`GET /todos?date=` for a day before today is a parent's: anyone else is refused (409, `Only a parent can look at another week.`). `GET /chores?date=` answers anyone for a day in this week or the week before it, so the closed week can be read back; older and later weeks are a parent's, with the same refusal. A to-do whose person is not in `GET /people` (inactive) is left out, and such a person is taken out of `helperIds`. `GET /tasks` likewise leaves out an inactive person's tasks and clears `createdBy` and `doneBy` that name one.

`GET /todos?personId=N` also answers `list`, for the household's today only: with a `date` that is another day, `list` is left out, because the face is always today's. The list is: `left`, `overdue`, `today`, `notices` (each `{id, type, module, title, detail, level, count}`: `module` is the type's prefix, the module it came from) and `comingUp`. `left` is the number on the person's face and is always `len(overdue) + len(today)` plus the `count` of each notice. `comingUp` is open later work, up to 14 days ahead for dated things, and is not in `left`. Done to-dos are in no group. Only notices for that person that everyone is told, from a module that is switched on, count: a notice only parents are told never counts on a face, for any reader. `GET /people`'s `leftCount` comes from the same function (`home.TodoListsFor`), so the two cannot differ. A to-do carries `dueOn` where the source has a day for it (tasks, weekly chores with a weekday, one-off chores) and `givenBy` where the source records who gave it and it was not the person themselves (tasks, goals); chores record no giver. `givenBy` is left out when that person is not in `GET /people`. A done to-do of a task also carries `doneAt` (when it was ticked) and `doneBy` (who tapped: a parent who ticks for a kid is named, not the kid); chores, goals and meal prep leave both out. `doneBy`, like `givenBy`, is left out when that person is not in `GET /people`.

`GET /today/day?personId=N` is one person's day for the household's today: `{date, now, items, isMoreForParents}`. `items` are the events on that person's calendars and the family's (`isFamily`), and tonight's dinner when one is planned (`kind: dinner`, at its serve time or the household's dinner time, `isCook` when that person cooks it), all-day first and then by start. The calendar's other dates are items too, each with its own `kind`: a project's day (`project`), a trip (`travel`) and a goal's planned night (`goal`), as the calendar gives them to the same reader, so a project, trip or night the calendar hides from the reader is absent. The kinds are one list in `internal/today` (`shownKinds`). A date that covers several days, such as a trip, is on every day it covers, with the same line (`timeLabel` "All day"). Every item has `timeLabel`, the calendar's own words for when it is. Such an item carries the calendar's `page` for the same reader (a project's board, the trips page), left out when the reader may not open it. Tomorrow's plan (`GET /today/tomorrow`) takes the same kinds, and leave times come only from ordinary events. Times are in the household's zone; an event that began yesterday or runs past midnight keeps its real times and the screen clips it. The server sends `now` and times only: the screen marks what is on now and what is next, so a minute tick needs no refetch. Events come only through `home.DaySource` (Calendar), so a calendar the reader may not see is absent and `isMoreForParents` says one was. An event whose words are masked ("Busy", "Appointment") has no `link` and an `id` of `hidden-<date>-<n>`, its place among that day's hidden items, never the entry's or a hash of it. 404 for a person who is not active. The web keys it on the topics `calendar`, `meals` and `today`.

A task is a plain to-do: a title, one person, an optional day it is due and an optional note. `internal/tasks` is the module that owns them (the `me` module), and it is a to-do source with the key `task`. Its routes are `GET /tasks`, `POST /tasks`, `PATCH /tasks/{id}` and `DELETE /tasks/{id}`. Ticking one is the shared to-do route, `PUT` and `DELETE /todos/task/{id}/done`, like every source.

- **Who may add.** Somebody has to be signed in. A kid adds only for themselves; a parent adds for anyone. The made-by name is the signed-in person.
- **Who may change or remove.** The same people as add, with two more rules. A kid changes only their own tasks, and only ones they made; a task a parent made for a kid needs a parent (`kit.NeedsParent`). Only a parent moves a task to someone else.
- **Who may see.** A task is seen where its person is seen. `GET /tasks` lists the open tasks and those ticked in the last seven days that the reader may see, for the edit form. Someone who may not see a task gets the same answer as for one that is not there.
- **Refusals.** A blank title is `422` with "Give it a title." A person who is not here any more is `409`, as is one with 50 open tasks already ("That person has 50 to-dos open. Finish some first."). Changing a task that is ticked is `409` ("Un-tick it first."). Pointing a task at nobody is `422` ("Pick who it is for.").
- **Caps.** A person may have 50 open tasks. Un-ticking one is always allowed, so a person can end with more than 50 open until they finish some.
- **Events.** `tasks.added`, `tasks.changed` and `tasks.removed` tell `me`, `todos` and `people`. A tick publishes `tasks.ticked` or `tasks.unticked` on the same topics, from the source, because the to-do route tells nobody for a source.
- **How a task shows as a to-do.** An open task is a to-do on the day it is due. A task with no day is due today and stays on each day's list until it is ticked. A task whose day has passed is `late` until it is ticked, and one due later is `later`. A tick shows on the day it was ticked and is gone the next day. The list is late first, then today or no day, then later; by day, then by when it was added. Each person's tasks are one thing a parent can show or hide, under everyone's to-dos.

## 11. Meals

Recipes come from Mealie and are read-only here: `GET /meals/recipes` lists them and `GET /meals/recipes/{id}` answers one with its ingredients, steps and prep steps. Nothing writes a recipe through the API; the sync calls `meals.Upsert` and `meals.ArchiveSource`, which replace what the source owns and leave the cook and the prep steps alone.

`PUT /meals/recipes/{id}/ours` is the one write: `{cookPersonId?, prep: [{text, daysBefore, atTime?}]}`, a parent's (CapParent: a bare wall answers 403 `parent_needed`, `X-Parent-Pin` is accepted). It replaces all that is ours on the recipe: what the body leaves out is cleared, and the prep steps get new ids. `text` is 1 to 200 characters (control and invisible characters are dropped), `daysBefore` 0 to 14, `atTime` is `HH:MM`, at most 10 steps. It answers the whole recipe and tells `meals`. 404 for a recipe that is unknown or archived; 422 for a cook who is not an active person. Steps already copied onto planned days are not changed. The cook and the prep are the family's: `GET /meals/recipes/{id}` sends them to every reader, a kid and a bare wall too.

- **Quantities are text and an absent one means the line does not scale.** An ingredient with no quantity has the field absent, never an empty string, and its words are in `name` and `text`. A client never does arithmetic on the quantity text: to scale, it asks the server with `?servings=N`, which scales only the ingredients that have a quantity. `servings` in the answer is the N asked and `baseServings` is the recipe's own; without the query they are equal. A recipe Mealie gives no servings for has `servings` and `baseServings` left out (never a 1 that stands for not known); `?servings=N` on it changes no amount. A scaled quantity is exact in thousandths and rounded toward zero to three decimals: a third of a cup, 0.333, halved is 0.166.
- **Caps.** The sync refuses a recipe, whole, with more than 60 ingredients or 40 steps, and a new one past 500 recipes. A prep step is a parent's own, at most 10 per recipe.

### A recipe's picture

`photoUrl` is on every recipe (the list and the one), and on a plan day that has a recipe with a picture, and left out otherwise. It is a same-origin path under `/api/v1`: `/api/v1/meals/recipes/{id}/image?size=card&v={token}`. The recipe itself (`GET /meals/recipes/{id}`) also has `photoFullUrl`, the same route with `size=full` and the same `v`. A screen uses the addresses as sent and never edits one; list rows and plan days carry `photoUrl` only. The token is in it, so a new picture is a new address and a copy may be kept for good.

`GET /meals/recipes/{id}/image` answers the picture as `image/jpeg` or `image/webp`. Any enrolled screen may ask, the same readers as the recipe. 404, with the same body, for a recipe that is unknown, archived or has no picture, and when the picture could not be fetched and none is kept. `size` is `card` (the default) or `full`; anything else is 422. No other query is read: `v` only makes the address.

- **The token.** Mealie's `image` field, a short token that Mealie changes when the picture is replaced, read by the sync (the list row's, and the recipe's own, which is what is stored). A recipe whose token changed is read again even if its `updatedAt` did not. Mealie's "none", "null" and "unknown" and any token that is not letters, digits, `_` or `-` of at most 64 characters count as no picture.
- **Sizes.** Mealie makes three files for a recipe: `original.webp`, `min-original.webp` (about 600 pixels wide) and `tiny-original.webp`. `card` is `min-original` and `full` is `original`; `tiny` is not used. Nothing is resized here. Each size is its own fetch and its own kept row, each under the cap. `full` is the best size we hold, not a promise of the original: when Mealie's original is over the cap, missing or not a JPEG or WebP by its first bytes, `full` answers the card's bytes (its `Content-Type` and `ETag` are the card's), so the swap always gets a picture. Only a recipe with no usable picture at all is 404. Such an answer is cached for a minute, not for good, so a later good original is seen.
- **Where the bytes come from.** `{Mealie address}/api/media/recipes/{source id}/images/{file}` through the connection, with the token as a bearer. The id is our own stored value and only one shaped like a UUID is put in the path. Fetched on the first ask of a size, never by the sync, and again only when the recipe's token no longer matches the kept copy. Mealie sends WebP; a JPEG is taken too. What the bytes are is decided by their first bytes only (`FF D8 FF`, or `RIFF`, four bytes, `WEBP`), never by what Mealie says; at most 2 MiB; anything else is refused and nothing is kept.
- **Mealie down.** A kept copy under the current token is served without asking. A kept copy under an older token is served until a fetch works (a replaced picture is kept until then; one taken off is deleted by the sync). With none, 404. A failed fetch is not tried again for ten minutes (by recipe, token and size, in memory), and two asks at once make one call.
- **Headers.** `Content-Type` from the bytes, `ETag` from the recipe, size and token, `X-Content-Type-Options: nosniff`. `Cache-Control` is `private, max-age=31536000, immutable` for a copy under the current token and `private, max-age=60` for an older one served while Mealie is out of reach. `If-None-Match` with the ETag answers 304.
- **Seeded builds.** `make seed` keeps a drawn picture, both sizes, for five of the six sample dinners under the token the stand-in Mealie gives them, so they travel this route with Mealie not running.

### The plan

One dinner a day. `GET /meals/plan?from=YYYY-MM-DD&to=YYYY-MM-DD` (both required, `to` not before `from`, at most 42 days, else 422; any enrolled screen) answers `{days: [...]}` with one entry for every date in the range, in order. A day with no dinner is `{date, planned: false, toBuy: {count: 0}, prep: []}`.

- **A planned day's `title` is always there.** For a day with a recipe it is the recipe's title, copied onto the day when it was planned, so a screen never shows an id. When the sync renames the recipe it renames the days from today on that still use it; earlier days keep the name they were eaten under. When the recipe is archived or gone the day keeps its title and loses `recipeId`: the answer stays whole. `note` is the card's second line, empty (left out) when there is none.
- **Which value is the day's own and which is a fallback.** `cookPersonId` is the day's cook if one was set, else the recipe's usual cook. `serveTime` (HH:MM, household zone) is the day's if set, else the household's dinner time setting. `servings` is the day's, else the recipe's (left out for a free-title day). `totalMin` is the recipe's prep plus cook minutes, left out for a day with no recipe, a recipe that is gone or a sum of 0.
- **`toBuy` and `prep`.** `toBuy` is `{count, firstName?}`. `prep` is the day's get-ahead steps, `{id, text, doOn, atTime?, personId?, doneAt?}`: `id` is the to-do's id, `doOn` the day to do it, `personId` who it is for (see below), `doneAt` when it was ticked.
- **Names are cleaned.** The free text of Meals (a stock name, a plan day's title and note) loses control characters, NUL and format characters such as a bidi override, then is trimmed. A name or title that is empty after that is 422 with the route's own sentence, never a 500.
- **Copy a week** is `POST /meals/plan/copy` with `{fromMonday, toMonday}` (both Mondays, different weeks, the target inside the days a dinner may be planned, else 422). Each dinner of the source week lands on the same weekday of the target: recipe (its title alone when the recipe is gone), cook, time, servings and note. A target day that already has a dinner is left as it is. The recipe's prep steps come fresh and unticked; no tick or given person is copied, and the grocery list is not written. 422 when the source week has no dinners. Answers `{days: [the seven target days as the read sends them], copiedDays: [dates filled, [] when none]}`. A parent only; tells `meals`, `today`, `todos` and `people`.
- **Writes are a parent's.** `PUT /meals/plan/{date}` takes `{recipeId | title (exactly one), cookPersonId?, serveTime?, servings?, note?}`, sets or replaces the whole day (what the body leaves out is cleared) and answers the day. 422 for both or neither of `recipeId` and `title`, a recipe that is archived or unknown, a cook who is not a person, a date more than a year ahead or more than 60 days back. `PUT /meals/plan/{date}/servings` takes `{servings: 1..200}`, sets only that column of an existing day (404 when no dinner is planned that date, 422 outside the range or for a date outside the day's window) and answers the day as the read sends it; a parent only, as the day is. `DELETE /meals/plan/{date}` answers 204 whether or not the day was planned. Both tell `meals` and `today`, record who did it, and at a bare wall answer 403 `parent_needed`; `X-Parent-Pin` on the one write is accepted and the day is credited to that parent.

### A recipe to the list

`POST /meals/groceries/from-recipe` takes `{recipeId, date?, servings?, ingredientIds?}` and answers 200 `{items, unscaled}`. Any enrolled screen may add (the person signed in is `addedBy`); it tells `meals` and `today`.

- **What is added.** Every ingredient, or only the ones in `ingredientIds` (1 to 60, each once; left out means all). Each goes on the list as any add does: an open item with the same name and unit (case and space ignored) grows by the amount, otherwise a new item is made with the recipe and `date` as its `recipeId` and `forDate`. An item already on the list keeps its own day and recipe. A line with no name is added under its own text, cut to 80 characters. Adding the same recipe twice adds its amounts twice; `items` are the items as they are now, so the screen shows the totals.
- **Amounts never guess.** A different unit, or none, is a separate item. A line kept as written has no amount and no unit, so it joins an open item of that name with no unit and changes nothing about its amount.
- **Servings.** `servings` (1 to 200) scales the amounts that were read as numbers, by `servings` over the recipe's own, rounded to the nearest thousandth and to a whole number when that is a thousandth away (1/3 kept as 0.333 for 4 is 0.5 for 6). Lines kept as written are added as they are, and `unscaled` names them when `servings` differs from the recipe's; it is empty otherwise. `servings` equal to the recipe's own keeps every amount exact. A recipe that does not say how many it serves (`servings` left out of the recipe) answers 422 "This recipe does not say how many it serves." when `servings` is set and adds nothing; with `servings` left out it adds every line as written. A recipe with no ingredients answers 200 with empty `items`.
- **Ids do not outlive a sync.** The source replaces a recipe whole, so its ingredient ids change. An id the recipe does not have answers 409 `This recipe changed. Reload it and pick again.` and nothing is added; the screen reads the recipe again. Nothing stores an ingredient id: the list keeps a name and the recipe's id.
- **Refusals.** 404 for a recipe that is unknown or archived; 409 when the add would pass the list's 200 open items (nothing is added); 422 for a bad `date`, `servings` outside 1 to 200, or `ingredientIds` that is an empty list or past 60. The add is one transaction under the list's lock, so adds at once never make a second open item of one name.

### Stock

What is in the house, ours and never Mealie's: the recipe sync does not read or write it. Any enrolled screen reads and counts it, a signed-in kid included.

- `GET /meals/stock` answers `{items: [{id, name, place, count, isMeal}]}` by name. `place` is `Freezer`, `Fridge` or `Pantry`. A row is never at zero: it is deleted when it gets there.
- `POST /meals/stock` takes `{name, place?, count?, isMeal?}` (Freezer, 1, false when left out) and answers 201 with the row. A name that is there already (case and the space around it ignored) gains the count, up to 999, and answers 200 with that row; its place and `isMeal` stay as they were.
- `PUT /meals/stock/{id}/count` takes `{by}`, from -999 to 999 and never 0 (422), and answers 200 with the row. When the count reaches zero or below the row is deleted and the answer is the row with `count` 0; the next read does not have it. The row is locked for the change, so two "use one" taps at once on the last one give 200 with count 0 and then 404, never a negative count.
- Writes tell `meals`. There is no route to change a name, place or flag after adding; a screen that needs one adds a PATCH.

## 12. Movies

Films come from Seerr and are kept as a cache, never the family's own data (the purge clears anything older than 150 days). Any enrolled screen reads.

### One film

`GET /movies/films/{id}` answers a `FilmDetail`: `{id, title, releaseDate?, runtimeMin?, age, certification?, posterVersion?, state, canAnswer, askedBy?, isFriday, overview?}`. `id` is TMDB's id, 1 to 2147483647 (else 422). The server sends no sentence; the screen draws the age and state words.

- **`canAnswer` is always sent.** True when the film is `waiting` and the reader may be offered Yes and Not this one (`kit.OffersParent`): a parent, or a bare enrolled screen where a parent taps a PIN. False for a kid, a token and any film that is not waiting.
- **Where it comes from.** The kept row when its details are under 7 days old, else Seerr's `/movie/{id}`, which is stored. `certification` and `age` come from `AgeOf` (the US rating; G is `everyone`, PG is `sevenUp`, anything else, no rating and any adult film is `grownUps`). Two first reads of one film ask Seerr once and make one row.
- **`state` is only what Seerr's media status says, for now.** Media status 5 is `home`; 2 (pending) and 3 (processing) are `coming`; anything else, a film with no `mediaInfo` and a number nobody knows included, is `available`. `waiting`, `declined` and `askedBy` come with the requests job, and `isFriday` is `false` until the Friday job. The status is kept on `movie_films.media_status` and is changed only by a detail read, never by a list.
- **Who sees it.** The reader's sight on the film's age (`movies.films`, `.sevenup`, `.grownups`). A film the reader may not see answers 404, with the same body as an id nobody knows. A parent sees every film.
- **When Seerr cannot answer.** With a kept row, the row is answered however old it is. With none, 404, and nothing is stored. An id Seerr does not know is 404 and is not stored. After a failed ask for a film, Seerr is not asked again about it for 10 minutes (memory only).

### A shelf: New releases

`GET /movies/films?shelf=new&limit=` answers `{films, kept, syncedAt?}`: `films` are `Film`s (as in One film, without `overview`), `kept` says some were left out for this reader, `syncedAt` is when the shelf was last read from Seerr. `shelf` is `new`, `home`, `coming` or `waiting` (see At home and on its way); `limit` is 1 to 100, default 20 (else 422), and counts films the reader may see.

- **What is on it.** Up to 40 films: the films released in the last 42 days by popularity (`/discover/movies` with a release window, `sortBy=popularity.desc`), then the coming ones soonest first (`/discover/movies/upcoming`). Two pages of each list at most, so a run makes at most 4 list calls. A film in both is listed once.
- **When it is read.** The Seerr `Sync`, every 6 hours, or at once from Admin. Each film is kept with the title, date, poster path and media status the list gives. A film with no details yet, or details older than 30 days, is read from `/movie/{id}` for its certification, at most 20 a run (never-read first). Until it is read a film has no age and is for grown-ups. A film Seerr will not detail does not hold up the run; when no detail can be read at all the run fails.
- **The order.** `movie_shelf_films` (`shelf_key`, `position`, `tmdb_key`) holds it, with `movie_shelves.synced_at`. A run replaces the whole shelf at its end, so a film that left Seerr's lists leaves the shelf and its `movie_films` row stays for the purge. A failed run leaves the last shelf and its `syncedAt`.
- **Who sees it.** Only films the reader's sight allows (as One film); a parent sees all.
- **Not set up.** Seerr not set up, or never read: `films` is empty and `syncedAt` is left out, never an error. Posters are fetched on first ask through the poster route, never by the Sync.
- **Seeded builds.** `make seed` writes seven sample films, their drawn posters and the shelf the same way the Sync does. The first successful Sync replaces the shelf and deletes sample films that are not on it.


### At home and on its way

`GET /movies/films?shelf=home|coming|waiting&limit=` answers the same `{films, kept, syncedAt?}` from what Seerr's requests last said, with no call to Seerr. Only films the reader may see are sent, cut before `limit`, with no totals. `home` is ready to watch (by title), `coming` is approved or being fetched, `waiting` is asked for and waits for a yes in Seerr (both newest change first). Each film's `state` is `home`, `coming`, `waiting` or `declined` for a film in a set (declined has no shelf) and `available` for any other film once the requests have been read, on every route that sends a `Film`. `askedBy` is the person who asked at the wall (from `POST /movies/films/{id}/ask`), else, for a request made in Seerr, the person a parent mapped that Seerr user to (see "Who a Seerr user is"); it is absent for an ask from a bare wall. A film asked for in Seerr by an unmapped user shows no one: the server sends no Seerr name for the user. A wall's own ask keeps its asker whatever the mapping says. `seerrStatus` (`pendingApproval`, `approved`, `declined`, `failed`) is on a film that has a request, and left out for one that has none. `failed` goes only to a parent: a kid, a visitor or a bare wall gets `approved` for it, with the same `state` (`coming`) as the parent.

- **The Sync.** The one Sync on `seerr` now runs every 5 minutes. Each run reads `GET /request?take=100&filter=all&mediaType=movie&sort=modified`, at most 10 pages (1,000 requests). The films at home are `GET /media?filter=available`, at most 10 pages, once an hour (a run in between carries the last list over, and adds a request that completed). New releases is read when it is 6 hours old. A film asked for twice is the one furthest along (home, coming, waiting, declined). Request status 1 is waiting, 2 and 4 coming, 3 declined, 5 or media status 5 home; any other number is left out. A film with no row is read in full first, at most 40 a run, and kept films are read again every 30 days, so a held film stays inside the cache limit. A film with no row yet is left out of the sets until it is read.
- **The swap.** `movie_seerr_films` (`tmdb_key`, `state`, `seerr_status`, `asked_seerr_user`, `position`, `seerr_request`) is replaced in one transaction with the read times in `movie_shelves` (`home`, `coming`, `waiting`). `movie_seerr_unread` holds the library films not yet read in full, so each five minute run reads the next 40 and a library fills at 40 films a run, without waiting for the hourly library read. A list cut by the page bound (10 pages of 100) says so in the Sync's summary ("Read N of M ...; the rest is cut."). A library film whose full read fails keeps an attempt count there (`attempts`, `tried_at`): untried films are read first, then retries, and after 3 failed tries it is parked, read again only on a run that read the library and at most hourly; the Sync's summary says how many are parked. A failed run, or Seerr down, leaves the last sets. A film leaving Seerr's lists leaves the sets and its `movie_films` row stays for the purge.
- **What is an outage.** Only the lists. The Sync reads the requests and the library first; if either fails, the run fails, nothing is counted and the last sets stay. A run that gets past the lists is never an outage, even when every film read after it fails: Seerr answered, so the failure is the films' or Seerr's film details, and the Sync returns no error for it.
- **Who is counted.** A failed film read counts against its film when the reads that worked (a plain "no such film" included) outnumber the ones that failed with no answer. When every read failed and none was answered, the lists cannot say whether the films are bad or film details fail for all, so up to three kept films that did not fail are read as a probe. If one reads, details work and the failures count. If none reads, or there is none to try, nobody is counted that run. The three probes share one deadline of 15 seconds (the Sync runs every 5 minutes and one call is cut off at 10 seconds): a probe cut off counts as did not read.
- **When a film parks and returns.** A film is parked after 3 counted failed reads. A parked film is read again only once a day, and never takes a slot from a film not yet tried. When a later read works the film is kept, its failed-read count goes and it is on its shelf again. A film that fails while nobody is counted keeps its count and is tried after the untried ones.
- **The notice.** A request Seerr says failed raises `movies.failed` for parents (subject: the film's id) on every run, and it is cleared when the request is no longer failed.
- **The ready notice.** A film that was `waiting` or `coming` at the last Sync and is `home` now raises `movies.ready` (kind `event`, subject: the film's id, title "Toy Story is ready to watch") for the person who asked and the parents. With no known person it goes to the parents alone when the film was asked for on the dashboard (a bare wall), and to nobody when it was not (asked in Seerr by a user mapped to no one). Only the change tells: a film already at home when first read, and a seeded film, tell nobody. An asker who may not see a film of that age (the visibility rules, read when it is raised; an unknown age is Grown-ups) is not named: it goes to the parents alone. It is never cleared, so a dismissal stands. A phone is told only "A film is ready".
- **Seeded builds.** `make seed` also writes six films into the sets, with drawn posters. The first real Sync replaces them.

### Asking

`POST /movies/films/{id}/ask` (no body) asks Seerr for a film and answers the film (`FilmDetail`) as it now stands: `state` `waiting`, `seerrStatus` `pendingApproval`, `askedBy` the asker. The ask waits for approval in Seerr: a parent approves or declines it there and the Sync reads that back within 5 minutes (`coming`, or `declined`). A parent says yes or no with the routes in "Saying yes or no".

- **Who may ask.** Anyone at an enrolled screen: a parent, a kid by PIN or face, and a bare wall with nobody signed in. A service token may not (403), and a screen that is not enrolled is 401. The film must be one the asker may see (the same cut as `GET /movies/films/{id}`): a kid asking by id for a grown-ups or unknown-age film gets 404, the same as for an id nobody knows.
- **Who it is filed as.** Seerr sees a shared user, picked by a parent in Admin: `request_user_id` (grown-ups' asks) and `kids_request_user_id` (asks from a kid or a bare wall; the grown-ups' user when it is not set). A parent's ask is never filed as the kids' user, so with only the kids' user set a parent's ask is refused. The request is `POST /request {mediaType: "movie", mediaId, is4k: false}` with the key and `X-API-User` set to that user's id: a plain user's request waits for approval (an administrator's would not). Both settings are choice fields: `GET /integrations/seerr/fields/{field}/choices` lists Seerr's users whose own requests wait (not an administrator, and without manage requests, auto approve or auto approve movies: the rights that approve a plain movie request), by display name else user name (never an email; "User N" when neither is usable), and a save checks the id against that list (422 "That Seerr user approves its own requests. Pick one whose requests wait." for such a user).
- **Who asked.** `askedBy` is the person of the session (`kit.Actor`), kept in `movie_asks` (`tmdb_key`, `person_id` null for a bare wall, `asked_at`, `seerr_request`); the body is not read. Seerr's request id is also kept on `movie_seerr_films.seerr_request`, from the ask and from every request the Sync reads, so a parent's yes or no (a later change) can approve or decline that request by its id. The filing step is `fileRequest`, apart from `keepAsk`, which records who asked. The film is written into the waiting set at once, and the next Sync keeps it there from Seerr's list.
- **Asking again.** For a film already `waiting`, `coming` or `home` nothing is sent and nothing changes: the answer is the film. A declined film can be asked for again. If Seerr answers that it has the request already, the answer is the film as kept.
- **Refusals** (409 with a sentence a screen shows, nothing kept): "Asking is not set up. A parent sets it up in Admin." (no request user for this asker), "Seerr is not connected. A parent connects it in Admin.", "Seerr would not take the ask. A parent checks it in Admin." (Seerr refused the user). Seerr down is 502 "The outside service did not answer. Try again in a moment.", a key it turned away is 502 "It needs connecting again, under Admin, Integrations." Nothing Seerr said is repeated.
- **The allowance.** Each person, or each bare wall, may ask for 5 films an hour and the house for 15 (token buckets on the platform clock, refilled evenly): past them the answer is 429 "You can ask for 5 films an hour. Try again in a few minutes." or "The house can ask for 15 films an hour. Try again in a few minutes." An ask that fails still spends one; a repeat for a film already asked for does not.
- **The notice.** An ask that waits raises `movies.waiting` for parents (subject: the film's id, title "Fi asked for Toy Story", "Someone asked for ..." from a bare wall). The Sync clears it when the film is no longer waiting. When Seerr answers an ask as already approved (the request user was given rights after it was picked), the film keeps its true state, the log gets a warning, and parents get a `movies.selfApproved` notice ("Seerr approved an ask on its own. Check who files asks in Admin.") whose subject is the film's id: asking for one film again changes that notice, and a parent who dismissed it is still told of the next film.
- **The hint.** An integration may give `Hint` (context, settings and state in, one fixed sentence out, no outside call, no secret; it may read what is kept); `GET /integrations` sends it as `setupHint`, left out when empty, to parents like the rest of that answer. Seerr's is "Asking is not set up. Pick who files asks." while it is connected and `request_user_id` is empty; when that is set and a sync has read Seerr through and kept no film, "Connected. Seerr shows this key no films." (the asking one wins when both apply). Immich's, when connected and a sync found the album and kept no photo, is "Connected. That album has no photos." Both need a sync that succeeded: a check alone never gives them.

- **A save checks it.** `PUT /integrations/{key}` (when a key is sent or an address field changes) and `PUT` and `DELETE /integrations/{key}/secrets/{name}` run the integration's check once the save is committed, never inside the transaction or under the row lock, with the request's context and a bound of 8 seconds, through the same code and the same limit as `POST /integrations/{key}/test`. The save stands whatever the check finds: the answer is the integration as `GET /integrations` gives it, so `state`, `failureKind` and `failure` say what was found (`wrong_key`, `unreachable`, ...). When a test began under 5 seconds before, or one is running, no check is run and the answer is the kept state, never a 429. A save that changes neither a key nor an address runs no check.
- **Tells and log.** Tells `movies.asked` on topics `movies` and `notices`. Each ask is in Admin, Logs ("Asked Seerr for ...").


### Who a Seerr user is

`GET /movies/seerr-users` answers `{users: [{id, name, personId?}]}`: Seerr's users by name (at most 500, read through the Seerr connection, never on a kid's path), each with the person a parent mapped it to. `name` is plain text, never an email address ("User N" when none is usable). `PUT /movies/seerr-users/{id}` with `{personId: N}` maps the user to a person, `{personId: null}` clears it, and answers the user as above. Any user Seerr lists may be mapped, an administrator included: this shows a face, it does not file anything. A person may have several Seerr users; a Seerr user has one person.

- **Who.** Parents only (403 for a kid, a bare wall and a token). A plain parent write: no PIN. Nothing here reaches a kid: `askedBy` on a film is a person id, shown to whoever sees the film, and no Seerr user id or address is ever sent on a film.
- **Errors.** 422 when Seerr does not list the user or the person is not an active member of the family; 409 with a sentence when Seerr is not connected; 502 when it did not answer.
- **When it shows.** The mirror keeps the Seerr user of each request beside the film, and the mapping is joined when a film is read: a change shows on the next read, with no wait for the Sync. Removing a person removes their mappings.
- **Tells.** `movies.mapped` on topic `movies`.

### Saying yes or no

`POST /movies/films/{id}/yes` and `POST /movies/films/{id}/no` (no body) approve or decline a waiting film's request in Seerr (`POST /request/{id}/approve` and `/decline`, with the wall's own key and no `X-API-User`, so the key's identity approves). The answer is the film (`FilmDetail`) as Seerr now says it, at once, not after the Sync: yes is `coming` with `seerrStatus` `approved`, no is `declined` with `seerrStatus` `declined`. `askedBy` is kept.

- **Who may.** A parent with a typed PIN behind it: the routes are `kit.NeedsPIN` on a parent route, so the platform gate asks `kit.PINSuffices` (a parent signed in by PIN, a PIN accepted on this request, or a parent signed in through the household's sign-in), the same rule as the key writes, with no second copy. A kid and a bare wall without the PIN get the `parent_needed` 403, a service token (any scope) a plain 403, a screen that is not enrolled 401. A film the reader may not see is 404.
- **Which request.** The Seerr request id stored with the ask (`movie_asks`, `movie_seerr_films.seerr_request`), which the Sync also keeps for requests filed in Seerr itself. No migration. A waiting film with no request id (a seeded one) is 409 "Seerr has no request to answer for this film. A parent opens Seerr."
- **Not waiting.** A film that is not `waiting` is answered with its state and no call to Seerr.
- **Already answered in Seerr.** Seerr answers 409 for a request that is not pending. That is not an error: the request is read again (`GET /request/{id}`) and the film answers with its real state (`coming`, `declined`, or `available` when Seerr has no such request any more, on a 404). Nothing is said to the log as ours.
- **Two at once.** One call to Seerr per film at a time (an in-memory lock per film id, dropped when nobody waits on it, so it never grows). The second finds the film answered and answers it, with no call. A Sync that read Seerr before the answer and writes after it can show `waiting` again for up to 5 minutes; saying yes or no again then reads Seerr's real answer and mends it.
- **Refusals** (nothing changed): 409 "Seerr is not connected. A parent connects it in Admin."; 409 "Seerr would not take the answer. A parent checks the connection in Admin." (Seerr said 400, 401 or 403, for example the key cannot manage requests); 502 "The outside service did not answer. Try again in a moment." when Seerr did not answer. No Seerr text is sent.
- **The notice.** The film's `movies.waiting` notice is cleared at once.
- **Log and tells.** Tells `movies.answered` on topics `movies` and `notices`. Admin, Logs has "Said yes to ..." or "Said not this one to ..." with the person who did it, when this call made the answer.
- **A declined film asks again.** Seerr allows a new request for a film whose request was declined (checked in Seerr's source, `MediaRequest.request`: a duplicate is refused only when an existing request is not declined or completed; not a live run). So `POST /movies/films/{id}/ask` works on a `declined` film: it files a new request, the film is `waiting` again with `seerrStatus` `pendingApproval`, and the Sync, which keeps the request furthest along for a film, shows the new one. Until then a declined film shows `state` `declined` and `seerrStatus` `declined`, on no shelf.

`POST /movies/films/{id}/retry` (no body) asks Seerr again for a film whose request failed (`POST /request/{id}/retry`, with the wall's own key). The answer is the film as Seerr now says it: `coming` with `seerrStatus` `approved` when Seerr took it. `canRetry` on a `FilmDetail` is true only for a parent reading a failed film.

- **Who may.** The same as yes and no: a parent with a typed PIN behind it.
- **Not failed.** A film whose request has not failed is answered with its state and no call to Seerr.
- **How often.** 6 a minute for the household; the 7th is 429 "Seerr can be asked again 6 times a minute. Try again in a minute."
- **Refusals** are the same sentences as yes and no.
- **The notice.** The film's `movies.failed` notice is cleared when Seerr takes it. Admin, Logs has "Asked Seerr again for ..." with the person who did it. Tells `movies.answered` on `movies` and `notices`.

### Friday

`GET /movies/friday` answers `{on, isPicked, film?, pickedBy?}`: the film picked for the coming Friday, which is today when it is Friday in the household's zone and else the next one (so after Friday night it is next week's). `isPicked` is true when that Friday has a pick even if this reader may not see the film; then `film` and `pickedBy` are left out and no title is sent. `film` is also left out, and `isPicked` is false, once the film is no longer at home. `pickedBy` is left out when that person was removed or is not active.

`PUT /movies/friday {filmId, personId}` picks the film and answers the same body. Anyone at an enrolled screen may pick, a bare wall included, naming who is picking; a signed-in kid may name only themselves (403, `kit.ActFor`) and a service token may not (403). 404 for a film the reader may not see or nobody knows; 422 "Pick a film that is ready to watch and for the family." unless the film is at home and not Grown-ups; 422 "That person may not see this film. Pick another." when the person named may not see it; 409 "That person is not here any more." for an unknown or inactive person. The same film again changes nothing. A new pick logs "Picked <title> for Friday" on the picker's page and tells `movies`. There is no DELETE: a pick is changed by picking another film.

`GET /movies/films?shelf=friday` is the picker's list: exactly the films the PUT accepts for this reader (one rule, `canPick`), in the home shelf's order, paged by `limit`, with `kept` never set. It takes no `q` (422): search goes to Seerr, not the library. A person a parent picks for who may see less than the reader is a PUT refusal, not a filter.

### Search

`GET /movies/films?q=&limit=` is the same route as the shelf: with `q` it searches Seerr by title instead of reading the shelf (`shelf` may be left off). It answers the same `{films, kept, syncedAt?}`. The shelf is a list kept from the last Sync and search is live: the web waits 400 ms after typing and sends nothing under two characters, though the server takes one.

- **The text.** `q` trimmed is 1 to 80 characters with no control character, else 422. `limit` is as for the shelf but a search answers 10 films at most.
- **What it reads.** One page of Seerr's `/search`, movies only (shows and people are dropped), the first 10 films. Each is written as the Sync writes a list row (`upsertFilm`), so a film with no age yet is for grown-ups and a known age is never taken away. The films among them never read in detail are read from `/movie/{id}`, at most 10 a search, 4 at a time. They do not spend the budget for ids no row is kept for. One Seerr cannot detail stays for grown-ups.
- **Who sees it.** The cut is the reader's sight on each film's age, then `limit`, so no count or title of a hidden film is sent, only `kept`. A kid, a bare wall and a visitor never get a grown-ups film, or one whose age is unknown, by its exact title. Closing Films hides every result. A parent sees all.
- **The answer.** Seerr's order. `syncedAt` is when Seerr answered.
- **The allowance.** The house has 20 searches a minute (a bucket refilled steadily on the platform clock) and one reader waits a second between searches. Past either the answer is 429 with `rate_limited` and "Too many searches. Try again in a moment." A refused search calls nothing. A search made again inside 60 seconds, by anyone, is answered from our rows with no call and no spend, cut for its reader, with its first `syncedAt`.
- **Seerr down or not set up.** The answer is the kept films whose title contains `q` (any case), cut for the reader, `syncedAt` left out, never an error.
- **Purge.** Films a search made are `movie_films` rows like any, fetched now, so the daily purge removes them 150 days after they were last written unless a later table holds them.

### A poster

`GET /movies/films/{id}/poster` answers the poster as `image/jpeg`. 404 when the film is not kept yet (a poster is never fetched for an id nobody read the film of), not for the reader, has no poster, or the poster could not be fetched. Any query string is ignored: `?v=` (the film's `posterVersion`) only keeps a browser's copy right.

- **Where the bytes come from.** `{Seerr address}/imageproxy/tmdb/t/p/w500{poster path}` through the connection, with no key sent (the proxy needs none). The path is only the film's own row, which holds only paths of the shape `/name.jpg`. At most 2 MiB, and only if the bytes begin as a JPEG (Seerr says `image/jpg`); stored as `image/jpeg`. Fetched on the first ask and again after 30 days; if Seerr is down then, the old copy is served.
- **Headers.** `Content-Type: image/jpeg`, `ETag` from the poster path and the time it was fetched, `Cache-Control: private, max-age=86400`, `X-Content-Type-Options: nosniff`. `If-None-Match` with the ETag answers 304.
- **A failed fetch** (Seerr down, not a JPEG, too big) answers 404 and is not tried again for 10 minutes, so a broken Seerr is not hit by every tile.

## 13. Goals

### Several series in one read

`GET /goal-series?ids=3,4,5&span=period` (`list-goal-series`) answers `{goals: GoalDetail[], isMoreForParents}`: for each series asked for, what `GET /goal-series/{id}` answers for this reader, field for field, in the order asked. A test holds the two equal for every seeded series and reader.

- **ids** is 1 to 50 distinct positive ids; anything else is a 422. **span** is the single route's enum, with the same default (`period`).
- **A series that does not exist and one the reader may not see are both left out**, alike: the answer holds no count of what was asked and no error for a hidden id, so a reader cannot tell the two apart.
- **isMoreForParents is the bit `GET /goals` has**, from the same code: true when any goal in Goals was left out for this reader. It reveals only that something in Goals is hidden from them, never which series or how many, and it does not change with the ids asked, so it cannot tell a hidden id from a missing one.
- **The cost is a fixed number of statements** however many ids are asked: the links and goals are read once, the goals asked for with `id = ANY($1)`, and everything else through the same batch reads a list of goals uses. `store.DB.Statements()` counts them in a test.

### Goals that follow another module's number

A module offers numbers as goals through `home.GoalOffer` (`docs/goals/architecture/04-plugin-seam.md`). Goals keeps a goal made from one with a source (`goal_sources`, one live row per goal) and copies the module's readings into the goal's entries (origin `source`). Goals names no module: an offered type differs from another only by what its offer declares.

| Operation | Who | What |
|---|---|---|
| `GET /goal-types` | anyone | The built-in types, then each offered type while its module is on, with `module`, `fields` (`key`, `label`, `help`, `kind` one, many or switch, `isRequired`), `hand` (none or beside) and `audience` ("parents" for an offer whose goals are locked to parents, otherwise empty). An offer whose goals only parents may see (`Goal: OutputGoalLocked`, every money offer) is not listed until the platform can write that rule as the goal is made. |
| `GET /goal-types/{key}/fields/{field}/choices` | a parent | The field's choices as the module shows them to the reader: the module asks `kit.Sees` itself. 404 "That choice list is not there." for a built-in type, a switch or unknown field, or a module that is off. |
| `POST /goal-types/{key}/check` `{picked}` | a parent | What the module says of a pick: `state`, `detail`, `since`, `suggestedTargetMilli`, `openLabel`, `openUrl`. `kit.Quiet`: it writes nothing. 404 "There is no goal of that type." when the type is not offered now. |
| `POST /goals` with an offered `typeKey` and `picked` | a parent | Makes the goal and its source, then reads the source once before answering. 409 "Switch that module on to make this goal." and 409 "That goal is not ready yet." (a locked offer). 422: "Pick <label>.", "Pick one <label>.", "That goal type has no such field.", "That is not one of the choices for <label>.", "A picked value is empty or too long.", "That is too much to pick." (over 4 KiB), "That goal type does not keep a number for that.", "That goal type is not paced that way.", the module's own sentence when it cannot read the pick, and "Only a goal that follows another screen takes a pick." on a built-in type. |
| `PATCH /goals/{id}` with `picked` or `hand` | a parent | `picked` is the whole new pick, checked as on create (the same 409 and 422 sentences, bar the ones about the goal's own audience and pace) and read at once. A re-pick voids nothing before the switch day: entries the old pick fed stay. The new pick feeds from the day it is sent, and on that day the new pick owns the day: the old pick's entry for it is replaced, so nothing counts twice (the owner's answer, q442). `hand: "beside"` keeps logging by hand on a goal whose offer says the module alone keeps the number; it cannot be put back. 422 "Only a goal that follows another screen can change its pick." or "...can take entries by hand." on a goal with no source; 409 "This goal is closed." on a closed goal; 409 "Switch that module on to change this goal." when the module is off. Tells `goals.goal.changed`. |
| `GET /goals/plus` | the wall | The + list: `{items: [{goalId, trackId, title, logLabel?, valueMilli, personId?}]}`, one per number the reader may log with one tap (`POST /goals/{goalId}/entries` with `trackId` and `valueMilli`). None for a screen with nobody signed in. `PATCH` and `POST /goals` take `logLabel` (at most 24 characters, trimmed) and `isUnderPlus`; 422 "This kind of goal cannot be logged in one tap." for a goal that is not a total. |
| `GET /goals?module=<id>` | anyone | Only goals whose live source is that module's. |

**What each reader is sent.** `Goal.source` carries `offerKey`, `module`, `state` (ok, partial, missing, or paused while the module is switched off), `hand` and `lastReadAt` to anyone who may see the goal. What a parent picked is on `Goal.source.picked`, parents only; the screen reads it from there. The module's sentence (`detail`), what was picked (`picked`) and where the number is kept up (`openLabel`, `openUrl`) go to a parent only, and so does a fed entry's `detail`: each may name a thing of the module's the reader may not see there. The goal's number and its entries' values are sent as for any goal.

**A module switched off.** Nothing reads its sources and nothing is written or voided: the goal's entries stay as the last read left them, and `state` is sent as `paused` (a parent's `detail` says why; no `openUrl`). It is worked out on each read, never stored. When the module is on again the next run reads the whole range. Scoring a paused goal as of the day it stopped, keeping it off the to-do list, and skipping the days the module cannot answer for come with the seam's lifecycle (04-plugin-seam.md, P7.7).

**A fed entry is the module's.** `DELETE /goal-entries/{id}` on one is 409 "Another screen keeps this entry." for every reader who may see the goal, a parent included: the next read would write it again. It goes when the module no longer has it. Un-ticking a to-do and a list's step voids only what a tick or a step made, so neither reaches one.

**Not on `GoalType` yet.** `isAudienceLocked` and the type's own open link come with the platform's `kit.Show`, together with the locked offers they describe; until then no locked offer is listed.

**Hand entries.** An offer with `hand: none` keeps the number alone: `canLogByHand` is false, `POST /goals/{id}/entries` is 409 "This goal counts what another screen keeps.", and the goal sends no to-do. With `hand: beside` both count, and a new fed entry takes the place of the closest matching hand entry on its track and day (the earliest tick on a goal of days; otherwise the closest value within the offer's `Match`, by default the larger of one step and ten percent). That hand entry is voided with `isSuperseded`, and comes back if the fed entry goes. A live hand entry on a day a fed entry also counts is `isPossibleDuplicate`.

**The job `goals.sources`** runs each minute. An event on the topic of a module that offers goals marks it, and a run reads that module's sources over the last 35 days. A module switched on or off marks every one, and every source is read over its whole range once an hour and after Goals starts, so an older change is copied within the hour. A read takes the source's row lock, asks the module in ranges of at most 400 days, refuses a whole answer that breaks the read contract (a day or person not asked for, a ref empty, too long or given twice, two readings of a level on one day, more than 5,000 readings, an unknown state, a detail over 512 bytes), and makes the goal's fed entries match it: written once per `(source, track, ref)`, changed in place, voided when gone; entries before the first day the module can answer are never voided. A run that changed an entry publishes `goals.sources.read` on `goals`, `todos` and `people`; a run that changed an entry or failed a read is logged (`goals`, kind `sources`) with counts by offer key and never a value or a pick. A failed read writes nothing and is tried again on the next run.

### Skips, time away and the year grid

A skipped window of a goal is neither a hit nor a miss: a streak runs through it and the pace leaves it out. There are two kinds, and both are rows of `goal_skips`.

| Operation | Who | What |
|---|---|---|
| `POST /goal-skips` `{goalId, personId?, on, reason?}` | a parent | Skips the window of the goal that holds `on` (its day, week or month), past, today or to come; `personId` skips it for one owner of a goal tracked one each, left out for everyone on it. Answers 200 with the skip. 403 parent_needed for anyone else; 404 a goal the reader may not see; 409 "This goal is closed.", "That is skipped already." (a race of two answers one 200 and one 409, never a 500) and "That person is not here any more."; 422 "This goal has no week or month to skip.", "That is before this goal began.", "That person is not one this goal is for." and a reason over 80 characters once control and direction marks are dropped. Tells `goals.skip.added` on `goals`, `todos`, `people`. |
| `DELETE /goal-skips/{id}` | a parent | Undo: a miss it covered is back on the next read. 404 a skip of a goal the reader may not see. Tells `goals.skip.removed`. |
| `GET /goal-skips?goalId=` | anyone who may see the goal | The goal's skips by first day; the same list is `GoalDetail.skips`. |

**What each reader is sent.** `reason` is sent to a parent only (empty to everyone else). A skip for a person who is not active is left out, and `createdById` is left out once its person is not active. `kind` is `skip` (a parent's) or `paused` (a gap Goals keeps when a module it reads could not answer; it has no person and no maker, and nothing writes one until the seam's lifecycle lands).

**Time away is Chores' trips** (`home.ChoreSource.Travel`), read on each request and never stored or listed by Goals. A day counts as away for a track when everyone it waits on is away: the track's person on a goal tracked one each; every active owner on a shared number; every active person in the family on the household's. Away days widen to whole weeks for goals judged by the day or the week. Only days before today count: a trip from today on changes nothing any reader is sent, so no read says when the house will be empty. While Chores is off the platform calls none of its sources and nobody is away.

**The year grid** is `GoalTrack.year`, sent with `span=year` or `span=all` to a goal judged by a day, week, month or longer. It has one mark per window, from the window that holds the day 52 weeks before this week's Monday to the last window that starts this week (a daily goal has 371). Weeks run Monday to Sunday and days are the household's. `mark` is `done`, `missed`, `streak_ended` (the miss that ended a run of two or more), `skipped`, `away` (a window wholly away and not skipped), `not_yet` (today's window and every later one, for every reader) or `before_start`. `inStreak` marks the done windows of the streak running now and `isToday` the window that holds today. `doneCount`, `missedCount` (with streak ends), `skippedCount` and `awayCount` count the marks, and `lostStreak` `{count, label}` is the newest streak a miss ended.

### Get-ahead steps are to-dos

Planning a day with a recipe (`PUT /meals/plan/{date}`) copies the recipe's prep steps onto that day as rows of their own, each due its days before the dinner (`doOn`, with the time of day if the step has one). A step already past on the day it is planned is not copied. Only the text is copied: editing the recipe's prep or a sync that replaces the recipe leaves every planned day alone.

- **Replanning.** The same recipe again changes nothing. Another recipe, or a title, takes the steps nobody has ticked off the day and brings the new recipe's. A ticked step stays, and is not copied a second time if its recipe comes back. `DELETE /meals/plan/{date}` takes all of the day's steps. Plan writes tell `meals`, `today`, `todos` and `people`.
- **Whose it is.** The person a parent gave it to, else the day's cook (the day's own, else the recipe's usual), else nobody: the family's, which anyone may tick. `PUT /meals/prep/{id}/person` (a parent; a bare wall is `parent_needed`) takes `{personId?}` and gives the step to that person, or back to the cook when left out. It answers 200 with the step as the plan sends it. 404 no such step, 409 the step is ticked, 422 a person who is not in the family. Tells `meals`, `todos`, `people` and puts a line on the person's log.
- **On the lists.** Steps are the to-do source `mealPrep`: `GET /todos` and a person's list carry the open steps due within 14 days of the day asked for whose dinner is that day or later, and those ticked that day. `due` is late, today or later by `doOn`; `note` says which dinner and, with a time, "By 9 am."
- **Ticking** is `PUT` and `DELETE /todos/mealPrep/{id}/done`, as for every source: a bare wall is asked which of you (409), a kid ticks only their own steps (403) and the family's, a parent anyone's, and `personId` in the body must be the step's person when it has one (422). Ticking again, or taking back what is not ticked, changes nothing and tells nobody. The line goes on the page of whose step it is, else of who did it. The plan is the family's, so these log lines name no Thing.

## 14. Calendar

### Who an event names

An event names its calendar's person (`personIds`, `sources[].personId`) only while that person is active. A calendar of someone who has left names nobody and is not the family's (`isFamily` false), and `PUT /calendar/feeds/{id}` refuses to give a calendar to them with the same 409 as a person who is not there, "There is no such person." A health calendar's event holds back how it repeats (`repeats`, `repeatCount`) with its place, notes, link and guests.

### Who sees an event

`GET /calendar/events/{id}` carries `seenBy: {audience, personIds}`, so the event sheet can say who sees the entry without the screen reading a rule. It is worked out with `kit.Resolve` on the event's calendar and "Calendars" above it, so a locked rule decides as it does everywhere: a calendar under a lock to the parents reads `parents`.

- **audience** is `everyone`, `parents`, or `people` (the parents and `personIds`).
- **personIds** names only people in the family now, in the family's order; empty unless `people`. A rule whose people have all left reads `parents`.
- **The same event on several calendars** is seen by the widest of the copies this reader was given (everyone, then people with all their names, then parents). A copy the reader may not see plays no part, so a kid learns nothing from a calendar they were not shown.
- **Who is told.** Only a reader who may read the event: anyone else is answered 404, as before. A health or busy event says who sees the entry, never its words.

### Time to leave

A job (`calendar.leave`, every minute) raises an urgent notice of type `calendar.leave` when it is time to leave for an event. There is no endpoint: a parent turns it on in the calendar's settings, `PUT /modules/calendar/settings` with `leaveAlert` (default off) and `leaveMinutes` (5 to 180, default 30; anything else reads as 30). A save merges at the top level, so a screen sends only these two keys and `monthView` is kept.

- **Which events.** A timed event with a place, on a calendar that is on the wall and shows everything, from `leaveMinutes` before its start until it starts. The calendar must be connected (read through a parent's Google account) and read in the last 45 minutes, three of Google Calendar's 15-minute reads: past that, what is kept may no longer be where or when the event is, so nothing is raised. A seeded calendar is not connected, so it never alerts. Never an all-day event, an event with no place, an event on a calendar that shows only its times, or an event that had already started when the alert was turned on. The same event on two calendars is one alert. An event whose people have all left the family is not alerted.
- **What it says.** Title `Time to leave for <title>`, detail `<place>, starts 8:20 am`, or `Starts 8:20 am` with no place; the time is on the household's clock. The words are the event's as the wall shows them: a health calendar's event is `Appointment` with no place. Control and format characters are dropped and the title and place are cut to fit (100 and 200 characters). The module's own log line (`calendar.leave` in `GET /logs`) holds counts only, never a title or a place; the person's log holds the notice's title, as for any notice.
- **Who is told.** Everyone when the wall with nobody signed in may see the event's calendar. The people the calendar is given to, and the parents, when it is given to named people (`kit.For`); the parents alone for any narrower calendar, and when every person named is inactive. Never wider than who may see the event, and never more than the person may read: an alert a person gets is built from exactly the copies of the event that person may read, merged as their own read merges them, so a place that is only on a copy they cannot read is never told to them, and two people on two calendars are not told each other's. The named people are grouped by the set of copies each may read, with one notice for each group (one calendar, the common case, is one notice). The parents' notice is built from every copy and is raised unless one group already reads exactly those words from every copy; when some copy is read by nobody named, or the words differ, a parent is told twice for one event. A group whose copies have no place gets no alert, as its own read would give none. When who may read it changes (a calendar given to others, a person set inactive or removed, the calendar opened), the job takes the old notice down and raises the new one within a minute, on its next run, and while the job fails the old notice stays. `personId` is the one active person the event is for, and left out when it is for several, for the family, or when that person is not among those told.
- **Once.** It is raised once per event and start (`calendar_leave_alerts`), by the job and after a restart alike; two runs at once raise it once. Dismissed, it stays down for that event and start, whatever else changes; only a new start alerts again. It goes by itself at the start (`expiresAt`). While it is up it follows the event: it is taken down when the event is removed, hidden, disconnected or no longer read, or the alert is turned off, and raised again if the event is due again before it starts (a calendar read again, shown again, or the alert turned back on); when the event's words or who may see it change, it says what the event now says to whom it now may (a calendar shown to fewer people takes it from everyone to the parents; one marked health makes it `Appointment`). A person's dismiss is the only takedown that keeps it down for that start. The table holds the event's id in the notice's subject, not as a foreign key: a row must outlive its event, because the run after an event is removed is what takes its notice down. Rows go a day after the start.

## 15. Fitness

Each parent's training: a plan that repeats every week, the runs and lifts they did, and whether they are on pace. Distances are hundredths of a mile (`hundredthMiles`), weights tenths of the household's weight unit (`tenths`, `bestTenths`, ...; the unit is the Weight unit setting, lb or kg, and the strength answer says it as `unit`), times seconds, a pace seconds per mile. Whole numbers everywhere; the screen divides.

### Who sees it, and who keeps it

- **Only parents are kept.** Fitness has a person for each active parent and nobody else: a kid has no account here, a person who is no longer active is never named on a read, and a write for either is a 409 "Only a parent keeps workouts here."
- **A person's training is theirs and the parents'.** Each parent is a thing in Admin, Visibility (`fitness.person.<id>`, "Alex's workouts") under a group (`fitness.people`, "Workouts"), both closed until a parent opens them. A reader who may not see a person is sent nothing of them: not in the week, the history or the strength list, not a goal made from it (the offers are parents only), and not the line in their log. One workout or one person asked for by id is a 404, the same as an id nobody has. A list says only `isKept: true` when something was left out for the parents.
- **Writing is parent only.** `POST /fitness/workouts`, `PUT /fitness/workouts/{id}`, `DELETE /fitness/workouts/{id}`, the regular workouts' writes and `PUT /fitness/plan/{personId}` need `auth.CapParent`, and `kit.ActFor` says the signed-in parent may act for that person. Any parent may keep either parent's training (`kit.ActFor`), so a person logs their own by naming themselves while signed in as that parent; a parent at the wall taps their PIN first, as for any parent write. A bare wall, a kid and a read or write token get a 403 `parent_needed`; an admin token may write for anyone.

### The week: `GET /fitness/week?day=`

`day` is any day of the week to read (today when left out). The answer is `{weekOf, people, isKept}`, `weekOf` the Monday. Each of `people` (the parents the reader may see, in the order a parent gave them) is `{personId, plan, days, planned, done, isRestWeek, isOnPace, hundredthMiles, lastWeek}`:

- `plan` is `[{weekday, kind}]`, weekday 1 for Monday to 7, kind `run` or `lift`.
- `days` is seven `{day, isToday, planned, workouts}`, Monday to Sunday: the kinds planned for it (run first) and the workouts logged on it, oldest first. A screen draws a planned kind that has a workout of its kind as done, one without as still to do, and a day with neither as nothing planned.
- `planned` is how many sessions the plan has for the week and `done` how many were met. A session is met by any workout of its kind that week: a run on Wednesday covers Tuesday's planned run, and a workout past what the plan asks for raises nothing.
- `isOnPace` is `done * 7 >= planned * weekday`, with the weekday number of today (Monday 1) in the household's zone: two of three by Thursday. A week that is over asks for all of its sessions and one that has not begun asks for none. A week with nothing planned is a rest week: `isRestWeek` is true, `isOnPace` is false, and the screen says "Rest week".
- `hundredthMiles` is the miles run in the week. `lastWeek` is `{planned, done}` for the week before, scored the same way: the plan repeats, so a week with nothing done still had its sessions.

### Workouts

- `GET /fitness/workouts?personId=&from=&to=` lists workouts newest first, `{workouts, isKept}`. With neither `from` nor `to` it is today and the 27 days before. A workout is `{id, personId, day, kind, title, hundredthMiles?, seconds?, paceSeconds?, liftCount?, tenthsLifted?}`: the first three for a run, the last two for a lift (the weight of every set times its reps). 404 for a `personId` the reader may not see.
- `GET /fitness/workouts/{id}` answers `{workout, splits, lifts}`: `splits` is the seconds for each whole mile of a run, `lifts` the exercises of a lift, each `{name, sets: [{reps?, seconds?, tenths, isWarmup?}]}`, in order. A set with `isWarmup` is a warmup: it is kept and shown, and counts for nothing else (not `tenthsLifted`, not strength, not the next load or whether the plan was met). A set has `reps` or, for a timed move such as a plank, `seconds`: never both and never neither (422 "A set has reps or seconds, not both and not neither."). `tenths` 0 is body weight. A set not finished is the reps actually done, so a missed set is a lower number of reps. A workout also has a `note` (what the person wrote, up to 500 characters, empty when none). 404 when the reader may not see whose it is.
- `POST /fitness/workouts` answers 201 with the same. The body is `{personId, day, kind, title?, hundredthMiles?, seconds?, splits?, lifts?}`. A run needs `hundredthMiles` and `seconds` and may have `splits`, no more than one for each started mile, each 1 second to 2 hours. A lift needs `lifts` and nothing of a run. Each 422 has its own sentence: "That day has not come.", "That day is too long ago." (before 1 January 2000), "A run needs a distance and a time.", "A run has no lifts.", "There are more miles than the run went.", "A mile is between 1 second and 2 hours.", "A lift has no distance, time or miles.", "A lift needs at least one exercise.", "An exercise needs a name.", "An exercise is listed twice." (compared without case). A title and an exercise name are cleaned (control, bidi and zero-width characters and NUL are dropped, then trimmed) before they are checked or kept. It tells `fitness.logged` on `fitness`, and puts "Logged a run" or "Logged a lift" in the person's log with the person's thing set, so a reader who may not see the person is not sent it. No weight, pace or distance is ever logged.
- `PUT /fitness/workouts/{id}` replaces a workout whole and answers `{workout, splits, lifts}` like logging one. The body is `{day, title?, note?, hundredthMiles?, seconds?, splits?, lifts?}`: the same fields as logging without `personId` and `kind`, which never change, and what is left out is taken away. The same 422 sentences as logging. It never changes whose a workout is, and where it came from is kept, a Strava link included. A workout read from Strava (`isFromStrava: true` on the workout, always sent; false for a typed one, a typed run that took Strava's id included) keeps its `day`, `title`, `hundredthMiles` and `seconds` (422 "Strava keeps the day, name, distance and time of a workout it read." for a change); its `note`, `splits` and `lifts` are the person's, and the sync never takes them back (a lift Strava read has no exercises, and a note alone is a valid edit of it). A typed run that took Strava's id is the person's whole. Needs `auth.CapParent` and `kit.ActFor` for the workout's person; 404 when there is none. Tells `fitness.changed` and puts "Changed a run" or "Changed a lift" in the person's log under the same thing, with no weight or pace in it.
- `DELETE /fitness/workouts/{id}` is a 204 with its miles and sets, tells `fitness.removed`, and puts "Removed a run" or "Removed a lift" in the person's log under the same thing (the earlier "Logged" line stays: the log is what happened). 404 when there is none.

### The plan: `PUT /fitness/plan/{personId}`

Replaces the person's plan whole with `{days: [{weekday, kind}]}` and answers `{personId, days}`. An empty list is no plan. 422 "A day lists the same kind twice." Two replacements at once take turns (the person's row is locked) and what is kept is one of them whole. It tells `fitness.planned`.

### Regular workouts: `/fitness/regulars`

A regular workout is a named session a person does again and again. A **lift** has exercises in order, each `{exercise, sets, reps | seconds, tenths, stepTenths}`: its sets, its reps (or seconds, for a timed move), its starting weight and the step added when the last session went as planned (a step left out is 5, 10 for a deadlift, in the unit; 0 is no step; every answer sends it). Each exercise also has `equipment`, `barbell`, `dumbbell` or `other` (left out is `other`). A **run** is a name and maybe `plannedHundredthMiles`, no exercises: the name is the run's type (Easy run, Long run), free text, and "Any run" is no regular at all.

- `GET /fitness/regulars?personId=` answers `{regulars, isKept}`, each `{id, personId, name, kind, plannedHundredthMiles?, lifts}`, each person's in the order they were made. A regular is read by the same rule as the person's workouts (`fitness.person.<id>`): a reader who may not see the person is not sent theirs, and a `personId` they may not see is a 404.
- `POST /fitness/regulars` (`{personId, name, kind, plannedHundredthMiles?, lifts?}`, 201), `PUT /fitness/regulars/{id}` (`{name, plannedHundredthMiles?, lifts?}`: whole, the person and kind never change) and `DELETE /fitness/regulars/{id}` (204) need `auth.CapParent` and `kit.ActFor`, tell `fitness.regulars`, and add nothing to the log. 409 for someone who is not an active parent, 409 "You already have a regular workout with that name." for a name the person has (whatever the case; two parents may share one), 409 "That is as many regular workouts as one person keeps." at 30; 422 for a run with exercises, a lift with none or with a distance, an exercise twice, or an exercise with reps and seconds or neither. Two makes of one name at once keep one.
- A plan day may name one: `{weekday, kind, regularId?}` in `PUT /fitness/plan/{personId}` and in the week's `plan`. A workout says which one it is: `regularId?` on the body of `POST` and `PUT /fitness/workouts`, and on the workout. The regular must be that person's and of that kind (422 "That regular workout is not that person's, or is not that kind of session."). A workout logged with a regular and no title is titled with the regular's name; a title of its own stays. A workout edited with no `regularId` names none. Removing a regular leaves the plan days and workouts that named it, naming nothing.

### Live sessions: `/fitness/sessions`

A live session is a lift a person has started and fills in set by set as they go. It is `{id, personId, regularId?, title, startedAt, lifts}`, each lift `{name, sets}` and each set `{n, reps | seconds, tenths, done, isWarmup}`. A warmup set keeps its flag when the session is finished. Sets are numbered from 1 across the session. A person has at most one open session.

- `GET /fitness/sessions?personId=` answers `{sessions}`. A session is read by the same rule as the person's workouts (`fitness.person.<id>`): a reader who may not see the person is not sent theirs, and a `personId` they may not see is a 404.
- `POST /fitness/sessions` (`{personId, regularId?, title?, lifts?}`, 201) starts one. With a `regularId` and no `lifts`, each of the regular's exercises is filled from its next weight, as `GET /fitness/next` gives it for today: its sets of reps or seconds at that weight. A barbell exercise with reps and a weight over the bar also gets a warmup ramp before them (`isWarmup`): the bar for 5, then about 40 percent for 5, 60 for 3 and 80 for 2, each rounded down to what pairs of the smallest plate make in the household's unit, and only steps between the bar and the working weight. The lifts are checked as a logged lift's are: 422 "A lift needs at least one exercise.", "An exercise needs a name.", "An exercise is listed twice.", "A set has reps or seconds, not both and not neither." A regular must be that person's lift (422 as for workouts), and with no title the session takes the regular's name. 409 "You already have a lift going." for a second start.
- `PATCH /fitness/sessions/{id}/sets/{n}` (`{reps | seconds, tenths, done, isWarmup?}`) replaces one set whole and answers the session. 404 for a set the session does not have.
- `POST /fitness/sessions/{id}/finish` turns the done sets into a lift logged for today, drops the session and answers the workout as `GET /fitness/workouts/{id}` does. Sets not marked done are left out. 422 "Mark a set done first." when none is. It tells `fitness.logged` and adds a line to the log.
- `DELETE /fitness/sessions/{id}` drops it (204).
- Every write needs `auth.CapParent` and `kit.ActFor` for the session's person: 409 for someone who is not an active parent, 404 for a session that is gone. Start, change and drop tell `fitness.session` and add nothing to the log.

### The next session: `GET /fitness/next?personId=&kind=&day=&regularId=`

The next session of a `kind` for a person on a `day` (today when left out; a day that has not come is a 422), filled for the form that logs it. It fills from the regular workout the plan names for that weekday, or the one asked for with `regularId` (a regular that is not the person's or not that kind is a 422). The answer is `{personId, day, kind, isPlanned, regularId?, name?, plannedHundredthMiles?, lifts, last?}`: `isPlanned` says the plan has that kind that weekday; `name` is the regular's name, which for a run is its type; `lifts` is each exercise `{exercise, sets, reps? | seconds?, tenths, stepTenths, lastTenths?, lastDay?, isAsPlanned}` in order; `last` is the person's latest workout before that day, of the same regular when it has been done, else of the same kind. A person the reader may not see is a 404.

**Next weight** is decided by one function (`nextWeight`, with `doneAsPlanned`, in `internal/fitness/next.go`) for this answer and for the strength answer. The last session of a lift (before the day asked for) *went as planned* when every planned set was done at its planned reps, or seconds for a timed move, or more. The weight used is the heaviest set of that session. Went as planned, next is the weight used plus the lift's step; otherwise it is the weight used again. A lighter day done in full moves up from the lighter weight; the plan's old weight plays no part; there is no deload rule. A lift never done starts at the regular's starting weight. The only cap is a set's own limit, 30000 tenths of a pound (3000 lb).

`POST /fitness/next/after` answers what a session being entered would mean next time, for the form's live "Not as planned: next time 250 again". The body is `{personId, regularId?, lifts: [{name, sets}]}` (the same bounds as a workout's lifts: 20 exercises of 20 sets) and the answer `{lifts: [{exercise, isAsPlanned, nextTenths}]}` in order, from the same function as the next session: judged against the regular asked for (a lift of that person's, else 422), or else the person's first regular that has the exercise; an exercise none plans is not as planned and repeats the weight used. It keeps nothing, tells nobody (`kit.Quiet`) and adds nothing to the log. It is read by exactly who may read `GET /fitness/next` of that person, and a person the reader may not see is a 404.

### Other sessions: `kind: "other"`

A workout may be an other session (yoga, a swim): a name (`title`, required) and `minutes` (1 to 2880, required), with a `note` and `countsTowardPlan` (default false). It has no miles, splits, lifts or regular (422 "An other session is a name and minutes."), and minutes and `countsTowardPlan` belong to nothing else (422). It is edited and removed like any workout; kind never changes, and an edit replaces whole, so `countsTowardPlan` left out turns it off. It reads back with `minutes` and `countsTowardPlan` (always sent) and no distance, pace or lifts.

An other session always counts as a day worked out (`fitness.workouts` counts it; `fitness.miles` is runs only). With `countsTowardPlan` on it also stands in for one planned session of its own day, a run before a lift: it adds nothing where a real workout of that kind was done that day, a second one the same day takes the next planned session, and a day with no planned session has nothing to stand in for. Plans and regular workouts stay runs and lifts.

### Strength: `GET /fitness/strength?personId=`

`{lifts, isKept}`: for each exercise a person has done, `{personId, lift, bestTenths, lastTenths, lastDay}`: the heaviest set ever, and the heaviest set of the latest day it was done. It also sends `recent` (the last eight sessions of the lift, oldest first, each `{day, topTenths}`), `nextTenths` (the same rule as the next session: the weight last used plus the step when the last session went as planned, else the weight last used; a lift no regular workout plans repeats the weight last used) and `stepTenths` (the step of the person's first regular workout that has the lift, else 5, 10 for a deadlift). It says the `unit` and the lift's `equipment` (from the person's regular that has it, else `other`); a barbell lift also has `barTenth`, the bar (the Bar setting, else 45 lb or 20 kg), and `platesPerSideHundredths`, the plates on each side for `nextTenths`, heaviest first, the way a bar is loaded, in hundredths of the unit; empty for the bar alone, under the bar, a weight the plates cannot make exactly, and any lift that is not a barbell lift. Exercises are grouped by the name as it was typed, cleaned.

### Plates: `GET /fitness/plates?tenths=`

`{weightUnit, tenths, barTenth, platesPerSideHundredths}`: what goes on each side of the household's bar for a weight, heaviest plate first, from the same function and settings as the strength answer. The plates are empty for the bar alone, under the bar and for a weight the plates cannot make exactly. A read, open to the wall; `tenths` is 0 to 20000.

### History: `GET /fitness/history?personId=&exercise=`

`{exercise, sessions: [{workoutId, day, sets}]}`: the last ten workouts of one person with that exercise, newest first, each with its sets in order (reps or seconds, weight, `isWarmup`). The exercise matches whatever its case. A workout keeps only the sets marked done, so every set here was done and there is no done mark. The reader rule is the same as workouts: a person the reader may not see is a 404.

### Goals

`fitness.miles` (the miles of every run, in miles to two decimals) and `fitness.workouts` (the days with a run or a lift) are offered per person. Both are for the parents alone and locked there: Goals will not make a goal from them that anyone else sees.

### Strava

Each parent connects their own Strava under Admin, Integrations (`docs/integrations.md`, section 8) and the sync reads their runs and weight sessions into the same tables the routes above read, so a Strava workout is a workout: who sees it, the week, the history and the goals work as for one typed. A workout has no source on the wire. What Strava brings never replaces what a person typed: a typed run that is the same run (same day, within a tenth of a mile) keeps its place and takes Strava's id, so it counts once. A Strava lift has no exercises: `liftCount` is 0 and `tenthsLifted` is 0. Removing a Strava workout with `DELETE /fitness/workouts/{id}` removes the row; the sync may read it again while it is within 90 days.

### Not here yet

The import of a CSV by the household's own template comes in a later change in this package.


## 16. Lists

The platform list: `GET /lists`, `GET /lists/{id}`, a parent's `POST /lists`, `PATCH /lists/{id}` and `DELETE /lists/{id}` (make, change, put away), and writes to a list's rows under `/lists/{id}/items` and `/lists/{id}/done`. The routes, kinds and events are in `docs/lists.md`; who may do what is in `docs/visibility.md`, "Lists". The kit tells every write itself, to those who may see the list, so each route is `kit.Touches("lists")`, and making or changing a list also `visibility`.

A row given to a person on a list that ticks is also the to-do source `list` (id `<list>-<row>`), on `GET /todos` and ticked with `PUT` and `DELETE /todos/list/{id}/done` by the list's rules. `docs/lists.md`, On Today.

## 17. Projects

A project, its list and its board are made together by a parent: `GET /projects/templates`, `GET /projects`, `POST /projects` (the day is optional), `PATCH /projects/{id}` (name, day and hours; a moved day moves the list's open dated rows with it) `PUT /projects/{id}/state` (`going` or `over`, which puts the board and lists away and brings them back; nothing is deleted) and `POST`, `PATCH` and `DELETE /projects/{id}/lists` for up to 6 lists in all (putting one away has no way back). A parent saves a project as a template with `POST /projects/{id}/template` and reads, changes and removes their own with `GET`, `PATCH` and `DELETE /projects/templates/{id}` and `PUT /projects/templates/{id}/lists` (up to 6 lists, the first its tasks list); those are the parents' alone, and a kid and the bare wall list only the templates built in. The board starts empty; the screen sets its starting tiles with `PUT /boards/{key}`. Details are in `docs/projects.md`.

## People (contacts)

The people outside the house and their birthdays and anniversaries: `GET /contacts` and `GET /contacts/{id}` for anyone who may see them, and `POST`, `PATCH`, `PUT /contacts/{id}/dates` and `DELETE` for a parent. Details are in `docs/people.md`.

## Talk (voice)

Talk turns a typed sentence into things to add, shown once and added when the person agrees. The module starts off.

- `POST /voice/hear` `{text}` (600 characters at most) answers `{items, unclear}`: each item is `{kind, summary, fields, isSure}` for a grocery or a to-do (`isSure` is false for a guess, a bare short list such as "milk and eggs", which the sheet offers unticked; a question or a sentence with a verb the grammar does not know is never guessed and stays in `unclear`), and `unclear` is the parts the small grammar could not place, cut short. It keeps nothing, tells nothing and logs nothing (`kit.Reads`, `kit.EvenLocked`: a child on a locked wall may use it). For an enrolled screen only; twelve a minute for a screen, counted apart from `listen`, in memory per copy, then 429 `voice_busy` with `Retry-After`. A kind whose module is off is said back as unclear. The sentence is never written to the database, a log, an audit note or an error. `placedBy` says who placed the items: `rules`, the small grammar, or `reader`, the in-house reader.
  - The reader is the `read` integration, an in-house llama.cpp server (`docs/integrations.md`). With no address set, the rules place the sentence. With one, the sentence goes to `POST /v1/chat/completions` with the instruction and the grammar in `internal/voice/reader/` (the family's names are swapped for P1, P2 and so on, and swapped back in the answer), `temperature` 0 and `cache_prompt` true. The answer goes to the screen first; then, still holding the one-at-a-time slot, the server sends the instruction alone once more, so the next sentence finds it ready. That prime has two seconds of its own, and a failure is harmless and logs no words. One sentence at a time per copy. A test holds the instruction, the grammar and the model to the ones measured, and `score.txt` beside them to the score they were measured at. Its answers are typed: 429 `voice_busy` with `Retry-After` while it reads another sentence; 503 `voice_reader_down` when it is not in-house, refuses, cannot be reached or sends too much; 503 `voice_reader_slow` past 20 seconds; 503 `voice_reader_cut` for an answer cut short or out of shape; 422 `voice_not_understood` when it places nothing.
- `POST /voice/listen` takes a spoken sentence as `audio/wav`: 16 kHz, mono, 16-bit PCM with a plain 44-byte header, at most 15 seconds. It answers `{heard}` only: what the hearing service wrote down. Neither the grammar nor the reader sees it here; the screen sends the words to `POST /voice/hear` itself, which places them (and counts against its own limit). It keeps nothing, tells nothing and logs nothing (`kit.Reads`, `kit.EvenLocked`: a child on a locked wall may use it, and adding is `confirm`, which asks for a PIN there). The audio and the words are never written to the database, a log, an audit note or an error. It hears only through the `hear` integration, which must be in-house (`docs/integrations.md`); if it is not, the server refuses with 500 and sends nothing. The checks run in this order, and each answer is typed:
  - 403 when the reader is not an enrolled screen (a service token, the household's sign-in on no screen).
  - 429 `voice_busy` with `Retry-After`: six a minute for a screen, counted apart from `hear`, or two at once. In memory, per copy.
  - 413 `voice_too_long` past 15 seconds of audio. A body past 491520 bytes is refused before it is read, with an untyped 413.
  - 415 `voice_bad_audio` for anything that is not that WAV.
  - 422 `voice_nothing_heard` for under 0.3 seconds or silence.
  - 404 `voice_hearing_off` while no address is set for `hear` (it has no default).
  - 503 `voice_hearing_down` when the service does not answer in 20 seconds or answers with an error. The log says only "no answer" or the status.
  - 422 `voice_nothing_heard` again when the service's answer is only marks.
- `POST /voice/confirm` `{items: [{kind, fields}]}` (one to twelve) is an ordinary write. The server trusts nothing from `hear`: each item goes to the module that owns its kind (`home.Sayable`), which adds it as the person signed in, with the checks of its own endpoint (a kid cannot add a to-do for a sibling). It answers 200 with `{results: [{kind, isDone, message}]}` in order; one refused item does not undo the others. The line in the person's log names the module that added it. An event is told only for an item that was added.
