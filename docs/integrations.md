# Outside systems

How the dashboard talks to anything that is not it: Home Assistant, a calendar, a budget. One scheme, so no module invents its own secrets, HTTP client or "is it connected" page. The worked example is the almanac in `internal/example`, driven by `TestTheExampleModuleReadsAnOutsideSystem`.

## 1. The three places things live

| What | Where | Why |
|---|---|---|
| Secrets: tokens, passwords, client secrets | the server's environment, `INTEGRATION_<KEY>_<NAME>` | a secret never reaches the database, a backup, a log line or a screen. On the cluster it is a Kubernetes secret |
| Settings that are not secret: an address, which calendar, how often | the `integrations` table, set by a parent in Admin | a parent can change them without a redeploy |
| What the system is and what it needs | the module's code, as a `home.Integration` | Admin, the checks and `kit.Connect` all read the one declaration |

`INTEGRATION_HOME_ASSISTANT_TOKEN` is the secret `TOKEN` of the integration `home_assistant`. The server reads every `INTEGRATION_` variable once at start (`internal/config`) and nothing else ever reads the environment for one.

A parent's own choices about a module (the store groceries are bought at) are still module settings (`kit.Settings`, `docs/api.md`). The `integrations` table is for what is needed to reach an outside system.

## 2. Declaring one

A service that uses an outside system implements `Integrations()`. The registry collects them; nothing else lists them.

```go
func (s *Service) Integrations() []home.Integration {
	return []home.Integration{{
		Key:     "home_assistant",
		Name:    "Home Assistant",
		Detail:  "Weather, sensors and controls.",
		Secrets: []string{"TOKEN"},
		Fields: []home.Field{
			{Key: "url", Label: "Address", Help: "Where it answers, such as http://ha.local:8123.", Required: true},
		},
		Check: s.ping,
	}}
}
```

- `Key` is lower-case words joined by underscores. It names the integration in the environment, the database and the URL.
- `Secrets` are names, never values. Each must be in the environment before the integration counts as set up.
- `Fields` are what Admin asks a parent for. Every field is text; `Default` is what it is until someone sets it, and `Required` means there is no default worth having.
- `Check` asks the system something cheap. Admin's "Check now" runs it. Leave it nil for a system that cannot be asked.

Declaring one puts it in Admin under Integrations, in place of the "planned" entry with the same key if the plan named it (`home.PlannedIntegrations`).

## 3. Reaching it

```go
conn, err := kit.Connect(ctx, s.deps, "home_assistant")
if err != nil {
	return err // outside.ErrNotConfigured, naming what is missing
}
var states []state
err = conn.HTTP.JSON(ctx, outside.Call{
	URL:    conn.Setting("url") + "/api/states",
	Bearer: conn.Secret("TOKEN"),
}, &states)
```

- `conn.Setting(key)` is a field's value or its default. `conn.Secret(name)` is an `outside.Secret`: it can be sent, and it cannot be printed. Formatting, logging and JSON all give `[secret]`.
- `conn.HTTP` is the one client (`internal/outside/client.go`): the caller's context, a ten-second timeout, a bounded body, JSON in and out. A system that wants its key under another header takes it in `Call.Header`.
- A call fails as one of three errors, wrapped with the host and the status and never the body or the credentials: `outside.ErrNotConfigured` (nothing was sent), `ErrRefused` (401 or 403: the token is wrong), `ErrUnreachable` (everything else).

No module imports `net/http` to make a call, reads `os.Getenv`, or builds its own client.

## 4. A job that reads from one: `kit.Sync`

Most integrations are a job that pulls on a timer. It is `kit.Sync` around the work:

```go
worker.Job{Name: "calendar.sync", Every: 5 * time.Minute, Run: func(ctx context.Context) error {
	return kit.Sync(ctx, s.deps, "google_calendar", s.pull)
}}
```

`kit.Sync` does the parts every sync would otherwise repeat:

| When | It |
|---|---|
| the integration is not set up | does nothing and returns nil. Admin already says what it needs |
| the work succeeds | records it, takes down the failure notice if one was up |
| the work fails | records why, raises one `admin.integration` notice for the parents (the same notice however often it repeats), and returns the error for the job's log line |
| the state changes (began failing, came back) | tells open Admin screens to read the list again |

What a screen is told about a failure is one of three fixed sentences ("It did not answer."). The error itself, which may name an address, stays in the log.

A handler that needs the system right now (a parent presses "turn the lights off") uses `kit.Connect` and answers a missing set-up with `kit.When(err, outside.ErrNotConfigured, "Home Assistant is not set up yet.")`.

## 5. What Admin shows

`GET /integrations` (parents only) lists every integration of a module that is switched on, then what is planned. Each has a `state`:

| State | Means |
|---|---|
| `planned` | the plan names it and no module has built it |
| `needs_setup` | a secret is missing from the environment (`missingEnv` names the variables) or a required field is empty |
| `ready` | set up, not tried yet |
| `connected` | it answered the last time it was tried |
| `failing` | it did not; `failure` says why in a sentence |

`PUT /integrations/{key}` sets its fields. `POST /integrations/{key}/check` runs its `Check` now and answers with the integration as it is afterwards. There is no endpoint that takes or returns a secret.

## 6. Testing one

The outside system is an `httptest.Server` the test runs; nothing reaches the internet.

```go
env := moduletest.New(t, apitest.WithModules(listed),
	apitest.WithSecrets(map[string]map[string]string{"example_almanac": {"TOKEN": "sesame"}}))
```

Set its address through the endpoint as a parent would, run the job from `env.Modules.Jobs()`, and assert on `GET /integrations` and the notices. Make the fake answer 502 to see `failing`, and assert that no sentence a screen gets contains the token or the address.

## 7. Where this grows

These are not built. Each has a place to go, so a module that needs one extends the kit instead of working around it.

| Need | Where it goes |
|---|---|
| OAuth (Google, Strava): a refresh token that changes | the client id and secret stay in the environment. The refresh token is the one secret that must be written at run time, so it needs a column of its own on `integrations`, encrypted with a key from the environment, and a `/integrations/{key}/authorize` pair of endpoints. Do not put it in `settings` |
| A field that is not text (a choice, a switch) | a `Kind` on `home.Field`, drawn by Admin with the `Form` base's field kinds |
| Retries and backoff | inside `outside.Client`, once, with the retry count in `Call`. A job already runs again on its timer, so nothing needs it yet |
| A system that pushes to us (a webhook in) | an endpoint the module registers, authenticated with a secret declared in `Secrets`, that ends in the same store calls the sync uses |
| Pushing live state to screens (a light changing many times a minute) | a second message type on the event stream that carries the data, for the module's own screens to write into their cache. `docs/api.md` section 6 says when |
