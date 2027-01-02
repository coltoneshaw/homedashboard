# The Home Assistant link

The design for a Home Assistant integration that links to the wall (issue 1736, pieces A1 to A3). Built so far: the link token's server side (section 19), Admin's status read (section 13) and the link route (B3: sections 1 to 3, 8, 12 to 14), which holds the connection and changes nothing in the house yet; the facts route is not yet. It is written so a builder in the integration's repo (Python) and a builder here (Go) can each build their half from it alone.

Instead of the wall holding a Home Assistant token and reading it on a timer (`docs/house.md`), a custom integration inside Home Assistant opens one connection to the wall. It sends what the household picked in Home Assistant, and the wall sends commands back on the same connection. The wall holds no Home Assistant token and never calls Home Assistant.

Words used here:

- **The wall** is this server. **The integration** is the custom integration running inside Home Assistant.
- **Up** is a message from the integration to the wall. **Down** is a message from the wall to the integration.
- **A thing** is one light, scene, speaker, camera, lock, garage, thermostat, vacuum, washer, dryer, bins sensor, switch or sensor, as `internal/house` keeps it in `house_devices`.
- **The link** is one open connection.

The recorded messages are `docs/house-link/v1.json`. Each has a name, a direction and the message. Both repos load that file in their tests: the wall's stand-in (B7) and the integration's contract test (C8) send and expect exactly those messages. A change to any message changes this doc and that file first, in this repo.

Samples in this doc are made up: Robot vacuum, Kitchen, Hall, Living room, and Alex, Jo, Fi and Wren for people. No name, address, host, device or room of a real household goes in either repo.

## 1. The route

`GET /api/v1/house/link`, upgraded to a websocket (RFC 6455). It is the only route the link uses. Messages are JSON, one object per text frame, each with a `type`. Binary frames are refused.

It is a module route of House. Home Assistant's way in is the link exactly when a live Home Assistant link token exists (section 19); otherwise it is the REST hub. One function answers it (`linkIsTheWayIn` in `internal/house/link.go`), so a house has one way in at a time. When House is off, or no live link token exists, the route answers 404, decided before the token is looked at: a house that never chose the link shows no route.

## 2. How a connection proves itself

- **The token, in a header.** The upgrade request carries `Authorization: Bearer <token>`, a Home Assistant link token (section 19). Nothing else opens it: no cookie, no device, no PIN session, no token of another scope.
- **Nothing in the URL.** An upgrade whose URL has any query string, empty or not, is refused with 400 before the token is read. URLs end up in proxy logs, and a token there is never accepted. The request log line for this route keeps the path only, as it does for every route today (`method`, `path`, `route`, status), never the query, so nothing in a URL is written down.
- **No cookie.** An upgrade request that carries a `Cookie` header is refused with 403. The link is not for a browser, and this keeps a signed-in browser's cookie from ever standing behind it.
- **No `Origin`.** An upgrade request that carries an `Origin` header is refused with 403. Every browser sends `Origin` on a websocket; Home Assistant's client (aiohttp) does not. This closes cross-site websocket hijacking whatever the browser does with cookies.
- **Checked before the upgrade.** A missing, bad or revoked token gets a plain HTTP 401 with the platform's error body, and a token of another scope a 403, with no websocket opened and nothing of the header logged. It is the platform's one token check, the same as every token's, with no limit of its own.
- **TLS** is the household's reverse proxy's, as for the rest of the wall. The integration refuses an `http://` address unless the person setting it up ticks "this address is inside my home network".

The token is not looked up again for each message. Revoking it closes the link at once (section 19).

## 3. Version

The first up message is `hello`, within 10 seconds of the upgrade, or the wall closes the link (close code 4006).

```json
{ "type": "hello", "protocols": [1], "integration": "0.1.0", "homeAssistant": "2027.1.0" }
```

- `protocols`: the versions the integration speaks, 1 to 8 whole numbers from 1 to 1000.
- `integration`, `homeAssistant`: version strings, at most 32 characters each, plain text. Shown in Admin, never used to decide anything.

The wall picks the highest version both speak and answers `welcome`:

```json
{ "type": "welcome", "protocol": 1, "wall": "0.25.0", "limits": { ... }, "deadlineSeconds": 10, "heartbeatSeconds": 30 }
```

When they share none, the wall sends `error` with code `version` and the sentence "This wall speaks version 1 of the link. Update the integration." (with the versions it does speak), then closes with 4002. It records one line in Admin, Logs and shows the versions in the link status.

On 4002 the integration raises a Home Assistant repair issue with that sentence, stops, and tries again only after an hour or when it is reloaded. It never retries fast on a version refusal.

