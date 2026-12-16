# Family Home Dashboard: build plan

Draft 2, 2026-12-14. Built from `docs/requirements.md`, `docs/how-we-use-it.md` and the approved designs in `docs/design/` (interview round 23). IDs in brackets refer to the requirements file.

**Stack (D-5):** Colton's `go-mantine-homedashboard` template. Go with huma for typed routes and OpenAPI, Postgres via pgx with goose migrations, React 19 + Mantine 9 + TanStack Query, generated wire types, all shipped as one distroless image. `make check` is the gate.

What the template does not include and Phase 0 adds: authentication, live updates, background workers, outgoing webhooks, a seed command and the wall's own component kit.

What changed since Draft 1: the screens are now the approved designs (dock, Today with a timeline, stars and a reward shop, six goal kinds under three pillars, theme presets, Read to me). The build is modular, wall first, scaling down to laptop and phone [PLT-31, PLT-32]. Admin is a large part of the product [ADM-6]. The first build runs on the dashboard's own data; integrations follow one at a time.

## 1. What this build delivers, and what waits

| Delivered now, working end to end on real Postgres data | Waits for credentials or cluster work |
|---|---|
| People and profiles, with colours, roles and PINs [PRO-0..3] | Authentik as the source of truth and write-back [PRO-9, PRO-12] |
| Kiosk device token, PIN step-up with lockout, trusted Authentik headers behind config, service tokens [PRO-6..8, PRO-10..11, PLT-6] | Cluster manifests, CI in Woodpecker, backups |
| Tasks assigned by parents [TSK-1..3] | Google Calendar and Gmail [CAL-1..6] |
| Chores, weekly and monthly, teams and rotation, travel mode [CHR-1..3, CHR-6..7] | Home Assistant: live weather, dark and presence sensing, controls, cameras [WTH-1, DEV-6, DEV-9, HA-1..6] |
| Family star bank, reward shop, surprise wheel [CHR-20, CHR-22..25] | YNAB and Actual, real amounts, approvals [FIN-1..7] |
| Goals: six kinds, pillars, the year's word, visibility, decision status, this-week slice, Sunday reset [GOL-1..20] | Strava and StrongLifts sync [GOL-7, GOL-9, GOL-10] |
| Meals: week plan, tonight's dinner, prep steps with lead time, recipes, QR to a phone [MEA-1, MEA-2, MEA-8, MEA-20, MEA-21] | Groceries by store, freezer, a recipe platform [MEA-3, MEA-4, MEA-6, MEA-7, MEA-10] |
| Calendar on the dashboard's own events table, entered in Admin, fed through a provider interface [CAL-2] | Immich photo collage and screen sleep [IDL-1..3, DEV-7] |
| Theme presets by date, forced on or off, copied [DEV-14, ADM-16] | Movies: Plex review queue and Seerr [MOV-1..4] |
| Read to me, using the browser's own speech [PLT-30] | Voice: speech-to-text, the local model, a local read-aloud voice [AI-1..6] |
| Idle return to the family view, live updates, outgoing webhooks [PRO-4, PRO-7, PLT-7] | n8n workflows built on those webhooks [PLT-8] |
| Admin console for everything the wall shows [ADM-1..2, ADM-4..6, ADM-10..18] | Admin for movies, money, voice and the audit log [ADM-19..21] |
| A seed command that loads the sample family, so the wall looks like the designs | The family's real goals, chores and dates [how-we-use-it 6.4] |
| Light and dark [DEV-5] | |

Where a waiting integration feeds something on screen, the seam is already there as a small Go interface with a hand-entered implementation: calendar, weather, and budget months for goals. The screen says "not connected yet" instead of showing made-up data [DEV-8]. House, Movies and Money are honest "not connected yet" screens in the wall style.

## 2. Architecture

```
Wall screen (Pi 5, Chromium kiosk) ──device token──┐
Phones / laptops ──Authentik SSO or enrolled──────┤
n8n and scripts ──service token───────────────────┤
                                                   ▼
                                    Traefik internal (silverhollow.xyz)
                                                   │
                                     ┌─────────────┴──────────────┐
                                     │  dashboard (one container)  │
                                     │  Go API + embedded React UI │
                                     │  workers, live events,      │
                                     │  webhook delivery           │
                                     └──────┬──────────────┬──────┘
                                            │              │
                                        Postgres     webhooks out to n8n
                                         (CNPG)

  Later, each behind an adapter: Home Assistant · Google Calendar/Gmail · YNAB (later Actual)
                                 Immich · Strava · Plex/Seerr · LiteLLM · speech services
```

