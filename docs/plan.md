# Family Home Dashboard: build plan

Draft 1, 2026-12-14. Built from `docs/requirements.md`; IDs in brackets refer to that file.

**Stack (D-5):** Colton's `go-mantine-homedashboard` template. Go with huma for typed routes and OpenAPI, Postgres via pgx with goose migrations, React 19 + Mantine 9 + TanStack Query, generated wire types, all shipped as one distroless image. `make check` is the gate.

What the template does not include and Phase 0 adds: authentication, WebSocket live updates, background sync workers, outgoing webhooks, and the cluster manifests.

## 1. Architecture

```
Wall screen (Pi 5, Chromium kiosk) ──kiosk token──┐
Phones / laptops ──Authentik SSO──────────────────┤
                                                   ▼
                                    Traefik internal (silverhollow.xyz)
                                                   │
                                     ┌─────────────┴──────────────┐
                                     │  dashboard (one container)  │
                                     │  Go API + embedded React UI │
                                     │  background sync workers    │
                                     └──┬──────────┬───────────┬──┘
                                        │          │           │
                                  Postgres     LiteLLM      speech-to-text
                                  (CNPG)     (local LLM)    (new service)
                                        │
        Integrations: Home Assistant · Google Calendar/Gmail · YNAB (later Actual)
                      Immich · Strava · Plex · ntfy · recipe platform
```

- **One deployable.** The Go binary serves the API and the built React app. A single image keeps the cluster footprint to one app plus its database.
- **The dashboard owns its own data**: profiles, tasks, chores, rewards, goals, meal plan, groceries, freezer inventory. External systems are synced into Postgres by background workers, so the UI stays fast and still renders when an integration is down [DEV-8].
- **Integrations are adapters** behind small interfaces (budget, calendar, photos, fitness, smart home). YNAB and Actual are two implementations of the same budget interface [D-1].
- **Live updates** reach every open screen over a WebSocket, so a chore ticked on a phone appears on the wall immediately.
- **The server is the hub, and API-first** [PLT-5..6]. The wall screen is only one client. Every action is an API call, documented and usable with service tokens, so n8n, phone shortcuts and future tools can read and write the same data.
- **Events go out as webhooks** [PLT-7]. The server announces things like "task assigned" or "chore done"; n8n listens and does the follow-up, such as a phone notification through ntfy.
- **n8n carries the long tail** [PLT-8]. Built into the server: anything the screen needs live or fast (Home Assistant, calendars, budget, photos, Seerr). In n8n: periodic or one-off glue (Gmail scanning for action items and deliveries, StrongLifts or other imports, notifications, grocery export to other apps).
- **AI goes through LiteLLM only**, never Ollama directly, so the planned AI rework doesn't break the dashboard [AI-3].

## 2. Identity and access

| Who | How they prove it | What they get |
|---|---|---|
| Wall screen | Kiosk device token [PRO-8] | Family view, anyone's normal dashboard by tapping a face [PRO-3] |
| Parent at the wall | Tap face, then PIN [PRO-6] | Admin, real budget numbers, YNAB approvals, for a few minutes [PRO-7] |
| Parent on phone or laptop | Authentik SSO | Their dashboard; sensitive areas open without a PIN, since SSO already proved who they are |
| Kids | Tap face | Their own dashboard only |

Authentik is the source of truth for people and permissions [PRO-9]. Every family member is an Authentik user, kids included (with no password, so they cannot log in to anything else). Authentik groups such as `dashboard-parents` and `dashboard-kids` decide what each person can do. The dashboard reads users and groups from Authentik with a service account, and its admin console writes changes back [PRO-12].

A PIN is a lightweight sign-in as that user [PRO-11]: the dashboard checks it and opens a short session with that person's Authentik permissions, valid only inside the dashboard and only on a kiosk device. It is not an Authentik password, so a 4-digit code can never open the rest of the homelab [PRO-10].

## 3. Screens

1. **Family home**: today's schedule, weather, tonight's dinner, chores and family reward progress, tasks, goal progress, budget bars without amounts, now playing, house status, face tiles, mic button.
2. **Personal dashboard** (per face): what is needed from me today; returns to family home when idle [PRO-4].
3. **Idle**: photo collage from Immich; dim and sleep driven by Home Assistant sensors [IDL-1, DEV-6].
4. **Section pages**: calendar, meals and groceries, chores, goals, home and speakers, money.
5. **Admin console** (PIN or SSO): profiles, integrations, chores and rewards setup, goals, kids' Plex review queue [ADM-1..5].

Layout is one responsive app: a wide grid for the 4K wall, stacked cards on phones.

## 4. Phases

Each phase ends with something usable on the wall.

