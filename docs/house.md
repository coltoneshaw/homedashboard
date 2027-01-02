# House

The House screen on real data: lights by room, scenes, speakers, cameras, the doors, the garage, the heating, the laundry, the bins, a robot vacuum, switches and sensors. `internal/house` is the server, `internal/mock/homeassistant` the stand-in anyone can run, `web/src/modules/house` the screens.

## Where the truth is

Home Assistant. `home_assistant` is an integration (`docs/integrations.md`): the address is a setting a parent types in Admin, the token a secret (`INTEGRATION_HOME_ASSISTANT_TOKEN`, or typed in Admin). The sync reads `GET /api/states` and one template for the areas of lights, speakers, switches and sensors, every 5 minutes and every minute while a House screen is open, and keeps the result in `house_devices` so a screen reads without asking.

`hub.go` is the one file that knows Home Assistant's REST API. A different way in is a different `hub`.

The next way in, a Home Assistant integration that links to the wall, is designed in `docs/house-link.md`. It is not built yet.

### Reading a large or odd house

- The states answer is asked for as a large one (the client's 32 MB and 90 seconds, not 4 MB and 10 seconds), so a big install is read whole.
- Each entity is read on its own. One that cannot be read at all (an id that is not text, attributes that are not an object) is skipped and counted: the run's line in Admin's Logs says how many of how many were skipped. It is never named, and no body, id or address is in a log or an error.
- An attribute of the wrong type is left out, not the entity: a number sent as a word ("70") is read as the number, any other word where a number goes is no number, and a number where a text goes is no text. A speaker whose volume is a word shows volume 0; a thing whose name is not text shows its id.
- What a change answers back is not read, so one odd entity in it cannot turn a change that took into a failure.

### Unreachable

A light, speaker, switch, sensor, door, the garage or the heating that Home Assistant says is `unavailable` or `unknown` is kept as unreachable (`state` in `house_devices`), not as off, stopped or unlocked, and `GET /house` sends it with `isUnreachable: true` (left out otherwise). It is not counted in the lights left on. A thermostat that cannot be reached often comes with no numbers; it is kept with none, its target and inside sent as 0, in the 50 to 90 range. The next read that reaches it clears the mark, and so does a change Home Assistant took. Scenes, cameras and the laundry and bins sensors have no such mark; a vacuum says it in its own state.

| Home Assistant says | The house keeps |
|---|---|
| `light.*` | a light, in the room of its area ("Other" without one) |
| `scene.*` | a scene |
| `media_player.*` | a speaker, with its area, track, artist and volume |
| `camera.*` | a camera: its name only |
| `lock.*` | a door |
| `cover.*` with `device_class: garage` | the garage |
| `climate.*` with a target and a current temperature | the heating |
| `vacuum.*` | a vacuum: its name, its state and its battery |
| `switch.*`, `input_boolean.*` | a switch: on or off, in the room of its area (no room without one) |
| `sensor.*` with a known `device_class` and a number for a state | a sensor reading (below) |
| `binary_sensor.*` with a known `device_class` | a yes or no sensor (below) |
| `binary_sensor.washer_waiting`, `binary_sensor.dryer_running` (its `minutes_left` attribute), `binary_sensor.bins_out` | the laundry and the bins, read only |

A vacuum's state is Home Assistant's own (`docked`, `cleaning`, `paused`, `returning`, `idle`, `error`); `unavailable` and `unknown` are `unreachable`, and any other word is `idle`. Its battery is the `battery_level` attribute when the vacuum has one, as older vacuums do. Newer ones keep it on a sensor of the same device with `device_class: battery`, which the same one template that names the areas reads (`device_id` and `device_entities`). Without either, no battery is sent.

The three sensors are helpers a household makes with those names. They are not sensors as well.

### Sensors

A sensor says `what` it is from Home Assistant's `device_class`. One of no class, or of a class not here, is left out.

| `sensor.*` class | `what` | `binary_sensor.*` class | `what` |
|---|---|---|---|
| `temperature` | temperature | `door`, `garage_door` | door |
| `humidity` | humidity | `window` | window |
| `battery` | battery | `motion`, `occupancy` | motion |
| `power` | power | `moisture` | leak |
| `illuminance` | light_level | `smoke` | smoke |
| `aqi`, `carbon_dioxide`, `pm25`, `pm10`, `volatile_organic_compounds`, `volatile_organic_compounds_parts` | air | | |

A reading's `value` is its state as a number, rounded to one decimal and sent as text ("21.5", "41"); a state that is not a finite number under a billion is left out, unless it is unreachable, when it is kept with no value. `unit` is `unit_of_measurement`, plain text of at most 16 characters. A yes or no sensor sends `isOn` (open, moving, wet, smoke). Sensors are read only and never ask for a PIN. Nothing else is read, and nothing about where Home Assistant or a camera is leaves the server.

## A change

`PUT /house/lights/{id}`, `/rooms/{id}/lights`, `/speakers/{id}`, `/doors/{id}`, `/garage`, `/thermostat`, `PUT /house/switches/{id}` (`switch.turn_on` or `input_boolean.turn_on`, and `turn_off`), `POST /house/scenes/{id}/run`, `POST /house/vacuums/{id}/run` and `/clean` go to Home Assistant first. The copy changes only when it took; when it did not the answer is 409 ("Home Assistant did not answer.", "Home Assistant is not set up yet.", "Home Assistant turned the token away.") and nothing changes. A scene changes what Home Assistant says, so the house is read again straight after it. A vacuum's `action` is `start`, `pause` or `home` (`vacuum.start`, `vacuum.pause`, `vacuum.return_to_base`), sent in any state; its state is read again straight after, as a scene's is.

A sync that began reading before a change reached Home Assistant must not put the old value back. Every change that took is numbered in `house_hub.changes` inside the transaction that keeps it, and stamps its row; a sync notes the number before it reads and skips any row stamped after.

## A vacuum's rooms

The one template that names the areas also sends every area of the house with its Home Assistant id, lights or not; they are kept in `house_areas`. An area Home Assistant stops naming is marked gone, not deleted. A vacuum can clean rooms when its `supported_features` has the clean-area bit (16384, `VacuumEntityFeature.CLEAN_AREA` in Home Assistant's `vacuum/const.py`).

A parent ticks the rooms it offers: `GET /house/vacuums/{id}/rooms` lists every present area with `isCleaned` and the vacuum's `canCleanRooms`, and `PUT /house/vacuums/{id}/rooms { roomIds }` sets the ticks (a parent only; an id that is not a present area is refused, and so is any room for a vacuum that cannot clean rooms). The ticks are a parent's alone: a read of Home Assistant never deletes or changes one. An area missing from a read drops out of the offer and comes back with its tick when Home Assistant names it again. A `PUT` leaves the ticks on gone areas as they were.

`GET /house` sends a vacuum's ticked rooms as `rooms`, absent when it cannot clean rooms or none is ticked. `POST /house/vacuums/{id}/clean { roomIds }` takes at least one ticked room and refuses anything else with one 409 sentence. It is one `vacuum.clean_area` call with `cleaning_area_id` the list of area ids, Home Assistant first, and otherwise works as the run route: `needsPin`, the `house.vacuum` part, the kid lock, the log line by name ("Sent Robot vacuum to clean Kitchen and Hall") and the read straight after. `cleaningRooms` is the names last asked, kept while the vacuum is cleaning or paused and dropped otherwise; start and home clear it, pause keeps it. It is what was asked, not proof of what is cleaned.

Home Assistant raises a `ServiceValidationError` when the vacuum's segments are not matched to areas (`area_mapping_not_configured`, `areas_not_mapped`); over REST that arrives as a 400. The client does not pass the body on, so the server reads any 400 from `clean_area` as that error and answers "Match the vacuum's rooms to areas in Home Assistant first." With `areas_not_mapped` Home Assistant has already sent the matched rooms before it raises, so the vacuum may have started on some of them.

The stand-in sends areas with ids, one vacuum that can clean rooms, and answers `clean_area` with a 400 for an area its vacuum has no matched room for. A test can add a second vacuum that cannot clean rooms (`homeassistant.WithSpareVacuum`); the default house has only Robot vacuum.

## Which changes ask for a parent's PIN

A parent chooses, thing by thing: every light, scene, speaker, door, vacuum, the garage and the heating has `needsPin`, set with `PUT /house/things/{id}` (a parent only). A change to a thing with `needsPin` takes a parent signed in by PIN or a PIN on the write (`pin.go`, the one rule); a kid, a bare wall and a token get the 403 `parent_needed` the app answers by asking for a PIN.

A thing the sync finds new starts as its kind usually is: scenes, doors, the garage, the heating and switches ask, lights, speakers and vacuums do not. The server cannot know what a Home Assistant scene does, so it never guesses a scene is harmless. A sync never changes a parent's choice.

Two things a parent should know before clearing one:

- A scene can lock or unlock doors and open the garage. Once its PIN is cleared, any kid, the bare wall and any write token can run it, and so can do all that it does.
- A door, the garage or the heat with its PIN cleared can be changed by any write token, a kid and the bare wall, with no PIN at all.

Clearing `needsPin` on a door, the garage, the heating or a switch takes the PIN on the write itself every time (`loosen.go`): a session a parent left open and a kid cannot loosen a lock's rule. A switch is on the list because it may run a heater. A vacuum is not: it opens nothing.

## When Home Assistant stops saying a thing

The sync never deletes a thing, and never treats a short answer as a house with fewer things. A thing Home Assistant stops saying is marked gone: it is left out of every read and every change answers 404, but its row, and the parent's `needsPin` choice on it, stay, so it returns as the parent left it. An answer with no devices at all, from a house that had some (Home Assistant starting up, or its states unreadable), fails that run and changes nothing.

## Who sees what

The house is a thing a parent can show or hide (Admin, Visibility): `house.all`, and in it `house.lights`, `house.scenes`, `house.speakers`, `house.cameras`, `house.signals` (the doors, the garage, the heat, the laundry and the bins) `house.vacuum` (the vacuums and their maps), `house.switches` and `house.sensors`. All start open. `GET /house` leaves out of its answer every part its reader may not see (and says only `isMoreForParents`), and a change to a thing in such a part answers 404, as for a thing that is not there. The House page itself is a thing too (`house.page`); hiding it does not hide the answer.

## The heat's range

The thermostat is set within the range Home Assistant gives it (`min_temp` and `max_temp`, 50 to 90 when it gives none), whatever the unit. A target outside it is refused with "Choose a temperature from 50 to 90."

## Scenes in a loop

A scene or a vacuum's action is read back from Home Assistant straight after it ran, but no more than once in 5 seconds however many ran.

## Camera pictures

`GET /house/cameras/{id}/snapshot` is a camera's picture now, as a JPEG or PNG. The server fetches it from Home Assistant (`/api/camera_proxy/<camera>`) with the token and sends the bytes on; the camera's address, Home Assistant's address and the token are never in the answer, a redirect or a log.

- **Who:** a wall, a kid or a parent, and a kid locked wall (it is a read). Never a service token of any scope: 403 "This is not for a token." A token lives outside the house.
- **What decides:** `house.cameras` (and `house.all`). A reader it is hidden from gets 404, the same as a camera that is not there, on every request: what is kept for one reader is never served to another without this check first.
- **Kept:** 10 seconds, in memory, and only while the house is still set up at the address it came from (taking the address away drops every picture), one picture per camera, so several screens make one call to Home Assistant, and walls that ask at once wait for the one call. Never written to disk, never logged (not the picture, not its size). The answer is `Cache-Control: no-store`.
- **After the connection changes:** every kept picture is dropped the moment a parent changes Home Assistant in Admin (its address, a key typed or cleared, the connection taken away) and when House is switched off, whichever way the switch is. A picture being fetched at that moment is of the old house: nobody is given it (not the reader who asked, not one who joined it) and it is not kept; the next ask is made of the house as it is now. Before every read the connection is asked again, so nothing is served after a disconnect or a cleared token. **Known gap:** this is in one process. With several copies of the server (issue #266) a change saved on one does not clear the others, which keep their pictures and any fetch under way for up to 10 seconds. That is work for the several-copies goal, whose event bus can carry it.
- **Passed on only if it is a picture:** the server looks at the bytes, not at what Home Assistant says they are, and passes on a JPEG or a PNG of at most 2 MB. Anything else (a page, an SVG, a GIF, nothing, too much) is 409 "Home Assistant sent no picture." and is not kept. 409 also when Home Assistant is not set up, did not answer or turned the token away.
- The stand-in answers a gray square. No test fixture is a real camera's picture.

### A vacuum's map

A vacuum's map is a camera in Home Assistant. A parent picks which camera with `PUT /house/vacuums/{id}/map { cameraId }` and takes it away with `DELETE /house/vacuums/{id}/map`; both answer the Admin choice (`GET /house/vacuums/{id}/rooms`), which lists the house's cameras by name as `cameras`, the one picked marked `isMap`. Only a parent may pick, never a kid, a wall or a token. One camera is one vacuum's map: a camera another vacuum picked is not offered, and picking it is 409 "That camera is another vacuum's map." A camera that is not there is 409 "Choose from the house's cameras."

- **The pick is the parent's.** A sync never changes or drops it. A camera Home Assistant drops leaves the vacuum's `hasMap` false and the pick kept, so the map comes back with the camera.
- **One door.** A camera picked as a map leaves `House.cameras` for every reader, and `GET /house/cameras/{id}/snapshot` answers 404 for it, for every reader, a parent too. Its picture is served only by `GET /house/vacuums/{id}/map`.
- **What decides:** `house.vacuum` (and `house.all`), not `house.cameras`. A reader it is hidden from gets 404, as for a vacuum that is not there, and so does a vacuum with no map or whose camera is gone.
- **The rest is the camera picture's:** the same fetch, the same JPEG or PNG and 2 MB check, the same 10 second keep per camera, the same drop on a connection change, `no-store`, never a token (403). The check comes before the kept picture on every request.
- The stand-in answers a gray square for its map camera, Vacuum map.

## The things that can ask for the PIN

`GET /house/things` (a parent) lists every light, scene, speaker, switch, door lock, vacuum, the garage and the thermostat with `needsPin`, for Admin: `kind` is `light`, `scene`, `speaker`, `switch`, `lock`, `garage`, `climate` or `vacuum`. A thing Home Assistant has stopped saying is listed with `isGone`, so a parent can see what is remembered. Cameras and sensors have no PIN and are not listed. Choose with `PUT /house/things/{id}`.

## The doorbell

The server does not poll for a doorbell: a minute is too slow. Make a Home Assistant automation that calls `POST /api/v1/notices` with a service token of the **write** scope (not read, which cannot write, and not admin, which is more than it needs):

```json
{ "type": "house.doorbell", "kind": "event", "level": "attention", "title": "Someone is at the front door", "expiresInSeconds": 120 }
```

The notice names the door or camera and nothing else: never an address, a token or a picture. A picture is not put in a notice: the House screen fetches it itself, through the snapshot route above, as a wall, a kid or a parent.

## The log

Every change is a line in Admin's Logs (`kit.Record`), by name and never by address: the light, room, scene, speaker, switch, door, garage, heat or vacuum that was changed, who did it (the person, or the wall), and a change Home Assistant did not take, as refused. Every `needsPin` change is there too, with the thing's name and what it was set to. Locking or unlocking a door, opening or closing the garage, running a scene, setting the heat and starting, pausing, sending home or sending a vacuum to clean rooms also say so in the log of whoever did it (`kit.Logs`). The house is for the whole family, so that line carries no `Thing`: there is no rule that hides it.

## Seed

`make seed` writes the sample house (`sample.go`) as rows marked `is_sample`. They act like any other rows. The seeded scenes that only set lights and sound do not ask for a PIN, so a seeded house is usable by a kid; Bedtime, which locks up, does. The seeded vacuum is named Robot vacuum, docked, its battery on a sensor; it can clean rooms, and Kitchen, Hall and Living room are ticked. Its map is the camera Vacuum map, which is not among the seeded cameras. The seeded switches are Coffee maker (Kitchen, no PIN) and Space heater (Living room, asks); the sensors a temperature and a leak sensor in the Kitchen, a humidity in the Living room and a door contact and a motion sensor in the Hall. The first real sync deletes the seeded rows before it writes its own.