- **One deployable.** The Go binary serves the API and the built React app.
- **The dashboard owns its own data**: people, tasks, chores, stars and rewards, goals, meals, calendar entries, themes. External systems are synced into Postgres by background workers, so the UI stays fast and still renders when an integration is down [DEV-8].
- **Integrations are adapters** behind small interfaces. This build ships the interfaces the screens already need (calendar, weather, budget months) with hand-entered data. YNAB and Actual will be two implementations of the same budget interface [D-1].
- **Live updates** reach every open screen as server-sent events, so a chore ticked on a phone appears on the wall at once. Events only say what changed; each screen then asks for fresh data with its own permissions.
- **The server is the hub, and API-first** [PLT-5..6]. Every action is a documented API call, usable with service tokens.
- **Events go out as webhooks** [PLT-7]: task assigned, chore done, reward chosen, goal progress, reset finished. Signed, retried, and listed in Admin. n8n does the follow-up [PLT-8].
- **Features are modules.** Each area (chores, rewards, goals, meals, calendar, themes) has its own tables, API file and screens, and plugs into shared seams: one to-do list across sources, one star bank, one set of wall components.
- **AI goes through LiteLLM only** when voice arrives [AI-3].

## 3. Identity and access

| Who | How they prove it | What they get |
|---|---|---|
| Wall screen, or any enrolled browser | Device token, set once by scanning a code from Admin [PRO-8] | Family view; anyone's normal dashboard by tapping a face [PRO-3]; ticking jobs; spending stars [CHR-25] |
| Parent at the wall | Tap face, then PIN [PRO-6] | Admin, parents-only goals, and later real budget numbers, for a few minutes [PRO-7] |
| Anyone opening their own private goal | Their own PIN | That goal only |
| Parent on phone or laptop | Authentik SSO, once the cluster work is done; an enrolled browser plus PIN until then | Their dashboard and Admin without a second prompt |
| Kids | Tap face | Their own dashboard |
| n8n and scripts | Service token | Read, write or admin scope |

- A PIN is a lightweight sign-in as that person [PRO-11]. It works only on an enrolled device, never as an Authentik password [PRO-10]. Five wrong tries lock that person on that device for five minutes, doubling up to an hour.
- The unlocked state ends after 90 idle seconds on the wall's own screens, after five idle minutes in Admin or on a phone or laptop, after thirty minutes regardless, and whenever the screen returns to the family view [PRO-7]. Only taps and typing count as activity, so a screen left open in Admin locks itself.
- Authentik headers are trusted only when the feature is switched on, the request comes from the configured proxy, and it carries a shared secret the proxy adds after sign-in. The wall and the phones come through the same proxy, so the address alone is not proof.
- The server decides what the wall may see. Parents-only goals are sent only as a count. A private goal is sent only as "A private goal" [GOL-18]. Health calendar entries are sent as "Appointment". Money goals are sent as words, boxes and months, never amounts [FIN-2].
- A private goal is private from the other parent too. To make that true, a parent's PIN can be changed only by that parent; a forgotten one is reset from the command line. Parents can always reset a kid's PIN.
- The first parent and the first screen are created from the command line, so a real install never needs the sample family.
- In this build people are kept in the dashboard's own table with a field linking each to an Authentik user. Making Authentik the source of truth waits for the cluster work [PRO-9, PRO-12].

## 4. Screens

A dock runs along the bottom of every wall screen: eight destinations, Talk to me, Read to me, and a face per person with a badge for what is left today [DEV-11].

