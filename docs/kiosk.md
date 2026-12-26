# Running the wall on a screen

The wall is a web app. Any screen that can run a current browser full screen can be a wall. This page is for the person setting one up: what the browser must do, a recipe for a Raspberry Pi, a recipe for a tablet, what sound needs, how to enroll the screen, and what to expect when the server restarts.

Generic steps only. Panels, browsers and operating systems differ, and some flags change between versions. Where a command or flag may have moved, this page says to check your version. Test each step once on your own screen before you mount it.

## 1. What the wall needs from a browser

The minimum is Safari 14.1 (iPadOS 14.5) and Chrome 85. The wall looks its best on Safari 16.4 and Chrome 111. Between those, a few layouts that size themselves to their tile and a few colors fall back to plainer ones. The floor comes from the syntax the app is built in, and `web/src/lib/polyfills.ts` adds the newer built-in methods that browser lacks. No old tablet browser has been tested against it. Try the screen: if the wall draws and a touch works, it is fine.

What the app uses, so you can judge an old browser:

- **A live stream.** The page keeps an `EventSource` open to `/api/v1/events` so changes show at once (`web/src/lib/useLiveUpdates.ts`). Without `EventSource` the page does not listen and shows what it last read.
- **Sound.** The Web Audio API (`web/src/shared/sounds/audio.ts`). A browser without it plays no chimes and the cards still show.
- **Screen wake lock.** Optional (`web/src/shared/board/idle/useWakeLock.ts`). The page asks to keep the screen on while idle photos show. A browser without it, or one that refuses, simply skips it.
- **Cookies and storage.** The screen is known by the `hd_device` cookie, which lasts 400 days. A browser that clears cookies on exit, or a private window, will lose the enrollment. Keep a normal, persistent profile.

A browser a screen cannot update (an old tablet) is the usual problem. A browser too old for the wall shows "This browser is too old to show the wall." with the versions to use. iPadOS 12 and 13 cannot run the app's script, so after one automatic reload they show that message.

## 2. Raspberry Pi

Any Linux board that runs Chromium can follow this. Use the OS's own desktop image, log in to the desktop automatically (for example with `raspi-config`, which needs `sudo`), and turn off screen blanking in the desktop's settings.

### The browser

The package is `chromium` on current Raspberry Pi OS and `chromium-browser` on older images. Check which you have.

```sh
chromium \
  --kiosk \
  --no-first-run \
  --noerrdialogs \
  --disable-infobars \
  --disable-session-crashed-bubble \
  --autoplay-policy=no-user-gesture-required \
  --user-data-dir="$HOME/wall-profile" \
  https://YOUR-WALL-ADDRESS/
```

What each one is for:

| Flag | Why |
|---|---|
| `--kiosk` | Full screen, no address bar, no tabs. |
| `--no-first-run` | Skips the welcome and default-browser prompts that would sit on the wall until someone touched them. |
| `--noerrdialogs` | Keeps browser error dialogs off the screen. This also hides browser warnings, certificate pages included, so use an address you trust. |
| `--disable-infobars` | Hides notice bars such as "Chromium didn't shut down correctly". Check your Chromium version: some bars are no longer switched off by this. |
| `--disable-session-crashed-bubble` | Skips the "Restore pages?" bubble after a crash or a power cut, which would otherwise wait for a tap. |
| `--autoplay-policy=no-user-gesture-required` | Lets the page play sound without a touch first, so the wall sounds with no tap and shows no chip. It takes effect at the next browser start. Without it the wall needs one tap after each load (section 4). |
| `--user-data-dir=...` | A fixed profile, so the `hd_device` cookie survives restarts. Do not clear this folder or the screen needs enrolling again. |

If the browser asks to unlock a keyring on start, add `--password-store=basic` (check your Chromium version). Check your Chromium version for any flag that is rejected: run `chromium --version`, and read the browser's own `chrome://version` page for the command line it started with.

### The microphone (Talk)

Talk listens through the browser's microphone, which a browser gives only to an `https://` page or to `http://localhost`. On a wall reached over plain `http://`, Talk has no microphone. Two ways to give it one:

