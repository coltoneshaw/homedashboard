# House

The House screen on real data: lights by room, scenes, speakers, cameras, the doors, the garage, the heating, the laundry and the bins. `internal/house` is the server, `internal/mock/homeassistant` the stand-in anyone can run, `web/src/modules/house` the screens.

## Where the truth is

Home Assistant. `home_assistant` is an integration (`docs/integrations.md`): the address is a setting a parent types in Admin, the token a secret (`INTEGRATION_HOME_ASSISTANT_TOKEN`, or typed in Admin). The sync reads `GET /api/states` and one template for the areas of lights and speakers, every 5 minutes and every minute while a House screen is open, and keeps the result in `house_devices` so a screen reads without asking.

`hub.go` is the one file that knows Home Assistant's REST API. A different way in is a different `hub`.

| Home Assistant says | The house keeps |
|---|---|
| `light.*` | a light, in the room of its area ("Other" without one) |
| `scene.*` | a scene |
| `media_player.*` | a speaker, with its area, track, artist and volume |
| `camera.*` | a camera: its name only |
| `lock.*` | a door |
| `cover.*` with `device_class: garage` | the garage |
| `climate.*` with a target and a current temperature | the heating |
| `binary_sensor.washer_waiting`, `binary_sensor.dryer_running` (its `minutes_left` attribute), `binary_sensor.bins_out` | the laundry and the bins, read only |

The three sensors are helpers a household makes with those names. Nothing else is read, and nothing about where Home Assistant or a camera is leaves the server.

## A change

`PUT /house/lights/{id}`, `/rooms/{id}/lights`, `/speakers/{id}`, `/doors/{id}`, `/garage`, `/thermostat` and `POST /house/scenes/{id}/run` go to Home Assistant first. The copy changes only when it took; when it did not the answer is 409 ("Home Assistant did not answer.", "Home Assistant is not set up yet.", "Home Assistant turned the token away.") and nothing changes. A scene changes what Home Assistant says, so the house is read again straight after it.

A sync that began reading before a change reached Home Assistant must not put the old value back. Every change that took is numbered in `house_hub.changes` inside the transaction that keeps it, and stamps its row; a sync notes the number before it reads and skips any row stamped after.

## Which changes ask for a parent's PIN

A parent chooses, thing by thing: every light, scene, speaker, door, the garage and the heating has `needsPin`, set with `PUT /house/things/{id}` (a parent only). A change to a thing with `needsPin` takes a parent signed in by PIN or a PIN on the write (`pin.go`, the one rule); a kid, a bare wall and a token get the 403 `parent_needed` the app answers by asking for a PIN.

A thing the sync finds new starts as its kind usually is: scenes, doors, the garage and the heating ask, lights and speakers do not. The server cannot know what a Home Assistant scene does, so it never guesses a scene is harmless. A sync never changes a parent's choice.

Clearing `needsPin` on a door, the garage or the heating takes the PIN on the write itself every time (`loosen.go`): a session a parent left open and a kid cannot loosen a lock's rule.

## The log

Locking or unlocking a door, opening or closing the garage and setting the heat say so in the log of whoever did it (`kit.Logs`). The house is for the whole family, so the line carries no `Thing`: there is no rule that hides it.

## Seed

`make seed` writes the sample house (`sample.go`) as rows marked `is_sample`. They act like any other rows. The seeded scenes that only set lights and sound do not ask for a PIN, so a seeded house is usable by a kid; Bedtime, which locks up, does. The first real sync deletes the seeded rows before it writes its own.