| Dock item | Route | In this build |
|---|---|---|
| Today | `/today` | Drafted on sample data. Everyone's day on a timeline, dinner tonight and what to get ahead on, the week with each night's dinner, a card per person with quick to-dos and one goal [MEA-21, GOL-12] |
| Calendar | `/calendar` | Drafted on sample data: today, the week ahead and the month |
| Chores | `/chores` | Drafted on sample data. A card of jobs per person, jobs up for grabs, the star bank, the reward shop, the surprise spin |
| Meals | `/meals`, `/stock` | Drafted on sample data: week plan, dinner picker, groceries, and what is in the freezer, fridge and pantry |
| Goals | `/goals`, `/goals/:person` | Drafted on the 2027 plan. Family goals first, a face filters to one person [GOL-16]; each goal is a tile that can be resized, opened full screen, logged, edited and removed. Also `/goals/year` (Our year) and `/goals/reset` (Sunday reset). Goals kept behind the parent PIN are counted on the wall and shown only in Money |
| House | `/house` | Drafted on sample data until Home Assistant is connected: lights by room, scenes, speakers, cameras, doors and other signals |
| Movies | `/movies` | Drafted on sample data until the movie library is connected: Friday's film, what is at home, new releases, asking and a parent's yes |
| Money | `/money` | The budget read from YNAB, as the server sends it to whoever is asking: the month by category, money goals, requests waiting for a yes (those still sample). The page and each category are the parents' until one of them shows it to someone (`docs/visibility.md`). Percentages and words only, never an amount |
| A face | `/me/:person` | Drafted on sample data: what's next, my day, my jobs and stars, my goals. Adults also get quick to-dos and a way into Admin |
| Talk to me | | Says voice is not connected yet |
| Read to me | | Works on every wall screen: turn it on, tap any words to hear them [PLT-30] |

Every screen above runs on sample data held in the browser; none is wired to the API yet.

Wall layout [DEV-10, PLT-32]: every wall screen is designed at 2560 x 1440. On a big screen the whole design scales to fit. On a laptop or phone the same blocks stack and the page scrolls; the dock stays at the bottom.

Components [PLT-31]: blocks, pills, avatars, check rows, progress boxes, day and month rows, ladders, the dock and the theme provider live in one shared kit. Screens are assembled from it, not drawn one by one.

Admin [ADM-5, ADM-6] is plain Mantine forms and tables at `/admin`, for a laptop or phone: People, Chores, Tasks, Rewards, Goals, Our year, Meals, Calendar, Themes, Devices and tokens, Webhooks, Integrations. The two drawn admin boards (Rewards, Themes) fix the fields and wording, not the look.

Not built yet: the idle photo collage, voice capture, and the phone-specific polish beyond stacking.

## 5. How the main pieces work

**Stars and rewards** [CHR-20, CHR-22..25]
- Every job ticked adds stars to one family bank, shown in the colour of whoever the job belongs to. A weekly job earns 1 and a monthly job 3; both are set in Admin.
- Stars carry over. Only the jobs start fresh, weekly on Monday and monthly on the 1st [CHR-2].
- The reward shop lists rewards with star prices. Anyone at the wall can spend, after one "are you sure" tap. No PIN.
- A surprise spin costs 20 and lands on any reward on the wheel. The server picks the result.
- The bank can never go below zero. A parent can refund a reward or adjust the bank in Admin [ADM-12].
- A tick counts at once with no approval. Anyone can un-tick the same day; after that a parent undoes it from the list of done jobs in Admin [CHR-3]. The wall ticks for today only.

**Travel** [CHR-7]: a trip is entered once, under Chores. It excuses or hands over that person's jobs for those days, and shows on the week and the calendar by itself.

**Goals** [GOL-11..20]
- Structure: the year's word, three pillars (financial, physical, relational health), goals, and a this-week slice for every goal.
- Six kinds, each drawn and scored its own way: reach a number (boxes), keep a rhythm (day boxes and a streak), follow a plan (a ladder of steps), stay under (months kept), make time (months it happened, or the day it is planned), look forward (sleeps and a get-ready list).
- Each goal shows one written status: On track, Needs a push, or Limit reached / Behind. The server works it out.
- Visibility: on the wall, parents only, or just me. Decision status: proposed, agreed, deferred, declined. Proposed and agreed goals show on the wall, with a "Draft" note while any are still proposed.
- Anyone at the wall can log progress. Only the owner or a parent changes a goal [GOL-17]. Money goals are the exception: only a parent logs to them, and the wall gets boxes and a percentage, never the figures [FIN-2].
- A plan's later weeks ("next week's runs") are set on the goal's own screen, which the Sunday reset links to [GOL-8]. Every part of a goal can also be edited in Admin, including which goal shows on a person's Today card [ADM-6].
- The Sunday reset is one screen with three blocks: how last week went, a check-in on each goal, and setting up next week (meals, travel, chore teams) [GOL-13].

