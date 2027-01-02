# Install, start to finish

One page from nothing to a wall in use: the server, the seal key, the first setup, how people sign in, the screens, your services, backups and upgrades. This is the Compose path: the app and Postgres on one host with Docker. README, "Deploying", is the long form of these steps, with every variable. The Kubernetes half of this page is still to come; until then `deploy/k8s` holds reference manifests (README, "Kubernetes").

What has been walked for real, on a throwaway machine, and what has not:

| Step | Walked |
|---|---|
| 1 to 5: files, seal key, start, first setup | yes |
| 7: your services | no |
| 8: nightly backup, copy off, proven restore | no (a manual dump and restore was) |
| 9: upgrade and rollback | no |
| A real certificate | no |

Where a step has not been walked, it says so.

## Before you start

- A host with Docker and the Compose plugin (`docker compose version` prints a version).
- `openssl`, to make the seal key.
- A password manager, for the seal key.
- The name people will type, such as `dashboard.example.com`, and a way to serve it over https: a reverse proxy of yours, or the stack's own https front door (README, "https (optional)"). On the home network alone plain `http://` with `COOKIE_SECURE=false` works, except Talk's microphone on a phone, which needs https.

The app is for the home network, and for phones away from home over a VPN. It is not for the public internet.

## 1. Get the files

Take the compose file from the release you deploy (`vX.Y.Z`), and write `.env`:

```bash
mkdir homedashboard && cd homedashboard
curl -fsSLO https://raw.githubusercontent.com/coltoneshaw/homedashboard/vX.Y.Z/deploy/compose.yml
cat > .env <<EOF
IMAGE=ghcr.io/coltoneshaw/homedashboard:vX.Y.Z@sha256:...
POSTGRES_PASSWORD=$(openssl rand -hex 16)
PUBLIC_URL=https://dashboard.example.com
COOKIE_SECURE=true
EOF
chmod 600 .env
```

The digest is in the release notes. README, "Deploying", step 1, has the table of what each line is.

On the home network with plain http, two lines change. Use the address screens will open:

```
PUBLIC_URL=http://<host>:8080
COOKIE_SECURE=false
```

The app is published on port 8080 of every interface. To change that, add one line to `.env`: `APP_PORT=8081` for another port (then `PUBLIC_URL` says `:8081` too), or `APP_PORT=127.0.0.1:8080` when a reverse proxy on the same machine is the only way in.

## 2. Make the seal key, and save it

The seal key, `INTEGRATIONS_SEAL_KEY`, seals every key a parent types in Admin and every account a parent connects. **It cannot be remade.** Lose it and every connection is made again and every key typed again. Save it in your password manager now, apart from where your backups go: a backup and the key together give every sealed key to whoever holds both.

```bash
printf 'INTEGRATIONS_SEAL_KEY=%s\n' "$(openssl rand -base64 32)" > app.env
chmod 600 app.env
cat app.env      # copy the value into your password manager
```

Section 8 proves a restore with `homedashboard seal check`. It is in v0.25.0, the release after v0.24.0, and later; an older image does not have it.

Keys for your services (`INTEGRATION_<KEY>_<NAME>`, README "Deploying", step 1) go in the same `app.env`.

## 3. Start

```bash
docker compose pull app
docker compose up -d --no-build --wait
```

It migrates the database on start. Then, from any machine that can reach the name:

```bash
curl https://dashboard.example.com/api/v1/health
```

With plain http, use the same address as `PUBLIC_URL`: `curl http://<host>:8080/api/v1/health`.

```
{"status":"ok","version":"vX.Y.Z","database":"ok"}
```

## 4. First setup

On a fresh database the server prints a setup code once, in its log:

```bash
docker compose logs --no-log-prefix app | grep 'Setup code'
```

```
Setup code: XXXX-XXXX-XXXX. Works once, ...
```

Open the address on the first screen, choose "First time?" and type the code. The pages are Code, Household, You, Family and This screen (`docs/onboarding.md`). Finish them in one go: a setup left at Family does not come back, and the family and the screen's name are then set in Admin. On Household, check the time zone: it starts at the browser's own, so a screen set to UTC gives a household in UTC.

The code works once and lapses after an hour. Do this before anyone else can reach the address: anyone who can read the log within the hour could claim the household.

## 5. More screens

Open the address on the next screen. It shows a short code. A parent signs in on a screen that is already set up, opens Admin, Devices, "Add a device", and types the code with a name for the screen. The new screen finishes by itself. A wall in kiosk mode: `docs/kiosk.md`.

## 6. How people sign in today

- **Screens with a PIN.** Every screen, the wall, a laptop or a phone, is registered once by a parent (step 5). A person on a screen picks who they are, and a PIN guards what is theirs and what only a parent may do.
- **Single sign-on, through a reverse proxy only.** A proxy that signs people in (Authentik's forward-auth, for one) can pass who they are in its headers, and the app trusts them only from the proxies it is told about: README, "Sign-in through Authentik (forward-auth)". The wall stays on its device cookie.
- **Not there yet:** single sign-on to the app directly, and accounts with a password.

Behind a reverse proxy, set `AUTH_TRUSTED_PROXIES` (README, "Behind a reverse proxy"). Without it the app sees every screen at the proxy's address, so the limits on wrong codes and PINs are shared by the whole household.

## 7. Connect your services

*Not walked yet.*

In Admin, Integrations, open the service and type its address, the one you open it at on the home network: `http://<local IP>:<port>`. A service in the same stack is reached by its service name, such as `http://mealie:9000` (README, "Mealie (optional)").

Accounts a parent connects (YNAB, Google) need a client id and secret and a redirect address first: README, "Deploying", step 1.

Read to me's voice and Talk's hearing are optional services the stack builds on the host: README, "Read to me (optional)" and "Talk's hearing (optional)". They have no published images.

## 8. Backups

*Not walked yet.* `docs/backups.md`, "Compose": a nightly dump, a copy off the machine, and a restore into a second database that `homedashboard seal check` proves opens with the saved seal key. `seal check` needs v0.25.0 or later.

## 9. Upgrade, and the way back

*Not walked yet.* Read `docs/upgrading.md` between your version and the new one first, and take a backup (step 8). Then set `IMAGE` in `.env` to the new tag and digest, and:

```bash
docker compose pull app
docker compose up -d --no-build --wait
```

The server refuses to start on a database newer than its image, and says both versions. If the release did not migrate (its notes say), set the older `IMAGE` again and start. If it did, restore the backup from before the upgrade: `docs/ship.md` section 5. What was written since the backup is lost.
