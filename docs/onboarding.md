# Onboarding: from install to a working wall

One page for a new household. It follows the steps in order, from a host with Docker to a wall that shows your family. The pictures are from the sample household, The Alder House: Alex, Jo, Fi and Wren. Yours will show your own names.

The whole path takes about 15 minutes. You need a host with Docker and the Compose plugin, `openssl`, and a browser on the screen that will be the wall.

## 1. Install

Follow README, "Deploying", steps 1 and 2: take `compose.yml` from a release, write `.env` and `app.env`, then start the stack.

```bash
docker compose pull app
docker compose up -d --no-build --wait
```

`--wait` returns when the database and the app are both healthy. Keep a copy of `INTEGRATIONS_SEAL_KEY` (in `app.env`) in a password manager. It cannot be remade.

## 2. Get the setup code

On a fresh database the server prints a setup code in its log:

```bash
docker compose logs --no-log-prefix app | grep 'Setup code'
```

The code works once and lapses after an hour. A restart prints a new one. Do this step before anyone else can reach the address.

![The first screen, with First time? and a box for the setup code](onboarding/01-code.png)

## 3. Household

Open `PUBLIC_URL` in the wall's browser, choose "First time?" and type the code. Then give the household a name and pick its time zone.

![Household: a name and a time zone](onboarding/02-household.png)

## 4. You

Add the first parent: your name, a color and a PIN of 4 to 8 digits, typed twice. The PIN is never kept on the screen or in the browser.

![You: Alex, a color and a PIN](onboarding/03-you.png)

## 5. Family

Add everyone else: a name, a color, Parent or Kid, and a PIN for each parent. No two people share a color. Add more any time later in Admin.

![Family: Alex, Jo, Fi and Wren](onboarding/04-family.png)

## 6. This screen

Name this screen and say what it is: a wall or tablet, or a phone.

![This screen: Kitchen wall, Wall or tablet](onboarding/05-screen.png)

## 7. Done

The last screen says the household is set up.

![Done: the household is set up](onboarding/06-done.png)

"Open the wall" shows the wall with your family's faces. Tap your face to sign in.

![The wall, with Alex, Jo, Fi and Wren](onboarding/06-wall.png)

If setup stops halfway, open the address again. The screen offers "Finish setting up" and carries on at the step where you left off.

## Next

- **More screens.** Open `PUBLIC_URL` on the next screen. It shows a short code. A parent types it in Admin, Devices, "Add a device". See `docs/kiosk.md` for a Raspberry Pi or a tablet.
- **Connections.** YNAB, Google Calendar and Seerr are connected in Admin, Integrations. README, "Deploying", lists the keys.
- **Backups and upgrades.** README, "Deploying", and `docs/upgrading.md`.
- **Changing anything above.** Admin.