A new version is added beside the old one on the wall. The wall drops an old version only in a release that says so.

## 4. The snapshot

The first up message after `welcome` is `snapshot`: every thing the household picked, and every area Home Assistant has.

```json
{ "type": "snapshot", "areas": [ { "id": "kitchen", "name": "Kitchen" } ], "things": [ { "id": "light.kitchen", "kind": "light", ... } ] }
```

- `areas`: every area of the house, lights or not (the vacuum's rooms need them all). 0 to 200. Each `id` is Home Assistant's area id, 1 to 120 characters, plain text; each `name` is 1 to 80 characters after the plain-text rule.
- `things`: 0 to 500 state objects (section 5).
- Any other message before `snapshot` closes the link with 4006.

The wall writes it in one transaction through the same rules the sync uses today: names held to plain text and cut at 80, numbers clamped, rooms from areas. A snapshot replaces what the wall held:

- a thing in it is written and marked reachable or not as it says;
- a thing the wall held that is not in it is marked gone (section 11);
- an area not in it is marked gone, and its ticks kept;
- a parent's choices (`needsPin`, a vacuum's ticked rooms and map) are never touched.

A snapshot with no things, from a link that had some, marks nothing gone. It is logged as a warning and everything stays unreachable until a `state` arrives. This is the rule today for an empty read: Home Assistant starting up looks like a house with nothing in it.

Until the snapshot is written, every thing is unreachable and every change answers 409 "Home Assistant is not connected."

`snapshot` is sent once per link. To pick more things the integration sends `state` for each new one; to unpick, `gone`.

## 5. State messages

After the snapshot, the integration sends `state` with one whole thing each time something the wall keeps changes, and only then. A change to an attribute the wall does not keep sends nothing.

```json
{ "type": "state", "thing": { "id": "light.kitchen", "kind": "light", "name": "Kitchen", "area": "kitchen", "reachable": true, "on": false } }
```

Every thing has these fields:

| Field | Type | Limit |
|---|---|---|
| `id` | string | Home Assistant's entity id, 3 to 120 characters matching `^[a-z_]+\.[a-z0-9_]+$`. Its domain (the part before the dot) must be its kind's, as the table below says; anything else closes the link with 4006. The key the wall keeps it by |
| `kind` | string | one of the kinds below, and only one the id's domain allows. A thing never changes kind, and that holds for a gone row too: a `state` with a new kind for an id the wall holds, gone or not, is refused (4006), so a parent's PIN choice never comes back meaning something else |
| `name` | string | 1 to 200 characters sent; the wall keeps 80 after the plain-text rule, and the id when nothing is left |
| `area` | string or absent | an area id from the last `snapshot` or `areas`. Kept for lights, speakers, switches and sensors; ignored for other kinds |
| `reachable` | boolean | false when Home Assistant says `unavailable` or `unknown`. The wall then keeps the thing as unreachable and does not read its other fields as the truth |

Then each kind's own fields. A field not in its kind's row is refused (4006), so a new field needs a new version.

