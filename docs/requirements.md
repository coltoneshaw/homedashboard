# Family Home Dashboard: requirements log

Living document. Requirements are logged as they come up, then mapped to phases once the interview is done.

Status key: **Decided** (agreed), **Proposed** (suggested, not confirmed), **Open** (needs an answer).

Where this file and the owner's 22 December answers disagree, the answers win (rows marked 22 December). The interview rounds in section 5 stay as a record.

Sources: `spec` = the original "2027 Family Home Dashboard" write-up, `interview` = answers given in conversation.

## 1. Vision

A wall-mounted, touch-first family dashboard in the living room that also works on phones and laptops. Anyone in the family should be able to walk up and immediately see what's happening today, what needs doing, what's coming up and what we're working toward together. It supports the 2027 "Year of Intentional Living".

## 2. Decisions so far

| ID | Decision | Status |
|---|---|---|
| D-1 | The budget is mid-migration from YNAB to Actual. Build against YNAB first, behind a provider interface so Actual can replace it | Decided |
| D-2 | Todoist is no longer in use. Tasks must be easy for the whole family and must not need extra subscriptions | Decided |
| D-3 | Tasks are built into the dashboard's own database, with optional Google Tasks sync later | Decided |
| D-4 | Apple Reminders is skipped (no server API) | Proposed |
| D-5 | Built from the owner's `go-mantine-homedashboard` template: Go API (huma) and a React + Mantine UI shipped as one binary, with Postgres | Decided |
| D-7 | The existing `household` Go app (kids' Plex review queue) is not moved into this dashboard. Its review queue starts empty (MOV-5) | Decided |
| D-8 | Hostname is supplied at deploy time (placeholder `home.example.com` in the repo) | Decided |
| D-6 | First deliverable is a plan, no code until it is agreed | Decided |

## 3. Requirements

### Devices and display

| ID | Requirement | Source | Status |
|---|---|---|---|
| DEV-1 | Runs on a living-room touchscreen (27–32", 4K, Raspberry Pi 5, Chromium kiosk) | spec | Decided |
| DEV-2 | Same app works on mobile and laptops | interview | Decided |
| DEV-3 | Touch-first: large targets, recognizable icons, readable across the room | spec | Decided |
| DEV-4 | Usable by a 5- and 7-year-old | spec | Decided |
| DEV-5 | Light and dark modes | spec | Decided |
| DEV-6 | When the room is dark the screen switches to dark mode and dims; late at night or with nobody around it turns off; touch or motion wakes it | interview | Decided |
| DEV-9 | Light level and presence come from Home Assistant sensors, not hardware wired to the Pi | interview | Decided |
| DEV-7 | Automatic screen wake and sleep | spec | Decided |
| DEV-10 | The wall UI is designed for the 27-inch 4K panel at 1.5x scaling (2560 x 1440 layout); kiosk zoom stays adjustable | interview | Decided |
| DEV-14 | Themes are preconfigured presets (Christmas, Valentine's, Easter, Halloween, Birthday, plus the everyday default). A preset swaps a set of components: the header banner, the colour scheme (background, accent, dark surfaces, shadow) and the top decoration. Layout and each person's colour never change. Presets turn on by date, can be forced on or off in Admin, and can be copied to make new ones | interview | Decided |
| DEV-11 | A bottom dock holds navigation, voice and faces, so the kids can reach them | design | Proposed |
| DEV-12 | No more than four blocks on a wall screen; anything more goes on its own page | interview ("very crammed") | Proposed |
| DEV-13 | Visual style: bright outlined blocks with a day timeline ("Blocks + timeline"). Colour means a person; yellow means the whole family | interview | Decided |
| DEV-8 | Degrades gracefully when an integration is unavailable. A widget of a connection that is off or never set up is hidden from the wall and the gallery (22 December); one that is on but failing keeps its tile and shows the error notice | spec | Decided |

### Profiles and access

| ID | Requirement | Source | Status |
|---|---|---|---|
| PRO-0 | Four profiles to start: two parents and two kids. Nobody else yet, but more can be added in admin | interview | Decided |
| PRO-1 | Each family member has a profile with a face/photo and a colour | interview, spec | Decided |
| PRO-2 | Kids' faces sit on the home screen; tapping one opens that child's personalized dashboard | interview | Decided |
| PRO-3 | Tapping a face opens that person's normal dashboard with no PIN. A PIN only unlocks more (step-up), it is never needed for everyday use | interview | Decided |
| PRO-4 | A personal dashboard flips back to the family dashboard after inactivity | interview | Decided, timeout Open |
| PRO-5 | A child's dashboard shows what is needed from them (chores, tasks, schedule) | interview | Decided |
| PRO-6 | A parent PIN unlocks the admin console, real budget numbers and YNAB approvals | interview | Decided |
| PRO-8 | The wall screen authenticates with its own long-lived kiosk device token, not a person's login. Phones and laptops use Authentik single sign-on | interview | Decided |
| PRO-9 | Authentik is where people and what they can do are defined. Every family member, kids included, is an Authentik user; groups there set their permissions in the dashboard | interview | Decided, group design Open |
| PRO-11 | A PIN is a lightweight sign-in as that Authentik user: it opens a short, dashboard-only session with that person's permissions. It must be very easy to use | interview | Decided |
| PRO-12 | The dashboard's admin console can create and edit people by writing to Authentik, so there is one source of truth without having to use Authentik's own UI | interview | Proposed |
| PRO-10 | A PIN never works as an Authentik login for other apps. It is accepted only on a device holding a kiosk token, and locks out after repeated wrong attempts | interview | Proposed |
| PRO-7 | The unlocked state ends on its own after a short idle period and when the screen returns to the family view | interview | Proposed |

### Admin console

| ID | Requirement | Source | Status |
|---|---|---|---|
| ADM-1 | An admin console for parents | interview | Decided |
| ADM-2 | Create and edit profiles (name, photo, colour, PIN, role) | interview | Decided |
| ADM-3 | Configure integrations (connect accounts, pick calendars, budget, etc.) | interview ("other things") | Proposed |
| ADM-4 | Configure chores, rewards, thresholds and goals | spec | Proposed |
| ADM-5 | Admin is plain and functional (standard Mantine forms and tables). It does not use the wall's playful style, and is used from a laptop or phone, not the wall | interview | Decided |
| ADM-6 | Admin is a large part of the product: everything the wall shows must be editable there without touching the database | interview | Decided |
| ADM-10 | People: profiles, colours, photos, PINs, roles, birthdays, link to Authentik user | interview | Proposed |
| ADM-11 | Chores: job list, who does it, weekly or monthly, teams and rotation, stars per job | interview | Proposed |
| ADM-12 | Rewards: reward list, star prices, on-wheel flag, spin cost, manual bank adjustment, redemption history | interview | Proposed |
| ADM-13 | Meals: recipes, week plan, prep steps with lead time, usual store per grocery item | interview | Proposed |
| ADM-14 | Goals: pillars, the year's word and guiding question, goal visibility, review rhythm, dates to protect | interview | Proposed |
| ADM-15 | Calendar: which calendars feed the wall, how each maps to a person, what is hidden or shown under a neutral label | interview | Proposed |
| ADM-16 | Themes: list of presets, on or off, run dates, show now, copy a preset and edit its banner, colours and decoration | interview | Decided |
| ADM-17 | Integrations: connect and check status of Home Assistant, YNAB, calendars, Immich, Strava, Seerr, speakers, n8n webhooks | interview | Proposed |
| ADM-18 | Devices: kiosk tokens, idle timeout, dark sensing, which screens a device shows | interview | Proposed |
| ADM-19 | Movies and money: approval queues and their rules | interview | Proposed |
| ADM-20 | Voice: review what the mic heard and what it did, undo | interview | Proposed |
| ADM-21 | Audit: who changed what and when | proposed by Claude | Proposed |

### Idle and ambient mode

| ID | Requirement | Source | Status |
|---|---|---|---|
| IDL-1 | When inactive, the wall shows a collage of several family photos, not one large photo | interview, 22 December | Decided |
| IDL-2 | Photos come from one dedicated Immich album (e.g. "Dashboard") that the family adds to. It does not exist yet; create it with a few test photos at build time | interview | Decided |
| IDL-3 | Touch (or presence) returns to the family home screen | spec | Proposed |

Note: the interview said the dashboard "needs to be inadvice and show a photo collage". This is logged as "when inactive". Correct it if it meant something else.

### Tasks

| ID | Requirement | Source | Status |
|---|---|---|---|
| TSK-1 | Parents can assign tasks to each other and to the kids | interview | Decided |
| TSK-2 | Household tasks, reminders and responsibilities visible on the dashboard | spec | Decided |
| TSK-3 | No extra subscriptions needed for the family to use tasks | interview | Decided |

### Chores and rewards

| ID | Requirement | Source | Status |
|---|---|---|---|
| CHR-1 | Yellow weekly chores and blue monthly chores | spec | Decided |
| CHR-2 | Recurring chores with automatic resets | spec | Decided |
| CHR-3 | Child-friendly completion: a tap counts immediately, with no parent approval step. Parents can undo it | interview | Decided |
| CHR-4 | One shared family reward: everyone's chores fill the same weekly and monthly progress | interview | Decided |
| CHR-5 | Configurable reward thresholds | spec | Decided |
| CHR-6 | Rotating parent/child teams | spec | Decided |
| CHR-7 | Travel mode when Alex is away | spec | Decided |
| CHR-20 | Reward progress is shown as stars: every job ticked lights a star in that person's colour; stars are banked as a family (CHR-22) | interview | Proposed |
| CHR-21 | Parents keep a reward menu in Admin. The family either picks from the menu or spins a wheel of the same rewards. A spin costs 20 stars. There is no weekly limit and no parent swap; the 14 December proposal of one spin a week with a parent swap is closed | 22 December | Decided |
| CHR-22 | Each reward has its own star price, so bigger rewards take longer to earn. Stars go into one family bank and carry over from week to week; the family spends or saves them together. Spin cost and star-per-job values are set in Admin | interview | Decided |
| CHR-24 | Parents' jobs earn stars for the family bank the same way the kids' do | interview | Decided |
| CHR-25 | Spending stars needs no PIN. The PIN exists so real numbers (money) are never shown to someone who walks up; it is not a gate on rewards | interview | Decided |
| CHR-23 | Parents edit rewards in Admin: name, star price, whether it is on the wheel, plus star rules (stars per weekly and monthly job, spin cost) | interview | Decided |
| CHR-26 | The real wall starts empty. Parents fill in jobs, star values and rewards in Admin. Sample data is for the seed command only | 22 December | Decided |
| PLT-30 | Read to me: a button on every wall screen; when on, tapping any text reads it aloud instead of acting on it, for kids who cannot read it yet. Voice should come from a local text-to-speech service | interview | Decided |
| PLT-31 | The UI is built from modular, reusable components (blocks, person chips, task rows, progress charts, dock, theme provider) shared across screens, not one-off pages | interview | Decided |
| PLT-32 | One responsive UI: designed first for the 27-inch wall (2560 x 1440 layout), and it scales down to laptop and phone | interview | Decided |

### Calendar and travel

| ID | Requirement | Source | Status |
|---|---|---|---|
| CAL-1 | Family schedule from Google Calendar. Google Calendar is the only source: events typed into Admin are not built | spec, 22 December | Decided |
| CAL-7 | Calendar is not read-only: a parent can add, change and remove events from the wall behind the PIN | 22 December | Decided |
| CAL-8 | "Time to leave" before a calendar event is the first alert allowed to interrupt the screen. The doorbell pop-up (HA-5) comes after it | 22 December | Decided |
| CAL-2 | Work travel, vacations and family logistics shown | spec | Decided |
| CAL-3 | Both parents' Google calendars appear everywhere a schedule is shown | interview | Decided |
| CAL-4 | Both parents' Gmail is read to surface important things: action items proposed as tasks or events for a parent to accept | interview | Decided |
| CAL-5 | Flights come from Google Calendar, where Flighty already puts them. No separate flight parsing | interview | Decided |
| CAL-6 | Package deliveries are pulled from Gmail onto the dashboard | interview | Decided |

### Weather

| ID | Requirement | Source | Status |
|---|---|---|---|
| WTH-1 | Weather shown on the dashboard, sourced from Home Assistant | interview | Decided |

### Meals

| ID | Requirement | Source | Status |
|---|---|---|---|
| MEA-1 | Weekly plan. The wall and Today show dinner only; breakfast and lunch show inside the Meals page and while planning the week | spec, 22 December | Decided |
| MEA-2 | Tonight's dinner shown prominently | spec | Decided |
| MEA-3 | Freezer meal inventory | spec | Decided |
| MEA-4 | Grocery list is built into the dashboard, added to by tap or voice | interview | Decided |
| MEA-8 | Send a recipe from the dashboard to a phone: a QR code that opens or downloads it is the baseline | interview | Decided |
| MEA-9 | AirDrop-style delivery through the Mac mini relay, if it proves feasible | interview | Proposed, needs research |
| MEA-7 | The grocery list exports as simple lists grouped by store | interview | Decided |
| MEA-10 | Items remember their usual store (e.g. toilet paper at Costco, other things at Trader Joe's), and the list is grouped by store. Start simple and refine the grouping over time | interview | Decided |
| MEA-5 | Accommodates work travel and busy evenings | spec | Decided |
| MEA-6 | Recipes come from Mealie on the owner's cluster. Crouton is left behind | 22 December | Decided |
| MEA-20 | A meal can carry prep steps with a lead time (crock pot: start by 9 am; thaw the night before). Steps show on Today and the week plan on the right day, and can be assigned to a person as a task | interview | Decided |
| MEA-21 | Today shows the whole week's dinners under the week plan | interview | Decided |

### Finances

| ID | Requirement | Source | Status |
|---|---|---|---|
| FIN-1 | Pull budget data from YNAB only, on made-up data until the owner's key is in. Actual Budget is not in the first version | 22 December | Decided |
| FIN-2 | Home screen shows visuals only (e.g. bar charts), no real amounts | interview | Decided |
| FIN-3 | A PIN is required to see actual numbers | interview | Decided |
| FIN-4 | Show YNAB transactions. Approving them from the dashboard is out of the first version and comes after 28 December | 22 December | Deferred |
| FIN-5 | Monthly spending against budget, remaining discretionary | spec | Decided |
| FIN-6 | Emergency fund progress, savings and project goals | spec | Decided |
| FIN-7 | Annual spending priorities | spec | Decided |

### Fitness

| ID | Requirement | Source | Status |
|---|---|---|---|
| FIT-1 | Fitness is a module with a Workout screen of its own: history, the training plan and strength numbers | 22 December | Decided |
| FIT-2 | A glance shows whether each parent is on pace this week | 22 December | Decided |
| FIT-3 | Each parent connects their own Strava | 22 December | Decided |

### Today, My page and boards

| ID | Requirement | Source | Status |
|---|---|---|---|
| TDY-1 | Today is one board of widgets the whole family shares. The board is fixed: it does not change layout by time of day, and there is no Today per person. A widget may carry its own show times (a tile that shows only at set days and hours, COL-119) | 22 December | Decided |
| TDY-2 | A parent's own page also shows what is waiting on them as a parent | 22 December | Decided |
| TDY-3 | A parent can make, name and remove their own boards for the 28th | 22 December | Decided |

### Goals and intentional living

| ID | Requirement | Source | Status |
|---|---|---|---|
| GOL-1 | Set goals as a family and track them | interview | Decided |
| GOL-2 | Goal types include run length, savings and working out | interview | Decided |
| GOL-3 | Individual and shared goals | spec | Decided |
| GOL-4 | Annual family priorities and progress toward the 2027 plan | spec | Decided |
| GOL-5 | Weekly family commitments, date nights and intentional family time | spec | Decided |
| GOL-6 | Health and habit tracking | spec | Decided |
| GOL-7 | Progress is logged by tapping or speaking, and synced automatically where possible: YNAB for savings, Strava for runs and workouts, Home Assistant sensors for anything HA tracks | interview | Decided, Strava first |
| GOL-8 | A parent can set a big goal with a deadline (e.g. run a marathon by March) and break it into smaller goals assigned to each week | interview | Decided |
| GOL-10 | Strength workouts from StrongLifts. No known API; start with tap or voice logging and a generic import endpoint Alex can feed himself | interview | Decided |
| GOL-11 | Six kinds of goal, each drawn and scored differently: reach a number, keep a rhythm, follow a plan, stay under, make time, look forward. Defined in `how-we-use-it.md` | interview | Proposed |
| GOL-15 | Every goal belongs to one of three pillars (financial, physical, relational health) under the year's word and guiding question; an "Our year" screen shows them | 2027 plan | Decided |
| GOL-16 | Each person has their own goals; the Goals screen shows shared goals, then one column per person | interview | Decided |
| GOL-17 | Only the owner creates or edits their goal; others can be listed as support | 2027 plan ("agree owners rather than imposing goals") | Proposed |
| GOL-18 | Goal visibility: wall, parents only (PIN), or just me. Health items default to off the wall; health calendar entries show as "Appointment" | design | Proposed |
| GOL-19 | Goal decision status: proposed, agreed, deferred, declined. Goals record baseline, target, measure, due and review dates | 2027 plan | Proposed |
| GOL-20 | Review rhythm built in: weekly reset (15 to 20 min), monthly check-in, quarterly review, year-end scorecard | 2027 plan | Proposed |
| GOL-21 | All eight Goals phases work for the first Sunday reset on 3 January 2027 | 22 December | Decided |
| GOL-22 | A miss is easy to see on a year grid. This needs an approved design and does not hold the 3 January date | 22 December | Decided |
| GOL-12 | Every goal produces a this-week slice that shows on Today, on personal dashboards and in the weekly reset | design | Proposed |
| GOL-13 | A weekly family reset (about 10 minutes): review last week, check in on each goal, set up next week | design | Proposed |
| GOL-14 | Goals show one of three written statuses: on track, needs a push, limit reached or behind | design | Proposed |
| GOL-9 | Weekly sub-goals are checked off automatically from synced data when it exists | interview | Decided |

### Smart home

| ID | Requirement | Source | Status |
|---|---|---|---|
| HA-1 | Home Assistant integration pulling device and household status | interview, spec | Decided |
| HA-2 | Status at a glance: doors, locks, garage, temperatures, who's home, things left on | interview | Decided |
| HA-3 | Quick controls. Kids use lights, scenes and speakers freely. Locks, the garage and the thermostat ask for a parent's PIN, and so does a scene that unlocks a door or opens the garage | interview, 22 December | Decided |
| HA-4 | One-tap scenes and routines | interview | Decided |
| HA-6 | The dashboard is an extension of the WiiM/Linkplay speaker network through Home Assistant: now playing, play and pause, volume, room grouping, source | interview | Decided |
| HA-5 | Live camera views and a doorbell pop-up on the wall screen. The pop-up comes after "time to leave" (CAL-8) | interview | Decided |

### Movies and TV

| ID | Requirement | Source | Status |
|---|---|---|---|
| MOV-1 | Movie approval: parents allow or block titles for the kids' Plex profile, carried over from the `household` app | interview | Decided |
| MOV-2 | Search for movies and shows and request them, as Seerr does, using the Seerr instance already in the cluster | interview | Decided |
| MOV-3 | New releases are a widget that can be added to any board | 22 December | Decided |
| MOV-4 | A kid's request waits for a parent to approve it | 22 December | Decided |
| MOV-5 | The review queue starts empty. Nothing is moved over from the old `household` app | 22 December | Decided |

### Voice and AI

| ID | Requirement | Source | Status |
|---|---|---|---|
| AI-1 | A microphone on the display for easy input, started by a large on-screen mic button. Nothing listens until tapped | interview | Decided |
| AI-2 | Walk up and speak naturally. The one thing it must do well: say several things at once and they are all added, after one confirm step | interview, 22 December | Decided |
| AI-3 | All AI runs locally, reusing the cluster's existing Ollama and LiteLLM stack. No cloud AI | interview | Decided |
| AI-6 | Local speech-to-text service. None exists in the cluster today, so one has to be added | finding | Proposed |
| AI-5 | Camera or vision AI | interview | Out of scope ("seeing" meant understanding speech) |
| AI-4 | Daily briefings, recommendations and proactive reminders | spec (phase 6) | Proposed |

### Platform

| ID | Requirement | Source | Status |
|---|---|---|---|
| PLT-1 | Custom-built, fully modifiable, no dashboard subscription or proprietary ecosystem | spec | Decided |
| PLT-2 | The app and its database run on the living-room Raspberry Pi, which also drives the wall screen. The Pi is not disposable: its database is backed up off the device, and a restore is tested, before real accounts are connected | 22 December | Decided |
| PLT-3 | Extensible with more integrations | spec | Decided |
| PLT-5 | This is a life management system in two parts: a server that holds the database and is the hub everything goes through (on the Pi, PLT-2), and clients on top of it (wall screen, phones, laptops) | interview | Decided |
| PLT-6 | The server is API-first: everything the UI can do is available through a documented API with service tokens, so other tools can read and write | interview | Proposed |
| PLT-7 | The server sends events as webhooks (task assigned, chore done, goal reached, and so on) that n8n can react to | interview | Proposed |
| PLT-8 | n8n, already in the cluster, handles the long tail of glue automations instead of each being hard-coded in the server | interview | Proposed, split Open |
| PLT-4 | Hardware budget of $1,000 all-in | spec | Decided |

## 4. Open questions

1. Tech stack and deployment target (D-5).
- Evaluate Mealie as the recipe platform, including whether Crouton recipes can be moved across (MEA-6).
- Where the repo and image builds live: GitHub (as the template is set up) or Gitea and Woodpecker (as the cluster apps are).
- Which integrations live in the server and which in n8n (PLT-8).
- Access away from home through the external ingress: leaning yes, the owner still deciding.
- Authentik group and permission design (PRO-9).
- Whether the Pi's disk is encrypted: it holds the family's data in the living room, and an encrypted disk normally needs a passphrase after a power cut (PLT-2).
- Whether the Mac mini can AirDrop on request (MEA-9).

## 5. Existing environment (beekeeper cluster, surveyed 2026-12-14)

What the dashboard can integrate with or must fit into. Read-only survey; nothing was changed.

| Area | What exists | Implication |
|---|---|---|
| Cluster | Talos Kubernetes (1 control plane, 3 workers), Flux GitOps, Gitea, Woodpecker CI | The app itself runs on the Pi (PLT-2). The cluster's proxy still routes to it, set by a PR to the beekeeper repo |
| App conventions | bjw-s `app-template` HelmRelease, iSCSI PVC, VolSync backups, SOPS secrets, non-root containers, pinned image tags | Follow `beekeeper/docs/ADDING-AN-APP.md` |
| Ingress and auth | Traefik internal (LAN) with Authentik forward-auth; Traefik external needs a device certificate | Phones and laptops get SSO for free. The kiosk needs its own way in |
| Database | CloudNativePG operator in use by several apps | Not used: Postgres runs beside the app on the Pi (PLT-2) |
| Local AI | Ollama on an AMD RX 7900 XTX (24 GB) behind LiteLLM at `api.example.com`. Local models: Llama 3.1 8B, Qwen 2.5 14B, Qwen Coder 14B, Qwen Vision 7B, an embedding model | Language model is ready to use through LiteLLM |
| Local AI limits | One model loaded at a time, one request at a time; idle models unload after 10 minutes | First voice request after idle will be slow while the model loads |
| Speech-to-text | Nothing deployed (no Whisper or similar found) | Must be added for the mic feature |
| AI roadmap | Cluster notes say the AI stack is due to be rearchitected | Talk to LiteLLM only, never to Ollama directly, so the change doesn't break the dashboard |
| Home Assistant | HAOS virtual machine at `ha.example.com`, Zigbee2MQTT with 25 devices, areas and floors set up, a Linkplay integration present | Use the HA WebSocket and REST APIs with a long-lived token |
| Photos | Immich running, about 22k assets; iCloud stays primary and Immich is the independent copy | Use the Immich API with a read-only key |
| Budget | Actual Budget deployed at `actual.example.com`; YNAB still in use with an API key | Both are reachable |
| Notifications | ntfy running | Candidate for pushing recipes and reminders to phones |
| Existing dashboard | `household` Go app at `household.example.com` (kids' Plex review queue), described at the time as something to extend | Decide whether this project replaces it, absorbs it or sits beside it |

## 6. Interview log

- **2026-12-14, round 1:** YNAB first. Todoist dropped; tasks must be subscription-free and family-friendly. Plan before code. Stack details to follow.
- **2026-12-14, round 2:** Added admin console, kids' face tiles with personal dashboards, idle photo mode, darkness sensing, mic and built-in AI, local GPU vision, parent task assignment, Home Assistant, weather, PIN-gated finances with visual-only home view, YNAB transaction approval, family goal tracking.
- **2026-12-14, round 3:** Tap a face for a normal dashboard, PIN only as a step-up for admin and finances. AI fully local. "Seeing stuff" meant speech understanding, so no camera or vision. Photos from Immich.
- **2026-12-14, round 4:** Mic button, no wake word. GPU unknown for now. Gmail surfaces action items, travel and deliveries; Alex's Google calendars shown everywhere. Goals: big goal broken into weekly sub-goals, logged by tap or voice and synced from YNAB, Strava or Apple Health, and Home Assistant.
- **2026-12-14, round 5:** Dark room: dim then sleep, driven by Home Assistant light and presence sensors. Home Assistant covers status, quick controls, scenes, cameras and doorbell. Strava is the first fitness source.
- **2026-12-14, round 6:** Chores count immediately. One shared family reward. Grocery list built in, with export. Weather from Home Assistant. StrongLifts and Crouton to be pulled in. Flights arrive through Google Calendar via Flighty.
- **2026-12-14, round 7:** Immich already running. Four profiles to start. Both parents' Gmail and calendars. Local AI reuses the existing cluster stack. New: send recipes to phones; control the speaker network. Cluster surveyed and logged in section 5.
- **2026-12-14, round 8:** Budget is mid-migration, YNAB first. The `household` app gets pulled in. Speakers are WiiM/Linkplay via Home Assistant. Recipes go to phones by QR code, with AirDrop via the Mac mini as a stretch.
- **2026-12-14, round 9:** Photos from a new dedicated Immich album. Open to a new recipe platform. StrongLifts is manual or self-fed. Grocery list grouped by usual store, exported as simple lists.
- **2026-12-14, round 10:** Kiosk device token agreed. PINs should map to Authentik users; proposed as profile-to-Authentik linking.
- **2026-12-14, round 11:** Hostname agreed. Remote access leaning yes, undecided. People and permissions to live in Authentik, with PINs as a lightweight sign-in. Added movies: approval, Seerr-style search and requests, new releases.
- **2026-12-14, round 12:** Framed as a two-part life management system: a hub server in the cluster plus clients. n8n is available and underused; proposed as the home for glue automations.
- **2026-12-14, round 13:** Stack settled: the `go-mantine-homedashboard` template.
- **2026-12-14, round 14:** UI designs drafted for approval before coding. First draft rejected as ugly; three visual directions drawn. Goals need distinct types. Designs should use real calendar and YNAB data.
- **2026-12-14, round 15:** Liked the Blocks style and the timeline; earlier drafts too crammed. Redrawn for a 27-inch screen with a dock and fewer, larger blocks. Goal kinds and the usage model written up in `how-we-use-it.md`.
- **2026-12-14, round 16:** Today can hold more; likes the dock; likes the goal system; each person has their own goals; bring the Year of Intentional Living in. Shared the 2027 plan folder in Drive. Second child is Wren.
- **2026-12-14, round 17:** Screen is a 27-inch 4K Pisichen (3840 x 2160, 163 PPI, 10-point touch). Today should show quick tasks per kid, basic goals, a clearer week plan, the week's meals, and advance prep steps for meals. Text still feels small. Both boys do BJJ; half marathon is Jo's, Alex may join.
- **2026-12-14, round 18:** Liked the timeline layout; all wall screens move to the 2560 x 1440 layout so they are less busy. Wants seasonal theme overlays (Christmas, Valentine's, Easter, etc.).
- **2026-12-14, round 19:** Wants the chore reward metric to be more fun: a predefined list of rewards to pick from, or a wheel to spin.
- **2026-12-14, round 20:** Likes the stars and wheel. Rewards should cost different numbers of stars; think the system through more. Needs a read-aloud button for the kids. Rewards must be easy to edit in Admin.
- **2026-12-14, round 21:** Stars carry over and are banked as a family. Admin does not need to be pretty or fun, but there will be a lot of it. Asked for everything, designs included, to be drafted; designs rendered with Playwright, checked, and saved under `docs/design/`.
- **2026-12-14, round 22:** Themes should swap components (a banner and the colour scheme) as preconfigured presets. Parents earn stars for the family too. No PIN for spending stars; the PIN is only there so real numbers are not shown to a passer-by.
- **2026-12-14, round 23:** Designs approved to build from. Build it modular with reusable components on the agreed backend; wall first, scaling to laptop and phone.
- **2026-12-22:** The app and its database run on the living-room Raspberry Pi, not in the cluster. The same Pi drives the wall screen (PLT-2).