- **https.** Serve the stack over https (the README's "https (optional)") and point the kiosk at the `https://` address. With Caddy's own certificate authority, the Pi's browser has to trust its root: import it into the wall's profile once (Chromium: Settings, Privacy and security, Security, Manage certificates, Authorities, Import; check your Chromium version), or run the kiosk with a public certificate. This is the way that also serves phones.
- **One address treated as secure.** For the wall's own browser only, Chromium can treat one plain address as secure. Add both flags to the command above, naming the wall's own address and nothing else:

  ```
  --unsafely-treat-insecure-origin-as-secure=http://YOUR-WALL-ADDRESS:8080
  --user-data-dir="$HOME/wall-profile"
  ```

  It needs its own `--user-data-dir` (the wall already has one) and is not tested on every Chromium version: check that the microphone prompt appears, and the browser's `chrome://version` page for the flag. On that address the wall's microphone audio and its session cookie cross the home network unencrypted: anyone on the network who can watch its traffic can hear what Talk hears and use the wall's sign-in. Use it only on a network you trust, and prefer https. A phone cannot do this; it needs https.

The microphone is switched on in Admin. The sound stays on the home server: see the README's "Talk's hearing (optional)".

### Restarting the browser when it dies

The page reloads itself after a fault, up to a limit (section 6). A dead browser process needs something outside it. A systemd user unit does that. Save as `~/.config/systemd/user/wall.service`:

```ini
[Unit]
Description=The wall in a kiosk browser

[Service]
ExecStart=/usr/bin/chromium --kiosk --no-first-run --noerrdialogs --disable-infobars --disable-session-crashed-bubble --autoplay-policy=no-user-gesture-required --user-data-dir=%h/wall-profile https://YOUR-WALL-ADDRESS/
Restart=always
RestartSec=5
```

There is no `[Install]` section on purpose. A user unit cannot find the screen by itself: it needs `DISPLAY` (and `XAUTHORITY`) on X11, or `WAYLAND_DISPLAY` on Wayland, and `graphical-session.target` is not reached in every Pi desktop session, so a unit tied to that target can be enabled and never run. Start it from the desktop session instead, so the variables exist. Put this in the desktop's autostart (the file and its place depend on the desktop and OS version: check yours):

```sh
systemctl --user import-environment DISPLAY WAYLAND_DISPLAY XAUTHORITY
systemctl --user start wall.service
```

Run `systemctl --user daemon-reload` once after saving the unit. Variables the session does not have are skipped. Check that the browser has the right one by looking at `systemctl --user status wall.service`.

This unit was written from the systemd and Chromium documentation. It was not run on a Pi with exactly these lines, so test it, and adapt the path to the browser (`which chromium`) and the environment to your desktop.

`Restart=always` restarts a browser that exits or crashes. It does not catch one that hangs with a frozen page. For that, a watchdog is yours to add, and this page has no recipe for it.

### Switching the panel off and on

The tools below are separate packages that you may have to install, with root (`sudo apt install`, check the package names on your OS): `xset` is in `x11-xserver-utils`, `wlr-randr` has its own package, and `cec-client` is in `cec-utils` (check your version).

A page cannot switch a panel off. Do it from outside, on a schedule (a systemd timer or cron) or from Home Assistant (a shell command or an SSH call). Which command works depends on the panel and the graphics stack. Test each one by hand first.

- **X11, a display that speaks DPMS:**
  - Off: `xset dpms force off`
  - On: `xset dpms force on`, or any key or touch event
  - If the screen blanks by itself, `xset s off -dpms` turns that off.
  - The command needs `DISPLAY=:0` and the right `XAUTHORITY` when run from cron or SSH.
- **Wayland (for example a wlroots desktop; check your version, the tools and their options change):**
  - Off: `wlr-randr --output NAME --off`
  - On: `wlr-randr --output NAME --on`
  - `NAME` is what `wlr-randr` lists. Other compositors use other tools.
- **A TV that speaks CEC (libcec's `cec-client`; check your version, `-d 1` is its log level):**
  - Off: `echo 'standby 0' | cec-client -s -d 1`
  - On: `echo 'on 0' | cec-client -s -d 1`
  - Not every TV or HDMI cable passes CEC, and some TVs ignore it.
- **A panel with its own backlight control** (a touch display with a backlight file under `/sys/class/backlight/`): writing `0` to its brightness file dims it. That needs root, or a udev rule that lets your user write the file. The name and range differ per panel.

Touch wake is also panel-specific. Some panels wake on a touch by themselves, some do not, and some wake and then ignore that first touch. Try yours. A touch that does not wake the panel means the schedule is the only way back.

## 3. Tablets

### Android

- **Keep it awake while charging.** (Menu names differ by Android version: check yours.) In Developer options, turn on "Stay awake" (the screen never sleeps while charging). Developer options is hidden until you enable it in the tablet's settings. Turn this on only for a wall that stays on a charger.
- **Lock it to one app.** Android's own screen pinning (Settings, Security, "App pinning" or "Pin app", the name varies) holds the screen on the browser until a gesture and the screen lock. A kiosk browser app does the same with more control. For example, Chrome with screen pinning is enough to start. Kiosk apps differ in price and features: read what they offer first.
- **Bars.** The wall ships no web app manifest, so a home screen icon is not known to open it without the browser's bars. Do not count on it. Screen pinning is what holds the screen on the page.
- **Sound.** Touch the screen once after each reload. A flag cannot be set on a tablet without a computer attached. The wall needs no tap only where the browser lets its sound run on its own, which a kiosk app may allow: check its options, and see what the chip shows after a load (section 4).
- **Cookies.** Do not use a private tab. Do not turn on "clear data on exit".

### An old iPad

Menu names differ by iPadOS and iOS version: check yours.

- **Keep it awake.** Settings, Display and Brightness, Auto-Lock, Never. Keep it on a charger.
- **Lock it to Safari.** Settings, Accessibility, Guided Access. Turn it on, open the wall in Safari, triple-click the side or home button, and Start. Set a passcode so a visitor cannot leave.
- **Bars.** The wall ships no web app manifest and no iOS web app tags, so expect Safari's bars to stay (not tested; it depends on the version). Guided Access is what holds the screen on the page.
- **What Safari will not do:**
  - Play sound before a touch. There is no flag, and Guided Access does not change that. After every reload the wall is silent until someone touches it (the tap the wall asks for, section 4).
  - Run a kiosk flag, or restart itself when it dies.
  - Keep a long-running page forever: Safari may drop it in the background and reload it.
- An iPad too old for the current iOS may not draw the wall at all (section 1).

## 4. Sound on a wall

The wall plays its chimes through the browser (the Web Audio API), so the screen needs a sound output that works for the user the browser runs as, and the browser has to let the wall's sound run.

**An output that works.**

- **A Linux kiosk (a Pi or any board).** A sound server must be running for the user the browser runs as, with the output you want as its default: the screen's HDMI audio or a speaker. Current Raspberry Pi OS runs PipeWire (`wpctl status` lists the outputs and marks the default). A system with PulseAudio shows the same with `pactl info`. On Ubuntu Server or another image with no desktop sound, install the pieces, then start the sound services for the user the browser runs as: `sudo apt-get install --no-install-recommends pipewire pipewire-pulse pipewire-alsa wireplumber alsa-utils`, then, as that user, `systemctl --user enable --now pipewire pipewire-pulse wireplumber` (the user needs a session that stays logged in; check your image for how the user services start). The sound server usually picks the screen's HDMI output as the default. If it did not, `wpctl status` lists the outputs (the default has a star), and `wpctl set-default <id>` sets the one you want; run both as the browser's user. Test it as that user, in the desktop session: `speaker-test -c 2 -t wav -l 1` (from the `alsa-utils` package) says "Front Left" and "Front Right" through the speakers. If you hear nothing, fix that first: no setting in the wall helps a screen that has no sound. This page does not claim these steps were tested on your image: run the test command, then load the wall and check as below.
- **An iPad or an Android tablet.** Nothing to set up. Turn the volume up, and on an iPad check that it is not muted in Control Center.

**With or without a tap.** The wall counts its sound as on while the browser lets it run:

- **Chromium with the flag.** With `--autoplay-policy=no-user-gesture-required` on the kiosk's launch line (section 2; it takes effect at the next browser start) the sound runs as soon as the page loads. The wall plays with no tap and the chip does not appear.
- **Chromium without the flag.** One tap after each load, as the chip says.
- **Safari.** It has no such setting: one tap after each load.
- **Other browsers and kiosk apps.** A browser or an app that lets the page's sound run without a tap needs none: the wall notices and shows no chip. One that does not needs the tap. The chip tells you which you have.

If the sound later goes back to being held (the browser suspends it), the chip returns.

**To check.** Load the wall and leave it untouched. No chip, and a chime when one is due, means no tap is needed. A chip means one tap is.

**The chip.** While the browser holds the wall's sound, the wall shows a chip, "Tap anywhere to turn on sound". Only a wide desktop window shows the words; on anything narrower it is the speaker icon alone. One tap anywhere on the page clears it, and sound works until the next reload.

**Reading aloud.** Read to me is off until a parent turns it on in Admin, under Modules.

**Reading aloud.** Read to me is off until a parent turns it on in Admin, under Modules.

## 5. Enrolling a screen without typing the address

The wall never asks you to type a long address on the screen.

- **The claim code.** Open the wall's address in the screen's browser (the one address you type once, or save as the home page). A screen nobody enrolled shows a short claim code: two groups of four characters. On any signed-in screen, a parent opens Admin, Devices, Add a device, and types the code. The screen then enrolls itself. The code is asked for when the page opens, lasts 10 minutes and is replaced by "New code" on the screen.
- **The enroll link and QR code.** A parent adds a device in Admin, Devices. The answer is a link and a QR code. Open the link on the screen, or scan the QR code with the screen's camera or a phone and open it there. `homedashboard device add "Name"` on the server prints the same link.
- The link and QR code are built from `PUBLIC_URL`. If they point at the wrong address, fix that setting (README, Configuration).

The device is a `wall` (the shared screen, which goes back to Today by itself) or a `browser` (a phone or laptop). Choose `wall` for these screens. Away mode hides the household from a `wall` only: a wall enrolled as a `browser` goes on showing everything while you are away.

**Never sign a wall's browser in to the household sign-in** (the proxy's sign-in page). If that browser then loses its wall cookie, it is no longer a wall but the person who signed in, with everything they may see and do, away or not.

If the household is marked away and no parent can turn it off on a phone or at the wall, run `homedashboard away off` on the server. It prints "Away is off." and the open walls come back at once.

If a screen's cookie is cleared, it shows a claim code again and a parent enrolls it again. Nothing else is lost.

## 6. What happens on a release, a restart or a lost network

The page looks after itself in these cases:

- **A new release.** The server stamps its version into the page. When the server says it runs a different one, the page reloads itself after 30 seconds without a touch (`web/src/lib/newVersion.ts`). It waits for a write to finish or a dialog to close, and reloads at once if the tab is hidden. A reload that has waited more than a minute is shown as overdue.
- **A server restart.** The live stream reconnects, and asks again when the network returns or the page is shown again (`web/src/lib/useLiveUpdates.ts`). The page reads everything again after it reconnects.
- **A lost network.** The same: when the network comes back, the stream returns and the page catches up. While it is down, the wall keeps showing what it last read, and does not say that it is stale.
- **A fault in the page.** It shows "This did not load" and counts down 10 seconds, then asks `GET /health`. When the server answers, the page reloads. While the server does not answer, it says "Waiting for the server" and asks again every 10 seconds. A "Try again" button asks at once (`web/src/app/ErrorBoundary.tsx`). The page reloads itself at most 3 times in 5 minutes. After that it waits for a tap, so a fault that returns at once does not loop. The count is kept per tab, in the tab's session storage: a new tab starts again, and a closed tab forgets it.
- **Browser too old.** A browser that cannot run the app shows "This browser is too old to show the wall." from `web/index.html`, with the versions to use. The message is chosen by `web/public/fallback.js`, which checks for what the app needs: module scripts, `Promise`, `fetch`, `ResizeObserver`. It also shows the message when the app's own script does not parse. It stays hidden while the app draws, so a slow network or a stopped server does not show it.

## 7. Known gaps

- **A dead or frozen browser is not restarted on a tablet.** On a Pi the systemd unit restarts a browser that exits. Nothing restarts one that hangs.
- **A page fault stops after 3 reloads in 5 minutes.** Then the "This did not load" screen waits for a tap. A fault that keeps coming back needs a person to look at the screen.
- **Sound after a reload.** A browser that holds the page's sound (Safari, Chrome without the autoplay flag, a tablet browser) is silent after each reload (a new release included) until someone taps the screen. On a Pi with the autoplay flag on the launch line no tap is needed.
- **Panel on and off.** The app has no sleep and wake of its own. It holds the screen on only while idle photos show. Use the outside commands in section 2, or the tablet's own screen timeout.
- **A stale wall does not say so.** Without a network the wall shows old data and nothing marks it.
- **Old browsers.** No minimum is stated, and old tablets are not tested.
