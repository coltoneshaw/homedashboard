# Outside systems

How the dashboard talks to anything that is not it: Home Assistant, a calendar, a budget. One scheme, so no module invents its own secrets, HTTP client or "is it connected" page. The worked example is the almanac in `internal/example`, driven by `TestTheExampleModuleReadsAnOutsideSystem`; the two real ones are the budget and Google Calendar (section 8).

## 1. The three places things live

| What | Where | Why |
|---|---|---|
| Secrets: tokens, API keys, client ids and client secrets | the server's environment, `INTEGRATION_<KEY>_<NAME>`, or typed by a parent in Admin and kept in `integration_secrets`, sealed with `INTEGRATIONS_SEAL_KEY` | the environment wins when it has one. A typed one is sealed by the kit before it is kept, and no route, log line, error or notice ever carries it. Under Compose the environment is the env file; the reference manifests make it a Kubernetes secret |
| The permission a parent gives with OAuth (a refresh token) | `integration_accounts`, sealed with a key that is only in the environment (`INTEGRATIONS_SEAL_KEY`) | the server has to write it while it runs. Without the key it is noise (section 6) |
| Settings that are not secret: an address, which calendar, how often | the `integrations` table, set by a parent in Admin | a parent can change them without a redeploy |
| What the system is and what it needs | the module's code, as a `home.Integration` | Admin, the checks and `kit.Connect` all read the one declaration |

`INTEGRATION_HOME_ASSISTANT_TOKEN` is the secret `TOKEN` of the integration `home_assistant`. The server reads every `INTEGRATION_` variable once at start (`internal/config`) and nothing else ever reads the environment for one.

The variables a deployment can set, by integration. Admin no longer lists them; this is where they are.

| Integration | Variables |
|---|---|
| Mealie | `INTEGRATION_MEALIE_API_TOKEN` |
| Seerr | `INTEGRATION_SEERR_API_KEY` |
| Immich | `INTEGRATION_IMMICH_API_KEY` |
| Home Assistant | `INTEGRATION_HOME_ASSISTANT_TOKEN` |
| YNAB | `INTEGRATION_YNAB_CLIENT_ID`, `INTEGRATION_YNAB_CLIENT_SECRET` |
| Google Calendar | `INTEGRATION_GOOGLE_CALENDAR_CLIENT_ID`, `INTEGRATION_GOOGLE_CALENDAR_CLIENT_SECRET` |
| Strava | `INTEGRATION_STRAVA_CLIENT_ID`, `INTEGRATION_STRAVA_CLIENT_SECRET` |
| Notices on phones | `INTEGRATION_WEBPUSH_VAPID_KEY` (only ever in the environment, never typed) |

Typing keys in Admin also needs `INTEGRATIONS_SEAL_KEY`. Without it Admin says keys cannot be typed on the server.

### Keys typed in Admin

A parent may type a secret in Admin instead of putting it in the environment. The kit owns all of it; a module changes nothing and reads the secret through its `Conn` as before.