**Themes** [DEV-14, ADM-16]
- Six ready-made presets: Everyday, Christmas, Valentine's, Easter, Halloween, Birthday. A preset swaps the header banner and greeting, four colours (background, accent, dark surfaces, shadow) and the top decoration. Layout and person colours never change.
- A preset turns on by itself on its dates. Admin can switch one off, show one now until told to stop, and copy one to make a new one. A birthday wins over a season on the day.

**Read to me** [PLT-30]: one switch in the dock. While it is on, a tap anywhere reads the words aloud instead of acting. It uses the browser's speech for now, behind an interface so a local voice service can replace it.

**Meals** [MEA-20]: a meal can carry prep steps with a lead time. A step shows on the right day as a tag on the week, as "Get ahead" on Today, and as a to-do for whoever it is assigned to. Steps can be added at the wall while planning, with no PIN.

**Idle** [PRO-4]: a personal dashboard returns to the family view after 90 idle seconds. Other wall screens wait 15 minutes. The Sunday reset and an open recipe stay put, and a phone or laptop never changes screen by itself.

## 6. Phases

Each phase ends with something usable.

### Phase 0: Foundation (four steps)
Built as a small skeleton first (the shared data shapes), then the backend and the wall's component kit side by side, then a short joining step that proves a real browser can enrol and unlock. One builder could not hold all of it at once.
- Restructure the template so features land in separate files; remove the sample notes feature.
- Auth: device tokens, PIN sessions with lockout, Authentik header trust behind config, service tokens [PRO-6..8, PRO-10..11].
- People, devices and settings in Admin [ADM-2, ADM-10, ADM-18].
- The shared wall kit, the scaling wall shell, the dock, the theme provider, Read to me, idle return, light and dark [PLT-30..32, PRO-4, DEV-5].
- Live updates, the event bus that webhooks hang off, the worker runner, the shared to-do list and star bank, the seed command.
- **Usable result:** a browser can be enrolled as the wall, faces and PIN unlock work, parents can manage people and devices, and the empty wall already looks like the designs.

### Phase 1: The wall on its own data (seven packages, built side by side)
Each package is built in its own working copy with its own database, so the seven cannot disturb each other.
1. Chores and tasks [CHR-1..3, CHR-6..7, TSK-1..3].
2. Stars, rewards and themes: the Chores screen, the wheel, Admin for rewards and themes [CHR-20..25, DEV-14].
3. Calendar, weather and webhooks: the Calendar screen, hand-entered events and weather behind provider interfaces, signed webhooks [CAL-2, WTH-1, PLT-7].
4. Meals: week plan, prep steps, recipes, QR [MEA-1..2, MEA-8, MEA-20..21].
5. Goals: the Goals screen, one goal, new goal, six kinds [GOL-1..19].
6. Our year, the Sunday reset, and the "not connected yet" screens [GOL-13, GOL-15, GOL-20].
7. Today and the personal dashboards [PRO-2..5, MEA-21, GOL-12].
- **Usable result:** after `make seed` the wall looks like the screenshots, and a family can run chores, stars, meals, goals and the Sunday reset by hand from the wall, a laptop or a phone.

### Phase 2: Onto the cluster
- Deployment by beekeeper conventions, CloudNativePG, backups, CI.
- Authentik forward-auth switched on; people linked to Authentik users; write-back investigated [PRO-9, PRO-12].
- **Usable result:** running at `home.silverhollow.xyz` [D-8], worth mounting on the wall.

### Phase 3: Calendar and house signals
- Google Calendar for both parents, including Flighty flights, through the calendar provider [CAL-1..3, CAL-5].
- Weather, dark and presence from Home Assistant [WTH-1, DEV-6, DEV-9].
- Idle photo collage from a dedicated Immich album; screen sleep [IDL-1..3, DEV-7].
- **Usable result:** the wall fills itself in and behaves well at night.

### Phase 4: Movies
- The `household` Plex review queue, Seerr search and requests, new releases, parent approval [MOV-1..4, D-7].

### Phase 5: Meals and groceries
- Evaluate Mealie; grocery list grouped by usual store with export; freezer inventory [MEA-3..7, MEA-10].

### Phase 6: Home and speakers
- Status, quick controls, scenes, WiiM speakers, cameras and doorbell [HA-1..6].

