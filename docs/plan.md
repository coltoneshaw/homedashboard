# Family Home Dashboard: plan

Updated 2026-12-22 to the accepted module queue and the owner's 22 December answers. Where this file and an older doc disagree, this file and `requirements.md` win. IDs in brackets refer to `docs/requirements.md`.

**Stack (D-5):** the owner's `go-mantine-homedashboard` template. Go with huma, Postgres via pgx and goose, React 19, Mantine 9 and TanStack Query, one distroless image. `make check` is the gate.

## 1. The date

**Monday 28 December 2026: the whole app, tested.** Goals has its own date: working for the first Sunday reset on **3 January 2027**.

## 2. The queue

Built in this order. Each module has one tracking issue that lists its open issues and PRs.

| # | Module | Tracking |
|---|---|---|
| 1 | Money | [#36](https://github.com/coltoneshaw/homedashboard/issues/36) |
| 2 | Goals | [#35](https://github.com/coltoneshaw/homedashboard/issues/35) |
| 3 | Chores | [#45](https://github.com/coltoneshaw/homedashboard/issues/45) |
| 4 | Calendar | [#47](https://github.com/coltoneshaw/homedashboard/issues/47) |
| 5 | My page | [#60](https://github.com/coltoneshaw/homedashboard/issues/60) |
| 6 | Today | [#61](https://github.com/coltoneshaw/homedashboard/issues/61) |
| 7 | Meals | [#67](https://github.com/coltoneshaw/homedashboard/issues/67) |
| 8 | Admin | [#62](https://github.com/coltoneshaw/homedashboard/issues/62) |
| 9 | House | [#68](https://github.com/coltoneshaw/homedashboard/issues/68) |
| 10 | Movies | [#63](https://github.com/coltoneshaw/homedashboard/issues/63) |
| 11 | Fitness | [#46](https://github.com/coltoneshaw/homedashboard/issues/46) |
| 12 | Idle photos and themes | [#64](https://github.com/coltoneshaw/homedashboard/issues/64) |
| 13 | Boards a parent makes | [#65](https://github.com/coltoneshaw/homedashboard/issues/65) |
| 14 | Voice | [#66](https://github.com/coltoneshaw/homedashboard/issues/66) |

Two tracks sit beside the queue: **Platform** (shared components, the tile checklist, build and test tooling, upkeep; [#37](https://github.com/coltoneshaw/homedashboard/issues/37)) and **Release path** ([#38](https://github.com/coltoneshaw/homedashboard/issues/38)).

After the queue, two lines:

- **On the wall at home.** At home only for the 28th.
- **After the 28th.** Away from home on phones; Gmail action items and package deliveries; approving transactions in Money; Actual Budget, in that order.

## 3. What done means

A module is done when:

1. Every screen and tile runs on real server data.
2. Every tile passes the shared tile checklist.
3. Server tests and a real-browser end-to-end test pass on main.
4. QA has checked each screen against its approved design at wall, laptop and phone size.
5. Security has reviewed anything touching sign-in, visibility, money or an outside service.
6. Its Admin pages work.

## 4. Plug-in rules

- Modules never import each other. They meet through typed contracts (`docs/modules.md`).
- A tile is declared once, as a widget, and every board that shows it uses that declaration.
- Outside connections are built against a recorded stand-in and leave out their widgets, from the wall and the gallery, until the connection is on [DEV-8]. The owner decided this on 22 December: it replaces the "not connected yet" notice on a tile.
- Shared parts are built once, by Platform. A module does not build its own.

## 5. What each module is, as decided on 22 December

- **Money.** YNAB only, on made-up data until the owner's key is in. Approving transactions and Actual Budget are out of the first version. Percentages and words on the wall, never an amount, for the family view and anyone who is not a parent [FIN-2]; amounts only to a parent behind the PIN [PRO-7].
- **Goals.** All eight phases for 3 January. A miss must be easy to see on a year grid; that needs an approved design and does not hold the date.
- **Chores.** A spin costs 20 stars. No weekly limit and no parent swap; the 14 December proposal is closed. The real wall starts empty and the parents fill in jobs, star values and rewards in Admin.
- **Calendar.** Google Calendar is the only source; events typed into Admin are not built. A parent can add, change and remove events from the wall behind the PIN. "Time to leave" before an event is the first alert allowed to interrupt the screen; the doorbell pop-up comes after it.
- **My page.** A person's own page. A parent's page also shows what is waiting on them as a parent.
- **Today.** One board of widgets the whole family shares. The board is fixed: it does not change layout by time of day, and there is no Today per person. A widget may carry its own show times.
- **Meals.** Recipes come from Mealie on the owner's cluster; Crouton is left behind. The wall and Today show dinner only; breakfast and lunch show inside the Meals page and while planning the week.
- **Admin.** Plain Mantine forms and tables at `/admin` for every module [ADM-5, ADM-6].
- **House.** Kids use lights, scenes and speakers freely. Locks, the garage and the thermostat ask for a parent's PIN, and so does a scene that unlocks a door or opens the garage.
- **Movies.** A kid's request waits for a parent. New releases are a widget that can be added to any board. The review queue starts empty; nothing is moved over from the old `household` app.
- **Fitness.** A module with a Workout screen of its own (history, the training plan, strength numbers) and a glance that shows whether each parent is on pace this week. Each parent connects their own Strava.
- **Idle photos and themes.** The idle wall is a collage of several photos, not one large photo. Theme presets stay as in section 8.
- **Boards a parent makes.** A parent can make, name and remove their own boards for the 28th.
- **Voice.** The one thing it must do well: say several things at once and they are all added, after one confirm step.

## 6. Architecture

```
Wall screen (Pi 5, Chromium kiosk) ──device token──┐
Phones / laptops ──Authentik SSO or enrolled──────┤
n8n and scripts ──service token───────────────────┤
                                                   ▼
                                    Traefik internal (example.com)
                                                   │
                                     dashboard (one container): Go API + embedded React UI,
                                     workers, live events, webhook delivery
                                                   │
                                        Postgres            webhooks out to n8n
```

- **Where it runs.** The dashboard and Postgres run on the living-room Raspberry Pi, which also drives the wall screen; the proxy stays in the cluster [PLT-2].
- **One deployable.** The Go binary serves the API and the built React app.
- **The dashboard owns its data.** Outside systems are synced into Postgres by workers, so the UI stays fast and still renders when an integration is down [DEV-8].
- **Integrations are adapters** behind small interfaces, each with a recorded stand-in for tests.
- **Live updates** reach every open screen as server-sent events. Events only say what changed; each screen asks again with its own permissions.
- **API first** [PLT-5..6]: every action is a documented API call usable with service tokens. Events also go out as signed webhooks [PLT-7].
- **AI goes through LiteLLM only** [AI-3].

## 7. Identity and access

| Who | How they prove it | What they get |
|---|---|---|
| Wall screen, or any enrolled browser | Device token, set once by scanning a code from Admin [PRO-8] | Family view; anyone's normal dashboard by tapping a face [PRO-3]; ticking jobs; spending stars [CHR-25] |
| Parent at the wall | Tap face, then PIN [PRO-6] | Admin, parents-only goals, and later real budget numbers, for a few minutes [PRO-7] |
| Anyone opening their own private goal | Their own PIN | That goal only |
| Parent on phone or laptop | Authentik SSO, once the cluster work is done; an enrolled browser plus PIN until then | Their dashboard and Admin without a second prompt |
| Kids | Tap face | Their own dashboard |
| n8n and scripts | Service token | Read, write or admin scope |

- A PIN is a lightweight sign-in as that person [PRO-11]. It works only on an enrolled device, never as an Authentik password [PRO-10]. Wrong tries lock that device's pad: 5 in any 15 minutes, 20 in any day (`docs/api.md`, "Wrong PINs").
- The unlocked state ends after 90 idle seconds on the wall's own screens, after five idle minutes in Admin or on a phone or laptop, after thirty minutes regardless, and whenever the screen returns to the family view [PRO-7]. Only taps and typing count as activity, so a screen left open in Admin locks itself.
- Authentik headers are trusted only when the feature is switched on, the request comes from the configured proxy, and it carries a shared secret the proxy adds after sign-in. The wall and the phones come through the same proxy, so the address alone is not proof.
- The server decides what the wall may see. Parents-only goals are sent only as a count. A private goal is sent only as "A private goal" [GOL-18]. Health calendar entries are sent as "Appointment". Money goals are sent as words, boxes and months, never amounts [FIN-2]; Money's budget carries amounts only when the reader is a parent [PRO-7].
- A parent may set, change or remove anyone's PIN from Admin, the other parent's included (the owner's ruling, 24 and 28 Dec). The cost: a parent who resets the other's PIN can sign in as them, so a private goal is private from the kids and the wall, not from the other parent. Every such change to another person is written to Admin's log, naming who did it and for whom, and at least one parent can always sign in.
- The first parent and the first screen are created from the command line, so a real install never needs the sample family.
- In this build people are kept in the dashboard's own table with a field linking each to an Authentik user. Making Authentik the source of truth waits for the cluster work [PRO-9, PRO-12].


## 8. How the main pieces work

**Stars and rewards** [CHR-20, CHR-22..25]
- Every job ticked adds stars to one family bank. A weekly job earns 1 and a monthly job 3; both are set in Admin. Stars carry over; jobs start fresh weekly on Monday and monthly on the 1st.
- Anyone at the wall can spend, after one "are you sure" tap. No PIN. The bank never goes below zero; a parent can refund or adjust in Admin.
- A tick counts at once with no approval. Anyone can un-tick the same day; after that a parent undoes it in Admin [CHR-3].

**Goals** [GOL-11..22]
- The year's word, three pillars, goals, and a this-week slice for each goal. Six kinds: reach a number, keep a rhythm, follow a plan, stay under, make time, look forward. The server works out one written status for each.
- Visibility: on the wall, parents only, or just me. Anyone at the wall can log progress; only the owner or a parent changes a goal. Money goals are logged only by a parent, and the wall gets boxes and a percentage, never the figures.
- The Sunday reset is one screen: how last week went, a check-in on each goal, and setting up next week [GOL-13].

**Themes** [DEV-14, ADM-16]: six presets (Everyday, Christmas, Valentine's, Easter, Halloween, Birthday) swap the banner, four colors and the top decoration. Layout and person colors never change. A preset turns on by its dates; Admin can switch one off, show one now, or copy one. A birthday wins over a season.

**Read to me** [PLT-30]: one switch in the dock. While on, a tap reads the words aloud instead of acting. Browser speech for now, behind an interface so a local voice can replace it.

**Idle** [PRO-4]: a personal page returns to the family view after 90 idle seconds. Other wall screens wait 15 minutes. The Sunday reset and an open recipe stay put.

**Layout** [DEV-10, PLT-32]: every wall screen is designed at 2560 x 1440 and scales to fit. On a laptop or phone the blocks stack and the page scrolls. Every screen is a board of tiles (`docs/modules.md`).

## 9. Risks

| Risk | Mitigation |
|---|---|
| The wall design does not shrink well to a phone | One shared kit with sizes in design units; QA checks every screen at wall, laptop and phone size |
| 4K touch performance on a Pi 5 | One scaled canvas, light animation (the wheel is the heaviest); test on real hardware early |
| A five-year-old spends the stars by accident | One confirmation tap; parents can refund in Admin |
| A 4-digit PIN is weak | Works only on enrolled devices, short sessions, lockout, and guards the dashboard only |
| Browser speech sounds poor or is missing on the Pi | Read to me sits behind an interface |
| Local model reliability on multi-step voice requests | Always show one confirm list before saving |
| Google OAuth for two accounts, and Gmail scopes are sensitive | A self-owned Google Cloud project; read-only scopes; tokens stored encrypted |
| Camera streams in a browser | Use Home Assistant's stream endpoints |
| Several modules built side by side could collide | One tile checklist, contracts instead of imports, migration numbers claimed on the tracking issue before a branch starts |

## 10. Open items

1. Household timezone defaults to America/Chicago.
2. Theme run dates are the draft ones [how-we-use-it 6.6].
3. Profile photos wait; faces are initials, as drawn [PRO-1].
4. Hardware: touchscreen within the $1,000 budget, Pi 5 kiosk image, mount, microphone, and a light and presence sensor for Home Assistant if none is in the living room.
5. Where image builds live, and the Authentik group design [PRO-9].

Decided: the hostname is supplied at deploy time; the repo uses the placeholder `home.example.com`.