| Kind | Home Assistant | Fields |
|---|---|---|
| `light` | `light.*` | `on` boolean |
| `scene` | `scene.*` | none |
| `speaker` | `media_player.*` | `playing` boolean (Home Assistant's `playing`); `volume` whole number 0 to 100 (`volume_level` times 100, rounded); `track`, `artist` strings of at most 200 characters, or absent |
| `camera` | `camera.*` | none. No stream address, no entity picture address |
| `lock` | `lock.*` | `locked` boolean: true only for Home Assistant's `locked`. `locking`, `unlocking`, `jammed` and `open` are false, so the wall never says locked when it is not sure |
| `garage` | `cover.*` with `device_class: garage` | `open` boolean: true for `open` and `opening` |
| `climate` | `climate.*` | `target`, `inside` whole numbers (target 0 to 100, inside -50 to 150), each null only when `reachable` is false; `low`, `high` whole numbers -50 to 150 (Home Assistant's `min_temp` and `max_temp`, 50 and 90 when it gives none, and 50 and 90 when low is above high) |
| `vacuum` | `vacuum.*` | `state` one of `docked`, `cleaning`, `paused`, `returning`, `idle`, `error` (any other word is `idle`; `unavailable` and `unknown` are `reachable: false`); `battery` whole number 0 to 100 or absent (its `battery_level`, or the battery sensor of the same device, found by the integration); `canCleanRooms` boolean (the clean-area bit, 16384, in `supported_features`) |
| `washer` | a binary sensor the household picks as the washer | `on` boolean: a load is waiting |
| `dryer` | a binary sensor picked as the dryer | `on` boolean: running; `minutesLeft` whole number 0 to 1000, or absent (only when on) |
| `bins` | a binary sensor picked as the bins | `on` boolean: the bins are out |
| `switch` | `switch.*`, `input_boolean.*` | `on` boolean |
| `sensor` | `sensor.*`, `binary_sensor.*` | `reads` one of `number`, `open`, `motion`, `wet`. For `number`: `value` a number from -1e9 to 1e9, at most 3 places, and `unit` a string of at most 16 characters or absent. For the others: `on` boolean (open, motion seen, wet) |

The domain each kind allows, checked on every `state` and in the snapshot: `light` is `light`; `scene` is `scene`; `speaker` is `media_player`; `camera` is `camera`; `lock` is `lock`; `garage` is `cover`; `climate` is `climate`; `vacuum` is `vacuum`; `switch` is `switch` or `input_boolean`; `sensor` is `sensor` or `binary_sensor`; `washer`, `dryer` and `bins` are `binary_sensor`. So `{"id":"lock.front_door","kind":"sensor"}` closes the link: a lock cannot arrive as a sensor with no PIN and no commands. The recorded example is `refused-wrong-kind` in `docs/house-link/v1.json`.

The washer, dryer and bins are picked by the household in the integration's setup, one each at most, instead of the fixed names the REST read needs today. More than one of each in a snapshot is refused (4006).

Switches and sensors are new kinds (B1). A switch asks for a parent's PIN by default, since a switch can run a heater or a door opener. A sensor is only read and has no PIN. B1 gives each its Visibility part.

When the wall takes a state:

- The row is written through the sync's rules, and the change number rule holds: a state that was read before a change that took is not allowed to undo it. On the link the integration sends a state only after Home Assistant has it, so the wall takes the newest state as the truth and stamps it after any change it answered.
- Screens are told at most once a second (`house` topic), however many states came.
- A `state` for an id the wall never heard of starts it as its kind usually starts (`docs/house.md`, "Which changes ask for a parent's PIN"); a switch starts asking.
- A `gone` thing that is sent again comes back as the parent left it.

`gone` unpicks one thing. `areas` replaces the list of areas (0 to 200), as the snapshot's did, when an area is added, renamed or removed in Home Assistant.

```json
{ "type": "gone", "id": "light.hall" }
{ "type": "areas", "areas": [ { "id": "kitchen", "name": "Kitchen" } ] }
```

## 6. Commands and answers

Every change the house can make today, and switching a switch, is a `command` down the link. Its words are the wall's, not Home Assistant's services: the integration turns each into a service call from a fixed list, and refuses anything else.

```json
{ "type": "command", "id": "c-107", "do": "lock", "things": ["lock.front_door"] }
```

- `id`: chosen by the wall, unique for the link's life, at most 32 characters.
- `do`: the verb, from the table.
- `things`: the thing ids, 1 to 100, all of the kind the verb is for. Only a room's lights send more than one.
- No person, no PIN, no reason. The integration is never told who asked.

| Kind | `do` | Extra | Home Assistant service |
|---|---|---|---|
| light | `on`, `off` | | `light.turn_on`, `light.turn_off`, with every id in one call |
| scene | `run` | | `scene.turn_on` |
| speaker | `play`, `pause` | | `media_player.media_play`, `media_player.media_pause` |
| speaker | `volume` | `volume` 0 to 100 | `media_player.volume_set` with `volume_level` = volume / 100 |
| lock | `lock`, `unlock` | | `lock.lock`, `lock.unlock`. Never a code: a lock that needs one answers `refused` |
| garage | `open`, `close` | | `cover.open_cover`, `cover.close_cover` |
| climate | `target` | `target` whole number | `climate.set_temperature` with `temperature` |
| vacuum | `start`, `pause`, `home` | | `vacuum.start`, `vacuum.pause`, `vacuum.return_to_base` |
| vacuum | `clean` | `areas`, 1 to 50 area ids | `vacuum.clean_area` with `cleaning_area_id` |
| switch | `on`, `off` | | `switch.turn_on` or `input_boolean.turn_on`, and off |
| camera | `picture` | | the camera's current image (section 9) |

A speaker change that sets both playing and volume is two commands, one after the other, each waited for, as today.

The integration answers each command once:

```json
{ "type": "answer", "id": "c-107", "ok": true }
{ "type": "answer", "id": "c-109", "ok": false, "error": "unavailable" }
```

`ok: true` means Home Assistant's service call returned without an error. `error` is one of:

| `error` | When | The wall answers the person |
|---|---|---|
| `unavailable` | the thing is unavailable in Home Assistant | 409 "Home Assistant can't reach that right now." |
| `unknown_thing` | the id is not a picked thing, or not of the verb's kind | 409 "Home Assistant no longer has that." |
| `refused` | Home Assistant raised a validation error, or a lock needs a code | 409 "Home Assistant did not take it." |
| `rooms_not_matched` | `clean` and the vacuum's rooms are not matched to areas (`area_mapping_not_configured`, `areas_not_mapped`) | 409 "Match the vacuum's rooms to areas in Home Assistant first." |
| `late` | the command reached the integration past its deadline and was not run | 409 "Home Assistant did not answer." |
| `failed` | anything else | 409 "Home Assistant did not answer." |

On `ok: true` the wall changes its copy as it does today (the copy changes only when it took), stamps the change number, logs the line, and tells the screens. The states Home Assistant then sends correct anything the verb did not say, such as what a scene did. The wall no longer reads the house again after a scene or a vacuum: the integration's states are that read.

The wall trusts an answer only for the command it names, on the same link, before its deadline. An answer with an id the wall is not waiting for is dropped and logged as a warning. A second answer for the same id is dropped.

## 7. Deadlines, never queued, never sent again

- The wall waits 10 seconds for an answer (`deadlineSeconds` in `welcome`). With none, the person gets 409 "Home Assistant did not answer." and the wall's copy is not changed.
- The integration runs a command only if it can start the service call within 10 seconds of receiving it. One it could not start in time is answered `late` and never run. A lock or the garage must never move late.
- A command is never queued. When the link is down, a change answers 409 "Home Assistant is not connected." at once.
- A command is never sent again. A link that drops fails every command it was waiting on; a new link starts with no commands, and the integration never runs a command that arrived on a link that is now closed.
- The integration runs at most 4 commands at once and answers the rest `late` if they wait past the deadline.

A command that timed out on the wall may still have run in Home Assistant. The next `state` shows what happened, and the person sees it on the screen. This is the same as a REST call that timed out today.

## 8. Heartbeat and drops

Both sides send a websocket ping frame every 30 seconds and expect the pong within 10 seconds. Any frame received also counts as the other side being alive. No JSON heartbeat message exists.

**A drop** is a closed connection, a close frame, or a missed pong.

On the wall:

- Every thing the link had is marked unreachable in one write, and every screen is told once. A lock never reads "locked" from before the drop; the laundry and bins are not shown as current. This is every kind, not only those step 1 marked (B6 adds the mark to scenes, cameras, the washer, dryer, bins, switches and sensors).
- Every command waiting on the link fails with 409 "Home Assistant did not answer."
- Every change from then on answers 409 "Home Assistant is not connected.", and a picture 409 "Home Assistant is not connected." too.
- Kept camera pictures are dropped.
- Admin's link status says since when it has been down. If it stays down for 15 minutes, the parents get one notice (the platform's integration notice, `admin.integration`), cleared when it comes back.

On the integration:

- It tries again after 1 second, then doubles the wait each try up to 5 minutes, with up to 20 percent random added. Reloading the integration tries at once.
- It drops every command it has not started, and sends no answer for them.
- On 4001 (token revoked) it stops, marks its config entry as needing the token again (Home Assistant's re-auth flow), and does not retry.
- On 4002 (version) it stops as section 3 says.

**Reconnect** starts with `hello`, then `snapshot`, before anything else. The snapshot replaces what the wall held, so nothing from before the drop survives it.

Home Assistant restarts for every update, so drops are routine. A drop is logged once at `info` on the wall, not as an error.

## 9. Pictures

A camera's picture, and a vacuum's map, is asked for down the link with the `picture` verb. The answer carries it as base64:

```json
{ "type": "answer", "id": "c-114", "ok": true, "picture": "iVBORw0KGgo..." }
```

- The integration reads the camera's current image through Home Assistant's own camera component. It sends no address, no token and no content type.
- At most 2 MB of picture once decoded (`pictureBytes`), so the frame is at most about 2.8 MB (`pictureFrameBytes`). That larger read limit applies only to the next frame while a `picture` command is waiting on this link (section 12). A larger frame closes the link with 4004.
- The wall looks at the bytes, not at what anyone says they are, and passes on a JPEG or a PNG. Anything else is 409 "Home Assistant sent no picture." and is not kept.
- The rest is `docs/house.md`'s, unchanged: who may ask (a wall, a kid, a parent; never a token), `house.cameras` or `house.vacuum` checked on every request before a kept picture is served, kept 10 seconds in memory, one ask for walls that ask at once, never on disk or in a log, `no-store`.
- A picture asked on a link that then drops is given to nobody.

## 10. The vacuum's rooms

- The rooms are the `areas` of the last snapshot or `areas` message, kept in `house_areas` as today. An area missing from a list is marked gone, and a parent's ticks stay.
- `canCleanRooms` is the vacuum's clean-area bit, sent by the integration.
- A parent ticks the rooms on the wall, as today. The ticks are never sent to Home Assistant and never changed by it.
- `POST /house/vacuums/{id}/clean` checks the ticks on the wall, then sends `clean` with the area ids.
- `rooms_not_matched` is answered "Match the vacuum's rooms to areas in Home Assistant first." With `areas_not_mapped`, Home Assistant may have started on the rooms it did match, as today.
- A vacuum's map is a camera the household also picked in Home Assistant. The parent's pick of which camera stays on the wall.

## 11. Gone but kept

A thing the wall stops hearing about (not in a snapshot, or sent `gone`) is marked gone. It leaves every read and every change answers 404, but its row and its `needsPin` choice stay. When it is sent again it comes back as the parent left it. The wall never deletes a thing because of the link.

## 12. Limits

| Limit | Value | Over it |
|---|---|---|
| One frame | 64 KiB (`frameBytes`) | close 4004 |
| The snapshot frame | 1 MiB (`snapshotBytes`) | close 4004 |
| A picture answer | 2 MB of picture once decoded | close 4004 |
| Things in a snapshot, and known at once | 500 (`things`) | close 4004; a `state` for a 501st new thing is refused the same way |
| Areas | 200 (`areas`) | close 4004 |
| States | 20 a second, bursts of 100 (`statesPerSecond`, `statesBurst`) | close 4005 |
| Notices up | 10 a minute | the 11th is answered `too_many` and not raised |
| `away` up | 2 a minute | answered `too_many` |
| Commands in flight, wall side | 16 | a 17th change answers 409 "Home Assistant is busy. Try again." |
| Nesting in a message | 6 levels | close 4006 |

The wall sets the read limit before it reads each frame (the library's `SetReadLimit`), so an oversized frame is never held in memory whole. Which limit applies:

- **64 KiB** (`frameBytes`) for every frame by default.
- **1 MiB** (`snapshotBytes`) only for the first frame after `welcome`, which must be the snapshot. Then it goes back to 64 KiB.
- **About 2.8 MB** (`pictureFrameBytes`, 2800300 bytes: 2 MB of picture as base64, 2796204 bytes, plus 4 KiB for the answer around it) only for the next frame while a `picture` command is waiting on this link. Then it goes back to 64 KiB. The wall sends at most one `picture` at a time down a link, so there is never more than one such frame to wait for.

Websocket compression is off: the wall accepts with `CompressionMode: CompressionDisabled`, set explicitly, and the integration does not offer it. So a small compressed frame can never inflate past the limit. After a 4004 or 4005 the wall refuses a new link from that token for 60 seconds (answering 429 to the upgrade), so a broken integration cannot spin.

Limits the integration keeps to on its side: it picks only kinds in section 5, sends a state only when a kept field changed, and coalesces a thing's states to at most one a second.

## 13. One link at a time

The wall holds at most one link.

- A second upgrade while a link is open, healthy and answering pings is refused: the wall accepts the websocket, sends `error` with code `already_linked` and "Another Home Assistant is already linked.", and closes with 4003. It is logged at `warn` without the caller's address, and raises a parents' notice if it happens three times in an hour.
- The open link is not touched. A second connection cannot take over silently.
- After a Home Assistant crash the old link is seen as dropped within 40 seconds (a missed pong), and the integration's retry then gets in.
- At most one Home Assistant link token exists (section 19), so two Home Assistants cannot both hold a valid one.

### The link status in Admin

A stolen token lets its holder report false states and answer commands ok without running them, and with the first link winning, a thief who links during a routine Home Assistant restart shuts the real one out. So a parent can see who is linked. Admin, Home Assistant, the link shows:

- connected or not, and since when (connected since, or down since);
- the current link's caller address, as the wall sees it (the platform's client address, behind the household's proxy);
- both versions from `hello`: the integration's and Home Assistant's.

The caller address is shown to a parent only (`CapParent`), never to a wall, a kid or a token. It is held in memory for the open link, and is never written to a log or a table beyond what the request log keeps today, which is not the address. An address that is not the household's Home Assistant is the sign to revoke the token (section 19).

**Built (B10):** `GET /house/link/status`, a parent only, reads the token from the table and the link from the service that implements `home.LinkReporter` (`internal/home/linkstatus.go`; the link route, B3, brings it). With none, or on a copy that does not hold the link, it answers not linked.

## 14. Close codes

| Code | `error` code | Meaning | The integration |
|---|---|---|---|
| 1000 | none | normal close (the wall is stopping, House switched off) | retry with the growing wait |
| 4001 | `revoked` | the token was revoked | stop; re-auth |
| 4002 | `version` | no shared version | stop; repair issue; retry after an hour |
| 4003 | `already_linked` | another link is open | retry with the growing wait |
| 4004 | `too_big` | too big (frame, picture, things or areas) | retry with the growing wait; diagnostics show which |
| 4005 | `too_fast` | too fast | retry with the growing wait |
| 4006 | `not_protocol` | not the protocol (bad JSON, unknown type or field, wrong order, a kind changed, `hello` late) | retry with the growing wait; diagnostics show the sentence |

Before a 4xxx close the wall sends `error` with the `code` in the table and a plain `message` of at most 200 characters, which the integration shows in its diagnostics. It never holds a secret or a household detail. An `error` with any other code is not the protocol.

## 15. What is never sent

**Up, never:** Home Assistant's address, any token or password, a lock code, a camera or stream address, an entity picture address, a Home Assistant user's name, the home's location or zone, device serials or network addresses, attributes not in section 5, the history of a thing, anything about things the household did not pick.

**Down, never:** any PIN or PIN hash, any token, who asked for a change, a person's name, face or color, a Visibility rule, `needsPin` or any other parent choice, money, People, calendars beyond a ticked fact, notes, logs, settings, camera pictures (the wall asks for them; it never sends one).

The wall's log lines about the link name things by name and never by address, as today.

## 16. The wall's rules stay in force

- **PIN.** Every change route checks `askParent` (the thing's `needsPin`) and, for loosening a lock, the garage or the heat, `askEveryTime`, on the wall, before a command is sent. A change that needs a PIN and has none is answered 403 `parent_needed` and nothing goes down the link.
- **Visibility.** Every change route checks the thing's house part (`kit.Sees`) on the wall before a command is sent. A hidden part is 404, as today.
- **Kid lock.** A locked screen is answered 423 before anything is sent.
- **A parent's choices are the wall's.** `needsPin`, a vacuum's ticked rooms and map, the Visibility rules and the ticked facts live only on the wall. Nothing the integration sends changes them, and none of them is sent to it.
- **Gone but kept**, as section 11.
- **The log** on the wall is unchanged: every change by name, who did it, and a refusal as refused.
- **Home Assistant's side.** The integration runs a command only for a picked thing and only a service on the fixed list. It does not trust the wall beyond that list: a command for an unpicked id is `unknown_thing`.

## 17. Several copies of the server (issue 266)

Out of scope: the wall runs one copy today. What breaks with several:

- The link lands on one copy. A change made on another copy has no link to send on. It needs the shared bus to carry the command to the copy with the link and the answer back, with the same deadline.
- "One link at a time" is in one process. Two copies could each accept a link. It needs a lock in Postgres (an advisory lock held for the link's life).
- A drop is seen only by the copy that held the link. That copy writes the unreachable mark, so the rows are right for all, but a copy's kept pictures and waiting commands are its own.
- Kept pictures are per copy, as `docs/house.md` already notes.
- Revoking the token must close the link on whichever copy holds it: the revoke goes on the bus.

## 18. The open point: which websocket library

The wall has no websocket today. The link needs one new Go dependency.

**Choice: `github.com/coder/websocket`** (formerly `nhooyr.io/websocket`).

- It takes a `context.Context` on every read and write, as the rest of the wall does.
- It has a read limit set before a frame is read, pings that wait for their pong, and a clean close with a code and reason: the three things sections 8, 12 and 14 need.
- It uses only the standard library and works with `net/http` and its `ResponseController`, as `GET /events` does now.
- It is maintained by a company that depends on it, under the ISC license.

`github.com/gorilla/websocket` is the older alternative. It works, but has no contexts, and its concurrency rules (one writer at a time) are left to the caller.

**The way with no new dependency:** server-sent events down (as `GET /events`) and a POST up for each state and each answer. Why not:

- Two connections to prove and to tie together. An answer arrives on a different request from its command, so "trusted only for the command it names, on the same link" becomes a lookup across requests.
- A drop is not one thing: the stream can be closed while POSTs still arrive, and the reverse.
- The heartbeat works one way only; the wall cannot ping the integration.
- Every state is a whole HTTP request, with a new check of the token, which is heavier for 20 a second.
- Home Assistant's integrations speak websockets natively (aiohttp); two channels is more code in the Python repo, which has the least upkeep to spare.

The dependency is pinned in `go.mod` like any other and reviewed once.

## 19. The Home Assistant link token (A2)

A new kind of token, for Home Assistant only. Today's service tokens are `read` (everything a bare wall may read), `write` (also every wall write: chores, lists, notices) and `admin` (a parent). None fits: read is too wide and cannot open the link; write can change chores and lists.

### What it may do, a fixed list

1. Open the link, `GET /api/v1/house/link`.
2. Raise a notice, up the link (section 21). Only a `house.` type.
3. Read the facts a parent ticked: down the link, and `GET /api/v1/house/link/facts` for a household using Home Assistant's built-in REST sensor instead.
4. Turn Away on, up the link, only when a parent has ticked it (section 21).

### What refuses it

Everything else, by an allowlist like Away's (`awayRoutes`): the token is stored with scope `homeassistant`, and the platform lets that scope reach exactly the two routes above by method and path. Every other route answers 403 "This is not for a Home Assistant token.", including:

- every parent route (`auth.CapParent`);
- every wall read and write (`auth.CapWall` no longer admits any service token of this scope): chores, lists, the calendar, goals, the house itself over REST, `GET /events`, `GET /outputs/read`;
- Away off, and `PUT /away` in any form;
- money, People, logs, settings, tokens, devices, Visibility;
- camera pictures (already refused to every token).

A test walks every registered route with this token and holds each to 403 but the two.

### Made, shown, revoked

- A parent makes it in Admin (Home Assistant, the link), with a PIN on the write every time, as a service token is made today (`POST /tokens` with `kit.NeedsPIN(kit.EveryTime)`). It is `POST /house/link/token`.
- It is shown once. Only its hash is kept.
- At most one exists. Making a new one revokes the old one, and closes its link with 4001.
- Revoking it (`DELETE /house/link/token`, a parent) closes an open link at that moment with 4001. The revoke is told on the bus, and the link holder closes on it. Every thing goes unreachable, as any drop.
- Admin shows when it was made, by whom, and when it was last used; never the token.
- It does not expire on its own. Revoke it to end it.

**Built (B2):** the scope, the allowlist (`homeAssistantRoutes` in `internal/httpapi/houselinkgate.go`, checked in `authenticate` before anything else answers), `auth.CapHomeAssistant` for the two routes when they come, and `GET`, `POST` and `DELETE /house/link/token`. The walk over every route is `TestHomeAssistantTokenReachesOnlyItsRoutes`, with a stand-in at the facts path until D registers it. The link (B3) closes with 4001 when `token.revoked` is told on the bus and its own token is no longer live.

## 20. Facts that leave the wall (A3)

Anything sent becomes a Home Assistant entity: kept in its history for days, readable by every Home Assistant user, every automation and add-on, its phone app, and a cloud link or voice assistant if the household uses one.

- **Nothing by default.** No fact is sent until a parent ticks it.
- **A parent ticks each**, in Admin, with a PIN on the write every time. Unticking needs only a parent.
- **The ceiling is the bare wall.** Each fact is read as a wall with nobody signed in reads it (`kit.BareWall` sight), through the rule that already exists. If a Visibility choice hides it from the bare wall, it is not sent, ticked or not. There is no second rule.
- **Down the link** as `facts`, after the snapshot and whenever a ticked fact changes, at most once a minute. The message has only the ticked facts the bare wall may read; `{}` when none.

On offer:

| Fact | Sent as | Read from |
|---|---|---|
| Next event | `nextEvent`: `at` (time with offset), `title` (at most 80 characters) | the calendar as the bare wall reads it, never a trip (`chores.trips`, which says when the house is empty) |
| Dinner tonight | `dinnerTonight`: `title` (at most 80) | Meals' plan for today |
| Chores left | `choresLeft`: `count` | the family's chores left today, as a number only, never whose |
| Away | `away`: `on` boolean | Away |

Bins and laundry are on offer only through `GET /house/link/facts`, for a household on the token way, as `bins` (`out`), `washer` (`waiting`) and `dryer` (`running`, `minutesLeft`). They are not sent down the link: they came from Home Assistant in the first place.

Never, whatever is ticked: money, People (contacts, dates, details), anything parents only or one person's, notes, PINs, pictures, names of people, goals, fitness, logs.

## 21. Actions up the link

```json
{ "type": "notice", "id": "h-7", "notice": { "type": "house.doorbell", "kind": "event", "level": "attention", "title": "Someone is at the front door", "expiresInSeconds": 120 } }
{ "type": "away", "id": "h-8", "on": true }
```

The wall answers each with `reply`: `{ "type": "reply", "id": "h-7", "ok": true }`, or `ok: false` with `error` (`invalid`, `not_allowed`, `too_many`) and a `message`.

- **Show a notice.** The same fields and rules as `POST /notices` with a write token, narrowed: the type must start `house.`; no `personId`; `title` at most 80 characters; `expiresInSeconds` 10 to 86400. It goes through `kit.Raise` like any notice, so the dock, the faces and the phones agree.
- **Away on, only when a parent ticks it.** Off by default. A parent ticks "Home Assistant may turn Away on" in Admin with a PIN on the write every time, like a fact; unticking needs only a parent. Unticked, `away` with `on: true` is answered `not_allowed`, "A parent has not let Home Assistant turn Away on." Ticked, it turns Away on as `PUT /away` does, with the log line "Home Assistant turned Away on". Like a parent's, it ends every PIN session on every wall, so any Home Assistant user, automation or add-on could do that; that is why it is the parent's choice.
- **Never Away off.** `away` with `on: false` is answered `not_allowed`, "Only a parent at the wall can end Away." Away off stays a parent's PIN at the wall, or the host command.

## 22. For the security reader

Each of these needs a yes. Where the code did not answer it, the design decided, and says so.

1. **A new inbound path.** A websocket at `GET /api/v1/house/link` that changes what the wall shows and stays open.
2. **Proving a connection.** Bearer token in the upgrade header only; a `Cookie` or an `Origin` header refuses it with 403; 401 before the upgrade for a bad token. (Decided: refusing any `Origin` outright, rather than checking it, since the client is never a browser.)
3. **The library.** `github.com/coder/websocket`, one new dependency, over server-sent events and POSTs.
4. **One link at a time, the first wins.** A second connection is refused with 4003 and logged; it never replaces the open link. (Decided: first wins. The cost is up to 40 seconds before a crashed Home Assistant can link again.)
5. **Limits.** 64 KiB frames, 1 MiB snapshot, 2 MB pictures, 500 things, 200 areas, 20 states a second with bursts of 100, read limits set before reading, 60 seconds of refusal after a 4004 or 4005.
6. **Strict messages.** An unknown type or field closes the link, so a new field is a new version. Names and text held to the sync's plain-text rules.
7. **Commands to locks, the garage, switches and the heat.** PIN, Visibility and kid lock are checked on the wall before sending; no person or PIN goes down; a 10 second deadline on both sides; never queued, never sent again; an answer is trusted only for its own id on its own link.
8. **Verbs, not services.** The wall sends its own verbs; the integration maps them to a fixed list of services and refuses the rest. A lock code is never sent. (Decided.)
9. **Drops.** Everything unreachable in one write, every kind (B6 extends the mark), 409 "Home Assistant is not connected.", reconnect starts with a snapshot, a parents' notice after 15 minutes down. (Decided: 15 minutes.)
10. **An empty snapshot marks nothing gone.** (Decided, as the REST read's rule today.)
11. **Pictures.** Asked down the link, bytes checked on the wall as JPEG or PNG up to 2 MB, every other rule of `docs/house.md` unchanged, never a token.
12. **The token kind.** Scope `homeassistant`, reaching exactly `GET /house/link` and `GET /house/link/facts` by an allowlist; `CapWall` stops admitting it; a test walks every route. Made by a parent with a PIN every time, shown once, one at a time, revoking closes the link at once. (Decided: one at a time, and making a new one revokes the old. Decided: no expiry.)
13. **Today's revoke does not close an open `GET /events` stream.** The link's revoke does, over the bus. (Found while reading; the link is built to close.)
14. **Facts that leave.** Nothing by default; a parent ticks each with a PIN every time; read as the bare wall; never a trip; a count for chores, never whose. (Decided: next event never comes from a trip, since trips are never sent to a token today.)
15. **Away leaves as a fact only when ticked.** Sending whether the house is empty to Home Assistant, and from there perhaps to a cloud, is the parent's choice with a PIN.
16. **Actions up.** Notices only of `house.` types, no `personId`, 10 a minute. Away on only when a parent has ticked it with a PIN, off by default, since it ends every PIN session on every wall; Away off never. (Decided by the lead.)
17. **Bins and laundry** are offered on the REST facts read only, not down the link. (Decided.)
18. **Several copies** are out of scope; section 17 lists what breaks, including that one-link-at-a-time and revoke are in one process.
19. **Link status.** Admin shows a parent the current link's caller address, both versions and connected since, to spot an impostor. The address is a parent's only and is never logged beyond what the request log keeps today. (Decided by the lead.)
20. **Nothing in the URL, no compression, an id bound to its kind.** Any query string refuses the upgrade; read limits are 64 KiB except the snapshot frame and a waited picture frame; compression is off; an id's domain must be its kind's, gone rows included.