- **Which wins.** For each secret `kit.Connect` takes the environment's value when it is set and not empty, else the typed one, else the integration is not set up. A stand-in's made-up secret counts as the environment's.
- **How it is kept.** `integration_secrets` holds one row per integration and name: the value sealed with AES-256-GCM under `INTEGRATIONS_SEAL_KEY` and bound to `typed:<key>:<NAME>`, so a value copied to another integration or another name does not open. Who typed it and when are kept beside it.
- **Who may type one.** A parent with a typed PIN behind the write (`kit.NeedsPIN`, `docs/api.md`): a parent signed in on the screen by their PIN, or a parent's PIN sent with the write from a bare screen or a kid's. A parent signed in through the household sign-in, with no enrolled screen, may set a key without the PIN: the proxy names the person on every request. A service token never may.
- **When it cannot be typed.** While the environment has it (409, "It is set in the environment"), and while the server has no seal key (409). Admin shows `canType: false` with `cannotTypeBecause` saying which.
- **A secret only the environment may hold.** `home.Secret.EnvOnly` is for a key that must never sit in the database, such as the one that signs phone notices. Typing one is refused 409 (`cannotTypeBecause: environment_only`) before anything is sealed or written, a row under its name is never read, and Admin shows only whether it is set. An integration whose every secret is one has `canTypeSecrets: false` and no reason of its own.
- **When it opens no more.** The seal key changed, or is gone: the secret reads as not set, the integration needs setting up, and Admin says to type it again. Never a 500, and nothing about the value is logged.
- **When the address changes.** A field marked `Address` (or keyed `address`) says where the secrets are sent. Changing it clears the integration's typed secrets in the same transaction, records it, and the answer carries `secretsCleared`. A key never follows a changed address to another server. The change reads what is kept under a lock on the integration's row (`lockIntegration`, `internal/store/integration_secrets.go`), and typing a key takes the same lock, so the two never interleave: a key typed at the same instant waits, and lands after the move or is cleared by it.
- **The PIN on an address change.** `PUT /integrations/{key}` is not marked `NeedsPIN`, because most of what it sets needs none. The handler asks `kit.RequirePIN(ctx)` from inside the locked transaction, only when an `Address` field differs from what is kept: the same rule as `NeedsPIN` (a parent signed in by PIN, or a parent's PIN on the write; a parent named by the household sign-in needs none; a service token never). It is judged against the stored value in the same transaction that writes, so a request that raced another cannot skip it, and a refused change changes nothing. The check is in the one place that decides the change; a new field that says where secrets go only has to be marked `Address`. Without it a bare screen or a kid could point an integration whose key is in the environment at another host. A screen a parent left signed in can, until it idles out after 5 minutes or they tap Done: the household accepted that over a PIN for each save (`docs/api.md`, "What a session left open allows").
- **Settings and keys in one write.** Admin's Set up form sends the address and the keys together: `PUT /integrations/{key}` with `{settings: {...}, secrets?: {NAME: value}}`. One transaction under the integration's row lock (the same order as the other two writers), all or nothing: a refused setting stores no key and a refused key stores no setting. The PIN is asked once, by `kit.RequirePIN` (the `kit.PINSuffices` rule, household sign-in exception included), when the body carries any key or an `Address` field differs from what is kept; a body with neither needs none. A key left out is untouched. A key sent with an address change is kept for the new address; a typed key not sent while the address changes is cleared and named in `secretsCleared`. Every value is checked and sealed by the same code as the single-key route (`kit.SealSecrets`): 1 to 4096 characters, no control or hidden character (422), a name the integration does not declare is 422 (never echoed), a key the environment holds or a server with no seal key is 409. The answer is the integration as `GET` sends it plus `secretsCleared`; no value is in it, in an error, a log line, or the log entry, which names the keys set and how the writer signed in. The two single-key routes stay.
- **What a form is told.** Each integration carries `canTypeSecrets` (it declares a key that may be typed and the server has a seal key) and `cannotTypeSecretsBecause?: no_seal_key`; each key's own `canType` still says whether that one may be typed now.
- **What a typed value may hold.** A value with a control character (a line break, a tab, a null) is refused 422 without being echoed or kept.
- **Clearing under the environment.** `DELETE` works while the environment holds the secret, so an operator who moved a key into the environment can remove the old typed row. Admin shows the environment's.
- **After a set or a clear.** What was known about reaching the system is forgotten, as after a change of settings (the state reads `ready` until the next check or sync), its failure notice is cleared, and any access token held in memory for it is dropped.
- **What is logged.** Who set or cleared which secret of which integration, and how they signed in (an enrolled screen with the PIN, or the household sign-in). Never the value or its length. A request that fails validation is answered without the value it refused, for every route.

### For whoever runs the server

- Set `INTEGRATIONS_SEAL_KEY` and keep it. Without it nothing can be typed.
- A database backup now holds sealed keys. Keep the seal key apart from the backups: the two together give every typed key to whoever holds both.
- Changing the seal key means every typed key is typed again (and every OAuth connection made again).
- The environment still wins: a variable set later takes over from what was typed, and removing it brings the typed one back.

A parent's own choices about a module (the store groceries are bought at) are still module settings (`kit.Settings`, `docs/api.md`). The `integrations` table is for what is needed to reach an outside system.

## 2. Declaring one

A service that uses an outside system implements `Integrations()`. The registry collects them; nothing else lists them.

```go
func (s *Service) Integrations() []home.Integration {
	return []home.Integration{{
		Key:     "home_assistant",
		Name:    "Home Assistant",
		Detail:  "Weather, sensors and controls.",
		Secrets: []home.Secret{{Name: "TOKEN", Label: "Token"}},
		Fields: []home.Field{
			{Key: "url", Label: "Address", Help: "Where it answers, such as http://ha.local:8123.", Required: true, Address: true},
		},
		Check: s.ping,
	}}
}
```

- `Key` is lower-case words joined by underscores. It names the integration in the environment, the database and the URL.
- `Secrets` are names, labels and help, never values. Each must be in the environment or typed in Admin before the integration counts as set up. The label is what Admin calls it ("API key"); `Help` is one plain line on where to get it or what it needs, which Admin shows beside it, so the web names nothing itself.
- `Fields` are what Admin asks a parent for. Every field is text; `Default` is what it is until someone sets it, and `Required` means there is no default worth having. Mark the field the secrets are sent to `Address`: changing it clears the keys typed in Admin.
- A field with `Choices` is a choice from a list the system itself gives (which budget). Admin asks for the list when a parent opens the settings, so nothing is typed from an address bar.
- `Check` asks the system something cheap. Admin's "Check now" runs it. Leave it nil for a system that cannot be asked.
- `Sync` is the work that reads it on a timer, and how often (section 4). Leave it nil for a system that is only reached when someone asks.
- `OAuth` is set for a system a parent gives their own permission to (section 6).

Declaring one puts it in Admin under Integrations, in place of the "planned" entry with the same key if the plan named it (`home.PlannedIntegrations`).

## 3. Reaching it

```go
conn, err := kit.Connect(ctx, s.deps, "home_assistant")
if err != nil {
	return err // outside.ErrNotConfigured, naming what is missing
}
var states []state
err = conn.JSON(ctx, outside.Call{
	URL:    conn.Setting("url") + "/api/states",
	Bearer: conn.Secret("TOKEN"),
}, &states)
```

- `conn.Setting(key)` is a field's value or its default. `conn.Secret(name)` is an `outside.Secret`: it can be sent, and it cannot be printed. Formatting, logging and JSON all give `[secret]`.
- `conn.JSON` makes the call with the one client (`internal/outside/client.go`): the caller's context, a ten-second timeout, a bounded body, JSON in and out. A system that wants its key under another header takes it in `Call.Header`. For a system a parent authorized it also carries their access token, so the module sets no `Bearer`.
- A call fails as one of four errors, wrapped with the host and the status and never the body or the credentials: `outside.ErrNotConfigured` (nothing was sent), `ErrRefused` (401 or 403: the token is wrong), `ErrRevoked` (the permission a parent gave is gone, and only connecting again mends it), `ErrUnreachable` (everything else).

No module imports `net/http` to make a call, reads `os.Getenv`, or builds its own client.

A system that runs inside the household is declared `InHouse` (`home.Integration.InHouse`), and `kit.Connect` then gives it a stricter copy of the client (`outside.Client.InHouse`). That copy never uses a proxy, never follows a redirect, and dials only a loopback or private address: 127.0.0.0/8, ::1, 10.0.0.0/8, 172.16.0.0/12, 192.168.0.0/16 and fc00::/7. The check runs on the address being dialed, after the name is looked up, so a name that resolves outside is refused too. Everything else is refused at the dial, public addresses and 100.64.0.0/10 (carrier-grade NAT, which Tailscale uses) included. `speech` and `hear` are in-house. Two things are only documented, not enforced: that the service itself keeps nothing, and that a private address does not pass what it gets on to somewhere outside.

A system whose address comes from outside the household (a browser names its own push service) is declared `PublicOnly`, and `kit.Connect` then gives it the opposite copy (`outside.Client.PublicOnly`): no proxy, no redirect, and only a public address is dialed, checked after the name is looked up. When the path of a call is itself a secret, set `Call.HidePath`: the path is then in no error, no trace and no log entry.

### Hearing that it changed: `IntegrationWatcher`

A module that keeps something of the connection in memory (a picture, a session, a token it traded) lets go of it when a parent changes the integration. It implements `home.IntegrationWatcher` on the service that declares it:

```go
func (s *Service) IntegrationChanged(ctx context.Context, key string) { s.forget() }
```

- The platform calls it after a parent's change is kept, never inside the transaction: a setting saved (`PUT /integrations/{key}`), a key typed or cleared (`PUT` and `DELETE /integrations/{key}/secrets/{name}`), an OAuth connection made (`kit.Authorized`) or taken away (`kit.Disconnect`). All through `kit.Changed`. The sync's own status change (an integration that stopped answering) is not one: it is not something a parent did.
- Only the services of the module that declares the integration are called, never every module. It is called whether the module is switched on or off (a disconnect must be heard either way), which is why the interface is not behind the module gate.
- It is told the key and nothing else: no setting and no secret. Read what you need through `kit.Connect`.
- It runs in line, with the request's context and its own deadline of 2 seconds, so a slow module does not hold the parent's save: but only if the watcher **does not block and returns when its context is done**. One that ignores the context holds the request as long as it likes. An error cannot be returned; a panic is logged and ignored. The change stands either way.
- It is told once the change is kept, whatever a step after the write does: a key typed or cleared (inside `kit.SetSecret` and `kit.ClearSecret`), an OAuth permission saved (`kit.Authorized`, from the first write on), a disconnect, a setting saved. Saving again with nothing changed tells too, which is harmless. A request that is refused before any write tells nobody.
- It is **not** told of what the platform's own sync does: a refreshed access or refresh token, an integration's status flipping after a check or a failed sync. Nothing a parent changed. The example's test holds this (a sync and a check leave what the module holds alone).
- **Known gap: one process.** The call is made in the server that took the change. With several copies of the server (issue #266) the others are not told, and keep what they hold until it expires. That is work for the several-copies goal, whose event bus can carry it; a watcher that holds something for long should not rely on being told.

## 4. Reading one on a timer: `Sync`

Most integrations pull on a timer. The module declares the work and the pace; the platform does everything around it.

```go
Sync: &home.Sync{Every: 15 * time.Minute, WatchedEvery: time.Minute, Run: s.pull},

func (s *Service) pull(ctx context.Context, conn *outside.Conn) (home.SyncReport, error) {
	// read from the system into the module's own tables, in a transaction
	return home.SyncReport{Fetched: read, Changed: written}, nil
}
```

From that one declaration:

| The platform | How |
|---|---|
| makes the job | `<key>.sync`, in the registry's jobs. It wakes every minute and runs the work when it is due. When it last ran is in the database, so a restart does not read everything again. A module writes no job for it |
| picks the pace | `Every` normally; `WatchedEvery` for five minutes after the module calls `kit.Watching(deps, key)`, which it does from the read its own screen makes. The calendar is read every fifteen minutes, and every minute while a calendar screen is open |
| does nothing until it is set up | Admin already says what it needs |
| writes the log | every run is an entry in Admin's Logs: when, why, as whom, how it went, how many things were fetched and how many rows changed, and each call it made (method, host and path, the status, how long, and the system's own reason when it said no). A run that worked and changed nothing is marked routine. Two weeks are kept |
| keeps its health | when it last answered, how many runs in a row have failed, when it is read next |
| raises one notice while it fails | `admin.integration`, for the parents, the same notice however often it repeats; the next clean run takes it down |
| tells the screens | Admin when the state turns; the module's own topic when a run changed rows (`integration.synced`), so the module publishes nothing |

A module that needs it read right now (a parent just changed what a sync reads) calls `kit.Sync(ctx, deps, key, kit.CauseManual)`. A handler that needs the system itself (a parent presses "turn the lights off") uses `kit.Connect` and answers a missing set-up with `kit.When(err, outside.ErrNotConfigured, "Home Assistant is not set up yet.")`.

The work must be safe to run again and should change only what differs, so `Changed` means something. What a screen is told about a failure is one of four fixed sentences ("It did not answer.", "It needs connecting again."). The error itself, which may name an address, stays in the log.

### Sample rows from a seed

A module whose seed writes rows for an outside system sets `Sample` on its integration: a function that says whether the module holds only seeded rows. While the connection is off and `Sample` says yes, `GET /integrations/states` sets `sample: true` for it and the wall keeps the widgets that connection would hide. The module's sync deletes the seeded rows before it writes the first real ones, so sample and real never mix. A build that was never seeded has no `Sample` rows and hides as before.

## 5. What Admin shows

`GET /integrations` (parents only) lists every integration of a module that is switched on, then what is planned. Each has a `state`:

| State | Means |
|---|---|
| `planned` | the plan names it and no module has built it |
| `needs_setup` | a secret is neither in the environment nor typed (`missingEnv` names the variables) or a required field is empty |
| `needs_connecting` | it is set up and takes OAuth, and no parent has connected yet |
| `ready` | set up, not tried yet |
| `connected` | it answered the last time it was tried |
| `failing` | it did not; `failure` says why in a sentence, and `failures` how many times in a row. `failureKind` is `wrong_key`, `missing_permission` or `unreachable` |
| `needs_choice` | it answered and waits for a parent to choose something (which budget): `needs` is `{field, message}`. Not a failure: no error in the log, no failure counted, no notice |

Every integration enum is snake_case. A choice is saved with `PUT /integrations/{key}` like any setting, and its list is `GET /integrations/{key}/fields/{field}/choices`.

### Needing a choice

A `Sync` or `Check` that reached the system and cannot go on until a parent picks something returns `kit.NeedsChoice(field, "Pick which budget to use.")`. The platform keeps it as `needs_field` and `needs_message` on the `integrations` row and the log entry reads as a normal run with the sentence as its detail. Nothing is raised, no failure is counted, `failureKind` stays empty, and a caller of `kit.Sync` or `kit.Check` gets no error. `POST /integrations/{key}/test` answers `needs_choice` with the same `needs`. Saving the settings forgets it with the rest of what was known, and the next run reads normally. Money does this for a YNAB account with several budgets and none picked; with exactly one it reads that one.

| Endpoint | Does |
|---|---|
| `PUT /integrations/{key}` | sets its fields; when the address changed, `secretsCleared` names the typed keys it forgot. A change to an `Address` field needs a parent's PIN exactly as typing a key does; any other change needs none (section 1) |
| `PUT /integrations/{key}/secrets/{name}` | keeps a key a parent typed, sealed, then checks it once and answers 200 with the integration (docs/api.md, "A save checks it"). A parent's PIN on the write at an enrolled screen (section 1) |
| `DELETE /integrations/{key}/secrets/{name}` | forgets a typed key and answers 200 with the integration, with the same PIN rule. It works while the environment holds the secret, so a typed row can be removed once the environment has it |
| `POST /integrations/{key}/test` | parent only, no PIN. Runs its `Check` once and answers `{state, missing?, at}` ("Telling what is wrong" below) |
| `POST /integrations/{key}/check` | runs its `Check` now and answers with the integration as it is afterwards |
| `POST /integrations/{key}/sync` | runs its `Sync` now, the same |
| `GET /integrations/{key}/fields/{field}/choices` | what a choice field can be set to, asked of the system |
| `GET /logs?subject={key}&level=debug` | its entries in the log (`docs/api.md`, the log) |
| `POST /integrations/{key}/authorize` | begins connecting the signed-in parent (section 6) |
| `DELETE /integrations/{key}/accounts/{personId}` | forgets a parent's connection |
| `GET /integrations/states` | any reader: each integration's key, name and state, built by the same code as the list above. The wall uses it to hide the widgets of a connection that is off (`docs/modules.md` section 7) |

A widget names the integration keys it needs (`needs` in `defineWidget`). Money names `ynab` and `actual`, and shows when either is on.

No endpoint returns a secret. Each integration's `secrets` says where each one stands: `{name, label, help?, isSet, source: environment|typed|none, setAt?, setBy?, canType, cannotTypeBecause?: environment|no_seal_key|environment_only, failure?}`.

**A module that is switched off uses nothing.** Its integrations leave the list, every endpoint above answers 404 for them, the job rests without asking the system anything, and a failure notice that was up comes down. What was read, the settings and the connections are kept, so switching it back on picks up where it was. All of that is the platform's (`declared` in `routes_integrations.go`, `whileOn` in the registry): a module never checks its own switch.

## 6. OAuth: a parent gives their own permission

Google and YNAB do not hand out a token to paste. A parent is sent to them, says yes, and is sent back with a code that the server trades for tokens.

```go
Secrets: []string{"CLIENT_ID", "CLIENT_SECRET"},
OAuth: &outside.OAuth{
	AuthURL:  "https://accounts.google.com/o/oauth2/v2/auth",
	TokenURL: "https://oauth2.googleapis.com/token",
	Scopes:   []string{"https://www.googleapis.com/auth/calendar.calendarlist.readonly", "https://www.googleapis.com/auth/calendar.events"},
	Params:   map[string]string{"access_type": "offline", "prompt": "consent"},
},
```

- **What changed, and what is held.** A run names what it added, changed and removed in `SyncReport.Changes` (`home.Added("event", title, calendarName)`, `home.Altered`, `home.Removed`); the platform keeps them with the run's line in the log, 150 at most. Never an amount of money, and never the words of something kept private. `Holds` is what it has brought in so far, read from the module's own tables: a `Label` ("Calendars"), a `List`, and an `Open` when one can be looked into (a calendar's events). Admin folds the list under the label and opens one beside the page; a module draws nothing for it.
- **An account is connected for a profile.** A parent starts it from Admin, Integrations and says whose it is (any of the family: a kid's school calendar is a kid's); whoever signs in at the system is the one giving the permission. It is a row in `integration_accounts`. `Check` and `Sync.Run` then run once per connected person, with `conn.PersonID` and `conn.AccountID` saying whose turn it is. A run that returns `SyncReport.Account` (an email address) names the connection, so a parent can tell which account is on which profile. `Shared: true` is for a system one connection serves the household for (the budget): connecting again replaces it.
- **The flow.** `POST /integrations/{key}/authorize` answers with the address to send the browser to, carrying a random `state` that is kept only as a hash, for ten minutes, good once. The system sends the browser back to `GET /integrations/{key}/authorize/callback`. That request has no session (it came from another site), so the state is what proves who was sent. The code is traded, the refresh token is sealed and kept, the integration is read once, and the browser goes back to Admin.
- **The redirect address** to register with the system is `PUBLIC_URL` + `/api/v1/integrations/<key>/authorize/callback`, built by one function (`kit.AuthorizeCallback`) that the authorize call and Admin both use. Google only accepts `https` or `localhost` there (`outside.OAuth.NeedsHTTPS`).
- **What Admin says to help.** An integration that takes OAuth carries `oauth: {redirectUrl?, canConnect, cannotConnectBecause?}` on `GET /integrations` (parent only, like the rest of that answer). `redirectUrl` is exactly what authorize sends, present even when connecting cannot work yet so it can be registered first, and absent only when the server has no `PUBLIC_URL`. `cannotConnectBecause` is the first of `no_seal_key` (no `INTEGRATIONS_SEAL_KEY`), `no_public_url`, `public_url_not_https` (the system takes only https and `PUBLIC_URL` is not, localhost aside) and `missing_client` (the client id or secret is in neither the environment nor typed). `kit.OAuthHelp` builds it.
- **Where the browser lands.** `GET /integrations/{key}/authorize/callback` always answers 303 to `PUBLIC_URL/admin/integrations?connect=<outcome>&integration=<key>`, never a page of its own and never anything the other system said: `done`; `denied` (the system sent `error=access_denied`); `expired` (the state is unknown, used, lapsed, or came from another browser); `failed` (any other `error`, a missing state or code, an unknown integration, a refused trade). Why it failed is in the server's log only.
- **When the redirect address is not registered at the other system.** The other system shows its own error page and never sends the browser back, so this server is never called and nothing lands on Admin. Nothing here can detect it. The fix is to register the `redirectUrl` that Admin shows, exactly (scheme, host, port and path), at the system, and connect again.
- **The refresh token** is sealed with AES-256-GCM under `INTEGRATIONS_SEAL_KEY` (32 random bytes in base64: `openssl rand -base64 32`) and bound to its integration and person, so a sealed value copied to another row does not open. An OAuth integration lists the variable as missing until the server has it. Change the key and every connection reads "It needs connecting again."
- **The access token** is never kept. It is held in memory until a minute before it runs out; `conn.JSON` buys a new one with the refresh token when it has, and once more if the system refuses one early. A system that hands back a new refresh token each time (YNAB) has it sealed and kept in place of the old one. The refresh runs in one transaction under the account row's lock (`SELECT ... FOR UPDATE`, with the in-process lock in front), so copies of the server never spend a rotating token twice: the second waits, then trades the token the first stored. The token call is bounded at 15 seconds from the moment the row is held, the wait for the row on its own at 20.
- **Scopes** that were granted are kept with the connection. When a build asks for more (the day the calendar is written to), Admin shows that parent as needing to connect again.
- **A permission taken back**, at the system or by a changed seal key, is `outside.ErrRevoked`: that person's connection fails with "It needs connecting again." and the others go on working.

### Telling what is wrong

`POST /integrations/{key}/test` runs the integration's `Check` once through `kit.Check` and answers `{state, missing?, at}`: `connected`; `not_set_up` (a key or setting is missing: nothing was sent); `wrong_key`; `missing_permission` (with `missing` naming the permission when the system did); `unreachable`; `needs_choice` (with `needs`, see above). The kind and its time are kept on the `integrations` row (`failure_kind`, `failure_missing`, `checked_at`) and sent on `GET /integrations` as `failureKind` and `failureMissing`; every sync records them too, so the failure sentence and the notice say which it was.

- **Which refusal is which.** `outside` keeps the status of a 401 or 403 and, for a 403 only, the name of a missing permission: the one thing taken from the body, and only when it looks like `^[a-z]+\.[a-z]+$` after the word "permission" (Immich: `Missing required permission: asset.read`). Nothing else of an answer is kept. `home.Integration.Refusals` maps a status to `home.WrongKey` or `home.MissingPermission` for a system that uses them differently; a status it does not list is a wrong key. Immich says `{403: MissingPermission}`; Seerr (403 wrong key, 401 none) and Mealie (401) use the default. Anything else that is not an answer is `unreachable`.
- **Sentences** (`kit/refusal.go`): wrong key "The key was not accepted. Check it, or type it again."; missing permission "The key works, but it is missing the permission asset.read." (or "...missing a permission."); a connection to be made again "It needs connecting again." (OAuth systems, whose key is not typed); no answer "It did not answer."

## 7. Testing one

The outside system is an `httptest.Server` the test runs; nothing reaches the internet.

```go
env := moduletest.New(t,
	apitest.WithOutside("https://api.ynab.com", fake.URL), // calls to the real address go to the fake
	apitest.WithSecrets(map[string]map[string]string{"ynab": {"CLIENT_ID": "id", "CLIENT_SECRET": "secret"}}))

apitest.Authorize(t, env.AsParent(t), "ynab", "a-code") // a parent connecting, as a browser would
```

A system whose address a parent sets (the example's almanac) is pointed at the fake through its field instead. Run the job from `env.Modules.Jobs()` and move `env.Clock` to make it due; assert on `GET /integrations`, the log and the notices. Make the fake answer 502 to see `failing`, refuse a refresh token to see "It needs connecting again.", and assert that no sentence a screen gets contains a secret, a token or the address, and that no call in the log carries a secret or a query. `internal/money/money_test.go` and `internal/calendar/calendar_test.go` are the worked ones.

### Running without an account

`internal/mock` holds stand-ins for outside systems with made-up data (Alex, Jo, Fi and Wren). `cmd/mock` serves them: `make mock` serves both on `MOCK_ADDR` (`make ports`; 8500 + `WORKER` for a worker), `make mock-ynab` and `make mock-google` one each. Another system is a package beside them, its made-up secrets and the addresses it takes over declared as a `home.StandIn` beside the module's `Integration` and listed in `modules.StandIns` (the server reads that, and never imports `internal/mock`: a test holds it), a line in `standIns` in `cmd/mock` and the paths it answers on in `both`.

- `internal/mock/ynab`: the sign-in page (`/oauth/authorize` sends the browser straight back with a code), `/oauth/token` (the code is taken only with the `redirect_uri` the sign-in was given, and a refresh token is good once), and the `/v1` calls the reader makes. A year of months, accounts, payees, transactions and scheduled ones.
- `internal/mock/google`: the sign-in address (`/o/oauth2/v2/auth`: told `account=alex` or `jo` it sends the browser back with a code, otherwise it asks which), `/token` (the code is taken only with the `redirect_uri` the sign-in was given; the refresh token is given once and never replaced, as Google's is, and only the access token given last is taken), and the Calendar API the calendar module calls: the calendar list, events read whole, by `updatedMin` or by sync token with paging, and events inserted, changed (one occurrence or the series), moved and deleted, all kept in memory. Alex sees Alex's own, Family, Fi and Wren; Jo sees Jo's own and Family, Fi and Wren (read only). Events are dated from the clock when it starts: some today and in the days round it, and the regulars of a week for twenty-six weeks from three weeks back. What was written is forgotten when it restarts.

- `internal/mock/immich`: the calls the idle module makes: the albums the key can read, `GET /albums/{id}` without its assets (as Immich 3.3.5 and 4.0.1 send it), the search `POST /search/metadata` (filter on `albumIds`, `size` up to 1000, `cursor`; the reply's `assets.items` and `assets.nextCursor`), a photo's preview and the faces of a photo (`GET /faces?id=`), with the key in `x-api-key` (anything else is a 401; a key without the permission a route needs is a 403 with Immich's "Missing required permission: ..."; `KeyWithoutAssetRead` is a second key that has album.read and asset.view only, which the search refuses, and `KeyWithoutFaceRead` has everything but the optional face.read, which `GET /faces?id=` refuses; the main key answers `/faces` with a small and a larger face for two of every three sample pictures and none for the third). An album named Dashboard with nine of the sample pictures (three each of wide, tall and square, drawn by `internal/idle`) one named Nothing yet with none, and one named Weekend away that is lopsided (five pictures, four portrait and one wide). Immich has no address of its own to reroute, since a parent types theirs: with `MOCK_IMMICH_URL` set, the address field defaults to `http://immich.stand-in`, which the app reroutes to the stand-in, and the key is a made-up one.
- `internal/mock/seerr`: the calls the movies module makes, with the key in `X-Api-Key` (none is a 401 and a wrong one a 403, both "needs connecting again"; `/status` and the poster proxy need none), and `X-API-User` to call as another user (an id nobody has is a 403): `/api/v1/status`, `/auth/me`, `/search` (films, a show and a person mixed, the show or person first), `/discover/movies` (with `primaryReleaseDateGte` and `Lte` and `sortBy`), `/discover/movies/upcoming`, `/movie/{id}` with TMDB's release dates under `releases` (a UK entry always first), `/request` (get with `take`, `skip`, `filter`, `mediaType`, `sort`, values Seerr does not list are a 400; post, which is kept until the stand-in restarts: approved at once as the administrator or with `userId` in the body, waiting for approval, status 1, with `X-API-User` of a plain user; a repeat is a 409; `/request/{id}/approve` and `/decline`), `/media` (`filter`, `take`, `skip`) and `/user`, and outside `/api/v1` the poster proxy `/imageproxy/tmdb/t/p/w500/<file>.jpg` (`image/jpg`, a 500 for a size or file it does not have, a 400 for another provider). It follows what a real Seerr 3.5.1 was seen to do, as written up on issue 476. Answers are shaped by Seerr's own OpenAPI file, page envelope included. Fourteen real films (title, year, running time and US certification typed by hand, each overview written for this repository) and invented ones for not rated, an empty certification, no US entry, adult and no poster; their ids are made up and are not TMDB's. Media statuses are spread (available, processing, pending, unknown and one number no code knows), requests cover statuses 1 to 5 from two plain users (and an administrator for the key) with no email and no avatar, and posters are drawn by the server in code, never taken from any real artwork. Like Immich, Seerr has no address of its own to reroute: with `MOCK_SEERR_URL` set, the address field defaults to `http://seerr.stand-in`, which the app reroutes to the stand-in, and the key is a made-up one.

- `internal/mock/mealie`: `/api/users/self`, the recipe list in Mealie's page envelope and a recipe by slug, with the token as a bearer (anything else is a 401). It holds the six dinners the dev seed saves (`meals.Dinners`, same ids and times, so a sync after the seed writes nothing) and some awkward ones: notes with no parsed ingredients as Mealie 3.33 sends them (quantity 0.0, no unit, food or originalText, the words in note and display, times ending in Z), a quantity of 0, steps with and without linked ingredients, times as words, a recipe over the ingredient cap, and one a test takes away (`Mock.Drop`, `Mock.Edit`, `Mock.FailList`). The photo route answers 404 until photos are synced. Mealie shares `/api/` with Immich in `make mock`; its paths are the longer ones.

- `internal/mock/homeassistant`: `GET /api/config`, `GET /api/states`, `POST /api/template` (only the one area template `internal/house` sends) and `POST /api/services/{domain}/{service}` for lights, locks, the garage cover, speakers, the heating and scenes, with the token as a bearer (anything else is a 401). It holds the sample house the dev seed saves (`house.SampleStates`, `house.SampleAreas`, same entity ids, so a sync after seeding finds the same things and replaces the seeded rows), and keeps changes in memory until it restarts. A scene sets the lights, the speakers and the locks the way its name says. Home Assistant shares `/api/` with Immich and Mealie: `cmd/mock all` gives it the exact paths.

Each is off unless its variable is set: `MOCK_YNAB_URL`, `MOCK_GOOGLE_URL`, `MOCK_IMMICH_URL`, `MOCK_SEERR_URL`, `MOCK_MEALIE_URL`, `MOCK_HOME_ASSISTANT_URL`, `MOCK_SPEECH_URL`, `MOCK_HEAR_URL`, `MOCK_READ_URL`, `MOCK_STRAVA_URL` (an `http` address with no path, such as `http://127.0.0.1:8590`; `make run MOCK_YNAB=yes MOCK_HEAR=yes` and the like sets them to `MOCK_ADDR`, one `MOCK_<NAME>=yes` for each). `MOCK_PUBLIC_URL` (same form) is the address the browser is sent to when it is not the one the app calls, as in a container deployment (README, "A staging build on the stand-ins"); without it the browser is sent to the variable's own address. With one set:

- the app reroutes the system's real addresses at start and logs once that it did (YNAB: `https://api.ynab.com`, `https://app.ynab.com`; Google: `https://accounts.google.com`, `https://oauth2.googleapis.com` and `https://www.googleapis.com/calendar`, the rest of `googleapis.com` stays where it is). The address a parent is sent to for sign-in is rerouted too, so it has to be one the browser can reach;
- it ignores `INTEGRATION_<KEY>_*` and uses a fixed made-up id and secret, so a real secret never goes to a stand-in;
- it refuses to start over a database that holds a real connection to that system, since its token would be sent to the stand-in;
- a connection made while it is set is marked `stand_in` on its `integration_accounts` row. A second start with the variable goes through. Without the variable, or with the system rerouted differently, that row is never sent to the real system and reads as needing to be connected again.

Restarting a stand-in forgets its tokens, so connect again. `TestConnectSyncAndRefreshAgainstTheStandIn` (YNAB) and `TestConnectSyncWriteAndRefreshAgainstTheStandIn` (Google) drive connect, sync and a refresh against them.

## 8. The integrations there are

| Key | Module | Reads | Pace |
|---|---|---|---|
| `ynab` | money | YNAB, OAuth, read-only, one connection for the household: a year of months with each month's income, the accounts, payees, transactions and what is scheduled, said in Money's own words (`internal/money/source`) by `internal/money/ynab`. A second budget app (Actual) is another `source.App` beside it (`docs/money/README.md`). Amounts are kept, and sent to a screen only when its reader is a parent (a PIN at the wall, the proxy or an admin token); everyone else is sent shares | hourly |
| `google_calendar` | calendar | Google Calendar, OAuth, both ways (it reads which calendars there are, and reads and writes their events; an event added, changed or removed on the dashboard is written to Google first, as the parent whose connection reads that calendar, and never to one that is hidden, read-only or shows only its times), each parent's own account: the calendars they can see into `calendar_feeds` (hidden until a parent shows one), and the events of the shown ones for a year back and two ahead into `calendar_events` | 15 minutes; 1 while a calendar screen is open |
| `strava` | fitness | Strava, OAuth (the owner's Strava app: `CLIENT_ID` and `CLIENT_SECRET`; scopes `read,activity:read_all`, which Strava wants as one comma-separated word), each parent connecting their own, read-only: the last 90 days of a person's activities every 30 minutes. A run becomes a run (meters to hundredths of a mile, moving time, and the miles one by one read from the activity, at most 20 activities looked into in one run, the rest by the next), a weight session a lift with no exercises; a walk, a ride and the rest are left. Only a parent's training is kept: a connection that is not an active parent's reads nothing. A hand-logged run that is the same run (same person and day, within a tenth of a mile, the nearest one) is never replaced or changed: it takes the activity's id and, if it has no miles one by one, those, and counts once; a lift takes the first hand lift of the day. The first read for a person takes away that person's seeded workouts and no one else's. Stand-in: `internal/mock/strava`, `MOCK_STRAVA_URL`. |
| `speech` | speech | The speech service that makes the audio for Read to me: Piper's own HTTP server (`POST /synthesize` answers a WAV, `GET /health` answers without a sound), run in the house (the compose profile `speech`), so no sentence leaves it. No secret. Fields: its address (default `http://speech:5000`) and the voice it was started with (default `en_US-kristin-medium`, public domain; only a name here, part of the cache key). `POST /speech/say` `{text}` (1 to 160 characters) answers `audio/wav` (16-bit mono PCM, `Cache-Control: no-store`; the page decodes the bytes with Web Audio, so it is no media source and has no address to link to; the server rewrites the engine's file as a plain RIFF file with a 44-byte header, the right lengths and a standard sample rate, so a streamed header of unknown length is fixed before it is answered) for an enrolled screen: the bare wall, a kid or a parent signed in on one, a locked screen too. A service token and the household's sign-in on no screen get 403. 404 while the module is off (it starts off) or not set up; 409 `speech_quiet` inside the wall's quiet hours for sounds (the calendar's setting: with Calendar switched off there are none); 429 `speech_busy` past 6 a minute for a screen or 2 at once, with `Retry-After`; 503 `speech_down` when the service does not answer; 422 for text empty once cleaned or too long. None raises a notice. The sentence, a hash of it and the audio are never logged or stored: the server keeps the last 64 answers (8 MB, a day) in memory, per copy, and forgets them when the module is switched off or the service or voice changes. The check and the sync are the same `GET /health`, every 5 minutes, so the integration's state says whether the screen may draw Read. Piper is GPL-3.0; the app only talks to it over HTTP in a container of its own. | 5 minutes |
| `hear` | voice | The speech-to-text service Talk hears through, run in the house: a whisper.cpp-style server (`POST /inference`, a multipart form with the WAV as `file`, answers `{text}`). The stack carries one, off by default: its own compose file, `deploy/compose.hear.yml`, switched on by naming it in `COMPOSE_FILE`, a whisper.cpp server (v1.9.6, built from its pinned commit, with the `base.en` model pinned by sha256) at `http://hear:8080`, on an internal network only the app joins, with no published port and its logs dropped (`deploy/hear/Dockerfile`, README, "Talk's hearing"). In-house, so the audio never leaves the house. No secret. One field, its address, with no default (its help names `http://hear:8080`): until a parent sets it, `POST /voice/listen` answers 404 `voice_hearing_off`. The check and the sync are `GET /health`, every 5 minutes; after a failure after 10 seconds, doubling up to the 5 minutes. The audio and the words are never logged or stored. Stand-in: `internal/mock/hear`, `MOCK_HEAR_URL`, which answers one fixed sentence. | 5 minutes |
| `read` | voice | The reading service Talk places a heard or typed sentence through, run in the house: a llama.cpp-style server (`POST /v1/chat/completions` with a grammar, answering the things to add). The stack carries one, off by default: its own compose file, `deploy/compose.read.yml`, switched on by naming it in `COMPOSE_FILE`, llama.cpp's server (its image by digest, build b13709, the one measured) with Qwen2.5 7B Instruct Q4_K_M (Apache 2.0, two files pinned by commit and sha256, baked into the image at build) at `http://read:8080`, started with one slot and no slots endpoint, prompt cache, web page, metrics or log, on an internal network only the app joins, with no published port and its logs dropped (`deploy/read/Dockerfile`, README, "Talk's reading"). About 4 GB of memory and 8 threads (`READ_THREADS`) for about 3 s a sentence. In-house, so the sentence never leaves the house. No secret. One field, its address (its help names `http://read:8080`): until a parent sets it, Talk places a sentence by its own rules. The check and the sync are `GET /health`, every 5 minutes; after a failure after 10 seconds, doubling up to the 5 minutes. A sentence has 20 seconds (the call's own `Timeout`). The server primes it with the instruction once, as soon as it first answers. The sentence and the answer are never logged or stored. Stand-in: `internal/mock/read`, `MOCK_READ_URL`. | 5 minutes |
| `mealie` | meals | Mealie, the family's own recipe server, with an API token (`API_TOKEN`; what it needs is the secret's `Help` in `internal/meals/mealie.go`, which Admin shows) and the address a parent types in Admin (the same rules as Immich's: http or https, no sign-in, query or fragment, redirects stay on the host). A second field, the link address, is what a parent's browser uses for Mealie; with it set, a parent is sent each recipe's `editUrl` (nobody else is). The whole recipe list is read each run (id, slug, name, `updatedAt`) and only recipes whose time differs from what is kept are fetched whole, mapped (`internal/meals/mealie_map.go`) and saved with `meals.Upsert`. The group slug comes from `groupSlug` in the `/api/users/self` answer, is kept in `worker_state` (`meals-mealie`) on each run, and the link is `publicUrl/g/<group slug>/r/<recipe slug>/` (Mealie answers 404 without the last slash); with no slug kept yet, there is no link. A recipe Mealie no longer lists is archived, and only when the whole list was read. A Mealie that lists no recipes archives every kept recipe, and so does a token whose user sees none (cook and prep are kept, and a recipe that returns is revived). The list is read up to 20 pages of 100; past that the run fails, writes "Mealie has more recipes than Meals reads" in the log (Admin, Logs) and archives nothing (Meals keeps at most 500 recipes anyway). A recipe over the caps is skipped and written in the log by its title. Each run writes a log line, also when nothing came: "Mealie listed N. Added A, changed C, archived R." (no address, no key). A connected Mealie that has never given a recipe shows the setup hint "Connected. Mealie shows this key no recipes."; it reads what is kept and makes no call. Mealie keeps each household's recipes private, so the key must be made as a Mealie user in the household that has the recipes (the secret's help says so). Archiving a recipe also drops its kept pictures. A token Mealie turns away reads "It needs connecting again." | 15 minutes |
| `immich` | idle | Immich, a family's own photo server, with an API key (`API_KEY`; the permissions it needs are the secret's `Help` in `internal/idle/immich.go`, which Admin shows: checked by removing each from a real key on Immich 3.3.5 and 4.0.1 on 2026-12-23, which answered 403 "Missing required permission: ..." for the one removed) and the address a parent types in Admin, which only a parent can set and which is the one outside address the server calls that is not fixed in code: it must be http or https with no sign-in, query or fragment, and a redirect to another host is never followed, so the key stays on that host. The album is the one a parent picked in Admin (the integration's `album` field holds its Immich id), and until one is picked, the one named in the idle settings ("Dashboard" until a parent changes it; matched by name, exactly first and then ignoring case), so a wall set up before picking existed keeps playing with no step: the next sync finds it by name and keeps its id. A parent picks from `GET /integrations/immich/albums` (the albums the key can see, sorted by name, at most 200, with `more` when there were more) and sees what a pick would play at `GET /integrations/immich/albums/{id}/preview` (up to six of its newest photos, nothing kept; 404 for an id the key does not see); both answer 200 with `state` connected, notSetUp, wrongKey or missingPermission (with `missing`) or unreachable, never Immich's words. A preview's bytes come only from `.../preview/photos/{photoId}/image`, for a photo among those six, through the same fetch as the wall's route. The pick is `PUT /integrations/immich` with `album` beside `url` (no PIN: it is not an Address field; a PUT replaces every field), which is checked before it is stored (an id of the shape Immich uses and one of the albums the key sees, else 422 with a sentence and nothing changed; empty clears the pick and the name is used again), and read at once (`Field.Resync`: the platform runs the Sync after a save that changed the field); `GET /integrations` shows the field's `valueName` and `valueCount` from what was last kept. The album is found in `GET /api/albums` and its pictures are read with `POST /api/search/metadata` (`filter.albumIds.any`, `filter.type` IMAGE, 250 a page, the `nextCursor` of one page asked for in the next, at most 12 pages; a page is kept small because the outside client reads at most 4 MiB of an answer and each item carries exif, and the item size was not measured on a real server); an album's own route no longer lists its assets, and the search's top-level `albumIds` and `page` are deprecated and cannot be sent with `filter`, so neither is used. Immich sends the newest taken first, and an album of more than 3000 pictures keeps the first 3000 in that order, without an error. What is read is the pictures' ids, sizes, a color from their ThumbHash and a checksum into `idle_immich_albums` and `idle_immich_photos`; the bytes are never kept. One more permission is optional, `face.read`: after the photos are kept, a second step asks `GET /api/faces?id={assetId}` for each photo not yet asked about at its checksum, at most 100 a run and for at most a minute (the rest wait for the next sync, so a faces question never delays the album), and keeps two numbers per photo and nothing else of a face: the center of the largest face as fractions 0 to 1 of its picture (`focus_x`, `focus_y`, whole ten-thousandths 0 to 10000; null when there is no face), with a flag that it was asked. The wall's list carries them as `focusX` and `focusY`. A key without `face.read` is refused once, the questions stop for that sync, and the log (Admin, Logs) says so when it begins and again when it ends, not every sync; no notice is raised and the sync succeeds. Whether Immich's box and image size share the served preview's orientation for a photo shot sideways is not confirmed. The wall's image route fetches each preview (`/api/assets/{id}/thumbnail?size=preview`, at most 4 MiB, ten seconds, JPEG, PNG or WebP only) so the key never leaves the server. A key Immich turns away reads "It needs connecting again." Until a sync has read an album the wall shows the sample photos. After that the wall never goes blank because of a setting, a rename or an upgrade: a Sync that cannot find the wanted album (name or id gone, or two albums with the name, of which none is taken) keeps the photos and the album it kept and fails with a sentence, and a pick or a changed name is swapped in one transaction only once its own read has succeeded. Names from Immich are cleaned of control and format characters and cut to 200 characters, and at most 2000 albums are read from its list before sorting. A connected Immich whose sync found the album and kept no photo shows the setup hint "Connected. That album has no photos." (it reads what is kept, makes no call, and a check alone never gives it). Changing the album in the idle settings reads it at once | hourly |
| `seerr` | movies | Seerr, the family's request manager, with Seerr's one administrator API key (`API_KEY`, where to find it is the secret's `Help` in `internal/movies/seerr.go`; sent as `X-Api-Key`: the strongest secret the server holds) and the address a parent types in Admin, under the same rules as Immich's (http or https, no sign-in, query or fragment, a redirect to another host never followed). Its Check asks `/auth/me`, because `/status` is public and would pass with a wrong key. A key Seerr turns away (401 or 403) reads "It needs connecting again." Posters come only through Seerr's image proxy, which needs no sign-in and works with Image Caching on or off, so the wall reaches Seerr and nothing else. Two settings a parent picks in Admin from Seerr's users (`request_user_id`, `kids_request_user_id`): asks are filed as them with `X-API-User`, so each waits for approval in Seerr (docs/api.md, Asking). Both are choice fields that are never required, so Seerr stays connected and the Sync runs with neither set; `GET /integrations` shows each one's `valueName` (the user's name, read from Seerr at most every 5 minutes, only for a picked user). Seerr's `Hint` gives `setupHint` "Asking is not set up. Pick who files asks." while it is connected and `request_user_id` is empty, or "Connected. Seerr shows this key no films." once that is set, a sync has succeeded and no film is kept (it reads what is kept and makes no call) | none yet |
| `webpush` | admin | The push services of phones' browsers (Apple, Google and Mozilla), `PublicOnly`, with a key of the server's own (`VAPID_KEY`, only from the environment; `homedashboard push-key` prints one) and a contact address they may write to (`subject`). It also needs `INTEGRATIONS_SEAL_KEY` and an https `PUBLIC_URL`. A phone's address is a secret and is kept sealed (`internal/push`) |

News headlines and stock prices (`internal/feeds`, under the Basic tiles module) are read through two seams in `internal/feeds/source`, `News` and `Quotes`. News is `internal/feeds/rss`: public RSS 2.0 and Atom feeds, keyed `news_headlines`. A tile's feed id is looked up in a short shipped list (`rss.Feeds`, NPR top stories first); an id not in the list reads the default, and a tile can never make the server fetch an address it sent. Stocks is `internal/feeds/yahoo`: Yahoo's public chart endpoint, keyed `stock_prices`, no key, one call per symbol with the symbol escaped as one path segment of the fixed host, and only the symbols on a board are asked for (so its Check asks nothing). Neither takes a secret or a field; both are offered in Admin and the tiles use them once the module's `sample` setting is off. A symbol Yahoo does not know is left out; a 429, an outage or an answer that is not a chart fails the read, so the cache shows the last good answer (`stale: true`) and no provider is named. Until a provider is set up, or with the module setting `sample: true` (the seed sets it), they answer `connected: false` or from a built-in sample. Answers are cached (ten minutes, one minute) and the last good one is sent as `stale: true` while a provider is down. A tile's feed and symbols arrive as query parameters; `newsFeed` and `stockSymbols` in the module's settings are the defaults.

A calendar two parents can both see is one feed, read through one of them; if that parent disconnects, the other's next sync takes it over with its settings. Between whole reads of the window (every six hours) only what changed is read.

## 9. Where this grows

These are not built. Each has a place to go, so a module that needs one extends the kit instead of working around it.

| Need | Where it goes |
|---|---|
| Writing to a system (an event onto a calendar) | the module's own endpoint, through `kit.ConnectAs(ctx, deps, key, personID)` and `conn.JSON` with a `Method` and a `Body`. Widen `OAuth.Scopes`; Admin then asks each parent to connect again. `calendar_feeds.can_write` and `calendar_events.etag` are already kept for it |
| A field that is a switch or a number | a kind on `home.Field` beside `Choices`, drawn by Admin with the `Form` base's field kinds |
| More than one account for one profile | `integration_accounts` is unique on the integration and the person; drop that and key a connection by the account's own name |
| Retries and backoff | inside `outside.Client`, once, with the retry count in `Call`. A job already runs again on its timer, so nothing needs it yet |
| A system that pushes to us (a webhook in) | an endpoint the module registers, authenticated with a secret declared in `Secrets`, that ends in the same store calls the sync uses |
| Pushing live state to screens (a light changing many times a minute) | a second message type on the event stream that carries the data, for the module's own screens to write into their cache. `docs/api.md` section 6 says when |