### Phase 7: Money
- YNAB sync behind the budget interface; bars without amounts; PIN for real numbers; approvals [FIN-1..7].
- Budget-fed goals take over from hand-entered months. Actual Budget adapter when the migration completes [D-1].

### Phase 8: Fitness
- Strava runs and workouts tick goal steps by themselves; StrongLifts import through the API [GOL-7, GOL-9, GOL-10].

### Phase 9: Voice and AI
- A local speech-to-text service; the mic button turns speech into actions with a confirmation before saving [AI-1..2, AI-6].
- A local voice for Read to me.
- Gmail as n8n workflows calling the server; daily briefing [CAL-4, CAL-6, AI-4].

### Hardware track (parallel, any time after Phase 1)
- Buy the touchscreen within the $1,000 budget; Pi 5 kiosk image; mount; microphone; a light and presence sensor for Home Assistant if none is in the living room.

## 7. Ordering rationale

- Everything the dashboard owns comes first, because it needs no credentials and it is what the family touches every day. The designs can be judged on a real screen before any integration exists.
- Chores and stars are in the first build because they are what gets the kids using the screen.
- Goals are in the first build because the 2027 plan starts in January and the Sunday reset is what keeps goals alive.
- Calendar is the first integration because Today leans on it most.
- Money is late because the YNAB to Actual migration is still in progress.
- Voice is last because it acts on tasks, meals and goals, and needs new cluster infrastructure.

## 8. Risks and unknowns

| Risk | Mitigation |
|---|---|
| Seven packages built side by side could collide | A foundation pass gives every package its own files, fixed plug-in points and naming rules; shared files are generated or written once; each builder has its own working copy, database and ports |
| The wall design does not shrink well to a phone | One shared kit with sizes in design units; stacked layout checked on every screen; admin is plain Mantine |
| 4K touch performance on a Pi 5 | One scaled canvas, light animation (the wheel is the heaviest); test on real hardware early |
| A five-year-old spends the stars by accident | One confirmation tap; parents can refund in Admin |
| A 4-digit PIN is weak | Works only on enrolled devices, short sessions, lockout, and it guards the dashboard only |
| Browser speech sounds poor or is missing on the Pi | Read to me sits behind an interface; a local voice service replaces it in Phase 9 |
| Hand-entered calendar and weather go stale | Hand-entered weather shows only on the day it was typed, then the wall says "Weather not connected"; the Google and Home Assistant adapters are the first integrations |
| Local model reliability on multi-step voice requests | Always show a confirmation list before saving |
| Google OAuth for two accounts, and Gmail scopes are sensitive | A self-owned Google Cloud project; read-only scopes; tokens stored encrypted |
| Camera streams in a browser | Use Home Assistant's stream endpoints; scope carefully in Phase 6 |
| Crouton and StrongLifts have no known API | Recipe platform change; manual or self-fed strength logging |

## 9. Open items

Choices made to get the first build moving. Each is easy to change in Admin or in one place in the code.

1. Household timezone defaults to America/Chicago.
2. A personal dashboard returns to the family view after 90 idle seconds [PRO-4]. Other wall screens after 15 minutes; the Sunday reset and a recipe never.
3. A weekly job is done once a week, a monthly job once a month. The best streak counts weeks in a row.
4. No limit on spins per week and no parent swap [CHR-21 is still Proposed].
5. The Everyday header pill counts stars and this week's weekly jobs ("18 stars · 2 of 22 jobs done" with the sample data); a theme greeting replaces it.
6. Theme run dates are the draft ones [how-we-use-it 6.6].
7. Profile photos wait; faces are initials, as drawn [PRO-1].
8. The adult dashboard reuses the kid layout [how-we-use-it 6.7].
9. Every task has an assignee, so every task shows on someone's card [TSK-2]. A shared "Everyone" card for unowned tasks is the alternative.
10. A trip moves that person's "cover when away" jobs to the other parent and excuses the rest for the week.
11. Christmas runs December 1 to 26 as drawn; on the 26th the banner still says "Merry Christmas".
12. A kid's "just me" goal is hidden from the wall and from siblings, not from parents.

Still open from Draft 1:

1. Where the repo and image builds live: GitHub or Gitea and Woodpecker.
2. Authentik group and permission design [PRO-9].
3. Remote access through the external ingress: leaning yes.

Decided: hostname `home.silverhollow.xyz`.
