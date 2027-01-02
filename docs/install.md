# Install, start to finish

One page from nothing to a wall in use, on either of two paths:

- **Compose**: the app and Postgres on one host with Docker. README, "Deploying", is the long form, with every variable.
- **Kubernetes**: the Helm chart in `deploy/helm/homedashboard`, with Postgres run by CloudNativePG. The chart's README lists every value.

Do the steps of your path, then "On either path": first setup, more screens, sign-in, your services.

What has been walked for real, on throwaway machines, and what has not:

| Step | Compose | Kubernetes |
|---|---|---|
| Install: files or values, seal key, start, health | yes | yes |
| First setup | yes | yes |
| A dump run by hand, read back | yes | yes |
| The nightly schedule firing by itself | no (its lines, run by hand) | yes (the kustomize CronJob) |
| A copy off the machine | yes | yes |
| Dumps on network storage | no | no |
| A restore proven with `seal check` | yes | yes |
| A change of settings, applied | no | yes |
| An upgrade to a new release, and the way back | no | no |
| Uninstall, then install again with the data kept | | yes |
| Your services | no | no |
| A real certificate | no | no |
| More than one copy of the app | | no |
| Secrets kept in git, encrypted (GitOps) | | no |

Where a step has not been walked, it says so.

## Before you start

On both paths:

- `openssl`, to make the seal key.
- A password manager, for the seal key.
- The name people will type, such as `dashboard.example.com`, and a way to serve it over https.

The app is for the home network, and for phones away from home over a VPN. It is not for the public internet.

Compose:

- A host with Docker and the Compose plugin (`docker compose version` prints a version).
- For https, a reverse proxy of yours, or the stack's own https front door (README, "https (optional)"). On the home network alone plain `http://` with `COOKIE_SECURE=false` works, except Talk's microphone on a phone, which needs https.

Kubernetes:

- A cluster on Kubernetes 1.30 or later, `kubectl` and Helm 3.
- An ingress controller, and a certificate for the name.
- A storage class made for a database, not network file storage.
- This repository checked out, for the chart.

## Compose

### 1. Get the files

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

### 2. Make the seal key, and save it

The seal key, `INTEGRATIONS_SEAL_KEY`, seals every key a parent types in Admin and every account a parent connects. **It cannot be remade.** Lose it and every connection is made again and every key typed again. Save it in your password manager now, apart from where your backups go: a backup and the key together give every sealed key to whoever holds both.

```bash
printf 'INTEGRATIONS_SEAL_KEY=%s\n' "$(openssl rand -base64 32)" > app.env
chmod 600 app.env
cat app.env      # copy the value into your password manager
```

Keys for your services (`INTEGRATION_<KEY>_<NAME>`, README "Deploying", step 1) go in the same `app.env`.

### 3. Start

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

If it fails: `docker compose logs app` says why.

The setup code for "On either path", step 1:

```bash
docker compose logs --no-log-prefix app | grep 'Setup code'
```

### 4. Backups

`docs/backups.md`, "Compose": a nightly dump, a copy off the machine, and a restore into a second database that `homedashboard seal check` proves opens with the saved seal key. `seal check` is in the release after v0.24.0.

### 5. Upgrade, and the way back

*Not walked yet.* Read `docs/upgrading.md` between your version and the new one first, and take a backup (step 4). Then set `IMAGE` in `.env` to the new tag and digest, and:

```bash
docker compose pull app
docker compose up -d --no-build --wait
```

The server refuses to start on a database newer than its image, and says both versions. If the release did not migrate (its notes say), set the older `IMAGE` again and start. If it did, restore the backup from before the upgrade: `docs/ship.md` section 5. What was written since the backup is lost.

## Kubernetes

The names below are the chart's defaults: release and namespace `homedashboard`, the app `homedashboard`, the database `homedashboard-db`. `deploy/k8s` holds plain kustomize manifests too; the chart is the guided way.

### 1. Check the Postgres operator

The chart needs CloudNativePG 1.30.3 or later, installed first; 1.31.0 is the one tested. The chart does not install it.

```bash
kubectl -n cnpg-system rollout status deploy/cnpg-controller-manager
```

```
deployment "cnpg-controller-manager" successfully rolled out
```

If it fails: install it from CloudNativePG's own release manifest (its docs, "Installation"). Upgrading the operator later restarts the database pods once, a short pause for the wall. Never downgrade it.

### 2. Namespace and secrets

```bash
kubectl create namespace homedashboard
kubectl label namespace homedashboard pod-security.kubernetes.io/enforce=restricted
kubectl -n homedashboard create secret generic homedashboard-integrations --from-literal=INTEGRATIONS_SEAL_KEY="$(openssl rand -base64 32)"
kubectl -n homedashboard create secret tls homedashboard-tls --cert=cert.pem --key=key.pem
```

```
namespace/homedashboard created
namespace/homedashboard labeled
secret/homedashboard-integrations created
secret/homedashboard-tls created
```