### Phase 0: Foundation
- API with service tokens and outgoing webhooks, so n8n can plug in from the start.
- Repo, CI (lint, test, image build in Woodpecker), cluster deployment by beekeeper conventions, Postgres, backups.
- Auth: kiosk token, Authentik header trust, people and groups synced from Authentik, PIN sessions.
- App shell: family home with placeholder tiles, face tiles, personal dashboard, idle timeout, light/dark.
- Admin console: profiles.
- **Usable result:** the app runs on a laptop and phone at a real URL, with profiles and PIN unlock working.

### Phase 1: Daily life
- Google Calendar for both parents, including Flighty flights [CAL-1..3, CAL-5].
- Weather and dark/presence sensing from Home Assistant [WTH-1, DEV-6, DEV-9].
- Built-in tasks with parent assignment [TSK-1..3].
- Idle photo collage from a dedicated Immich album [IDL-1..2].
- **Usable result:** worth mounting on the wall.

### Phase 2: Kids and chores
- Weekly and monthly chores with automatic resets, tap to complete, parent undo [CHR-1..3].
- Shared family reward with thresholds [CHR-4..5], rotating teams and travel mode [CHR-6..7].
- Kids' personal dashboards built around chores.
- Movie approval: pull in the `household` Plex review queue [MOV-1, D-7].
- Movie search and requests through Seerr, new releases, and parent approval of kids' requests [MOV-2..4].

### Phase 3: Meals and groceries
- Evaluate Mealie versus built-in recipes, then weekly meal plan and tonight's dinner [MEA-1..2, MEA-5..6].
- Freezer inventory [MEA-3].
- Grocery list grouped by usual store, with per-store export [MEA-4, MEA-7, MEA-10].
- Send recipe to phone by QR code; investigate AirDrop via the Mac mini [MEA-8..9].

### Phase 4: Home and speakers
- Status, quick controls, scenes [HA-1..4].
- WiiM/Linkplay speaker control [HA-6].
- Cameras and doorbell pop-up [HA-5].

### Phase 5: Money
- YNAB sync; home-screen bars without amounts; PIN for real numbers [FIN-1..3, FIN-5..7].
- Transaction list and approval [FIN-4].
- Actual Budget adapter when the migration completes.

### Phase 6: Goals
- Goals with deadlines broken into weekly sub-goals [GOL-1..5, GOL-8].
- Logging by tap; automatic progress from YNAB, Strava and Home Assistant sensors [GOL-7, GOL-9].
- Habits [GOL-6]; StrongLifts import endpoint [GOL-10].

### Phase 7: Voice and AI
- Deploy a local speech-to-text service on the cluster [AI-6].
- Mic button: speech to text, then the local model turns it into actions (add several tasks, grocery items, log a run) with an on-screen confirmation before anything is saved [AI-1..2].
- Gmail, as n8n workflows calling the server: action items proposed for a parent to accept; package deliveries [CAL-4, CAL-6].
- Daily briefing [AI-4].

### Hardware track (parallel, any time after Phase 0)
- Pick and buy the touchscreen within the $1,000 budget; Pi 5 kiosk image; mount; microphone; a light and presence sensor for Home Assistant if none is in the living room.

## 5. Ordering rationale

- Voice is last because it acts on tasks, groceries and goals, so those must exist first, and it needs new cluster infrastructure.
- Money is mid-plan because the YNAB to Actual migration is still in progress; waiting reduces rework.
- Chores come early because they are what gets the kids using the screen.

## 6. Risks and unknowns

| Risk | Mitigation |
|---|---|
| Local model reliability on multi-step voice requests | Always show a confirmation list before saving; test against Qwen 2.5 14B first |
| First voice request is slow after the model unloads | Show a clear "thinking" state; consider keeping the model warm at busy times of day |
| GPU is AMD; speech-to-text options on ROCm are narrower than on NVIDIA | Speech models are small enough to run on CPU if needed; decide in Phase 7 |
| Google OAuth for two accounts, and Gmail scopes are sensitive | A self-owned Google Cloud project; read-only scopes; tokens stored encrypted |
| Gmail content sent to an LLM | Local model only, as already decided |
| Camera streams in a browser | Use Home Assistant's stream endpoints; scope carefully in Phase 4 |
| AirDrop from the Mac mini may not be scriptable | QR code is the baseline and is sufficient on its own |
| Crouton and StrongLifts have no known API | Recipe platform change; manual or self-fed strength logging |
| 4K touch performance on a Pi 5 | Keep animations light; test on real hardware early |

## 7. Open items before Phase 0

1. Where the repo and image builds live: GitHub or Gitea and Woodpecker.
2. Authentik group and permission design.
3. Remote access through the external ingress: leaning yes, not needed until after Phase 0.

Decided: hostname `home.silverhollow.xyz`.