Keys for your services (`INTEGRATION_<KEY>_<NAME>`, README "Deploying", step 1) go in the same `homedashboard-integrations` Secret, one `--from-literal` each. The chart never makes a secret and never holds one. With GitOps, an encrypted secret (Sealed Secrets, SOPS) takes the place of these `kubectl create secret` commands (not walked). With Traefik, a certificate resolver can take the place of the TLS Secret (`ingress.ingressRoute.certResolver`).

### 3. Save the seal key

The seal key seals every key a parent types in Admin and every account a parent connects. **It cannot be remade.** Lose it and every connection is made again and every key typed again. Show it once and put it in your password manager, apart from where your backups go:

```bash
kubectl -n homedashboard get secret homedashboard-integrations -o jsonpath='{.data.INTEGRATIONS_SEAL_KEY}' | base64 -d; echo
```

### 4. Write your values file

Copy `deploy/helm/homedashboard/examples/values-example.yaml` to `my-values.yaml` and set each line:

```yaml
image:
  tag: vX.Y.Z
  digest: sha256:...
publicUrl: https://dashboard.example.com
trustedProxies: [10.244.0.0/16]
secrets:
  integrations: homedashboard-integrations
ingress:
  className: traefik
  tlsSecret: homedashboard-tls
postgres:
  storage:
    className: example-storage-class
    size: 10Gi
networkPolicy:
  ingressNamespace: traefik
```

| Value | How to find yours |
|---|---|
| `image.tag`, `image.digest` | the release notes give the two together |
| `publicUrl` | the https name people type |
| `trustedProxies` | the network the ingress controller's pods are on: `kubectl -n <its namespace> get pods -o wide`. Without it every screen looks like one address and the wrong-code limits are shared |
| `ingress.className` | `kubectl get ingressclass`. For Traefik's own IngressRoute, `ingress.kind: IngressRoute` |
| `postgres.storage.className` | required, no default: `kubectl get storageclass`, one made for a database |
| `networkPolicy.ingressNamespace` | the ingress controller's namespace |

Your services' addresses go in too: "On either path", step 4.

Check it:

```bash
helm lint deploy/helm/homedashboard -f my-values.yaml
```

```
==> Linting deploy/helm/homedashboard
[INFO] Chart.yaml: icon is recommended

1 chart(s) linted, 0 chart(s) failed
```

If a value is missing, lint names it, for example:

```
[INFO] Missing required value: postgres.storage.className is required: a storage class made for a database (kubectl get storageclass), not network file storage
```

### 5. Install

```bash
helm install homedashboard deploy/helm/homedashboard -n homedashboard -f my-values.yaml
```

```
NAME: homedashboard
...
STATUS: deployed
REVISION: 1
...
```

The app migrates the database before it starts. Check it:

```bash
kubectl -n homedashboard rollout status deploy/homedashboard --timeout=300s
kubectl -n homedashboard get cluster,pods
curl https://dashboard.example.com/api/v1/health
```

```
deployment "homedashboard" successfully rolled out
NAME                                          AGE   INSTANCES   READY   STATUS                     PRIMARY
cluster.postgresql.cnpg.io/homedashboard-db   49s   1           1       Cluster in healthy state   homedashboard-db-1

NAME                               READY   STATUS    RESTARTS   AGE
pod/homedashboard-8d8765b8-486wg   1/1     Running   0          49s
pod/homedashboard-db-1             1/1     Running   0          44s
{"status":"ok","version":"vX.Y.Z","database":"ok"}
```

If it fails: `kubectl -n homedashboard describe pod` and `kubectl -n homedashboard logs deploy/homedashboard -c app` say why.

The setup code for "On either path", step 1:

```bash
kubectl -n homedashboard logs deploy/homedashboard -c app | grep 'Setup code'
```

Keep `replicas: 1`. More than one copy has not been walked.

### 6. Backups

The chart runs a nightly `pg_dump` to a claim you make, on other storage than the database. Make the claim (`example-backup-class` is a class that is not the database's):

```bash
kubectl -n homedashboard apply -f - <<'EOF'
apiVersion: v1
kind: PersistentVolumeClaim
metadata:
  name: homedashboard-backup
spec:
  accessModes: [ReadWriteOnce]
  storageClassName: example-backup-class
  resources:
    requests:
      storage: 5Gi
EOF
```

Add to `my-values.yaml`, then run the `helm upgrade` of step 7:

```yaml
backup:
  enabled: true
  existingClaim: homedashboard-backup
```

It runs at 03:00 by the cluster's clock, usually UTC (`backup.schedule`), and keeps 14 days (`backup.keepDays`). Run one now and check it:

```bash
kubectl -n homedashboard create job --from=cronjob/homedashboard-backup backup-now
kubectl -n homedashboard wait --for=condition=complete job/backup-now --timeout=120s
kubectl -n homedashboard logs job/backup-now
```

```
job.batch/backup-now created
job.batch/backup-now condition met
... /backup/homedashboard-20270102T142552Z.dump
```

If it fails: `kubectl -n homedashboard describe job backup-now`.

The copy off the cluster and a restore that `homedashboard seal check` proves opens with the saved seal key: `docs/backups.md`, "Kubernetes", steps 3 to 6. `seal check` is in the release after v0.24.0.

*Not walked yet:* the chart's schedule firing by itself (the kustomize CronJob's was), and dumps on network storage.

### 7. Upgrade, and the way back

Read `docs/upgrading.md` between your version and the new one first, and take a backup (step 6). Set the new `image.tag` and `image.digest` in `my-values.yaml`, or change any other value, then:

```bash
helm upgrade homedashboard deploy/helm/homedashboard -n homedashboard -f my-values.yaml
kubectl -n homedashboard rollout status deploy/homedashboard --timeout=300s
```

```
Release "homedashboard" has been upgraded. Happy Helming!
...
deployment "homedashboard" successfully rolled out
```

A changed Secret does not restart the app. After changing one: `kubectl -n homedashboard rollout restart deploy/homedashboard`.

*Not walked yet:* an upgrade to a new release, and the way back. The server refuses to start on a database newer than its image, and says both versions. If the release did not migrate (its notes say), `helm rollback homedashboard -n homedashboard` to the revision before (`helm history homedashboard -n homedashboard`). If it did, restore the backup from before the upgrade. What was written since the backup is lost.

### 8. Uninstall

```bash
helm uninstall homedashboard -n homedashboard
```

```
These resources were kept due to the resource policy:
[Cluster] homedashboard-db

release "homedashboard" uninstalled
```

The database, its volumes, its `homedashboard-db-app` Secret and its network policy stay. A later `helm install` with the same release name and namespace takes them back, data and all.

To really remove the database, and every row in it: the chart's README, "Uninstall". **Deleting the cluster or the namespace deletes the database.** Deleting the namespace deletes the backup claim and the seal key's Secret too. Whether the data on disk goes with a volume is the storage class's reclaim policy.

## On either path

### 1. First setup

On a fresh database the server prints a setup code once, in its log (Compose step 3, Kubernetes step 5, for the command):

```
Setup code: XXXX-XXXX-XXXX. Works once, ...
```

Open the address on the first screen, choose "First time?" and type the code. The pages are Code, Household, You, Family and This screen (`docs/onboarding.md`). Finish them in one go: a setup left at Family does not come back, and the family and the screen's name are then set in Admin. On Household, check the time zone: it starts at the browser's own, so a screen set to UTC gives a household in UTC.

The code works once and lapses after an hour. Do this before anyone else can reach the address: anyone who can read the log within the hour could claim the household.

### 2. More screens

Open the address on the next screen. It shows a short code. A parent signs in on a screen that is already set up, opens Admin, Devices, "Add a device", and types the code with a name for the screen. The new screen finishes by itself. A wall in kiosk mode: `docs/kiosk.md`.

### 3. How people sign in today

- **Screens with a PIN.** Every screen, the wall, a laptop or a phone, is registered once by a parent (step 2). A person on a screen picks who they are, and a PIN guards what is theirs and what only a parent may do.
- **Single sign-on, through a reverse proxy only.** A proxy that signs people in (Authentik's forward-auth, for one) can pass who they are in its headers, and the app trusts them only from the proxies it is told about: README, "Sign-in through Authentik (forward-auth)". The wall stays on its device cookie.
- **Not there yet:** single sign-on to the app directly, and accounts with a password.

Behind a reverse proxy or an ingress, tell the app the proxy's addresses: `AUTH_TRUSTED_PROXIES` with Compose (README, "Behind a reverse proxy"), `trustedProxies` in the chart's values. Without it the app sees every screen at the proxy's address, so the limits on wrong codes and PINs are shared by the whole household.

### 4. Connect your services

*Not walked yet.*

In Admin, Integrations, open the service and type its address:

- **Compose**: the one you open it at on the home network, `http://<local IP>:<port>`. A service in the same stack is reached by its service name, such as `http://mealie:9000` (README, "Mealie (optional)").
- **Kubernetes, in the same cluster**: `http://<service>.<namespace>.svc.cluster.local:<service port>`. `kubectl get svc -A` lists each service, its namespace and its port.
- **Kubernetes, elsewhere at home**: `http://<local IP>:<port>`.

On Kubernetes the chart's network policy lets the app out to the database, DNS and the internet on port 443 only; private and home ranges are kept out of that. Each service must be listed in `my-values.yaml`, then `helm upgrade`:

```yaml
networkPolicy:
  allow:
    inCluster:
      - namespace: recipes
        podLabels: {app: mealie}
        port: 9000
    addresses:
      - cidr: 192.0.2.10/32
        port: 8123
```

An in-cluster rule names the service's pod labels and its **pod** port, not the service port. If the service's namespace has its own policy, it must let the app in too.

Accounts a parent connects (YNAB, Google) need a client id and secret and a redirect address first: README, "Deploying", step 1.

Read to me's voice and Talk's hearing are optional services the Compose stack builds on the host: README, "Read to me (optional)" and "Talk's hearing (optional)". They have no published images.
