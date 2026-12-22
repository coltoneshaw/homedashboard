# Staging manifests (drafts)

**Not the current plan:** since 22 December the app runs on the living-room Raspberry Pi from `deploy/compose.yml` (PLT-2 in `docs/requirements.md`).

**These are drafts. Do not apply them to any cluster.** Several values are placeholders that would fail or point at the wrong thing, and nothing here has been checked against the live cluster. Any deploy, to staging or production, is the owner's to approve.

They describe homedashboard at `home-staging.example.com`: a namespace, a CloudNativePG database, the app Deployment and Service, and a Traefik IngressRoute behind Authentik forward-auth. They assume the CloudNativePG and Traefik CRDs already exist. `postgres.yaml` uses the upstream CloudNativePG API, `postgresql.cnpg.io/v1`; the version beekeeper runs is not confirmed.

## How they fit the rest of the repo

- Image: the release flow (`.github/workflows/release.yml`) publishes `ghcr.io/coltoneshaw/homedashboard:vX.Y.Z` and puts the digest in the release notes. `app.yaml` must use a published release by digest, never a branch build (see `docs/ship.md`).
- Database: the app reads `DATABASE_URL` from the `uri` key of the Secret CloudNativePG generates (`homedashboard-db-app`). No credential value is in these files.
- Environment: the same settings as `deploy/compose.yml`. The container runs as uid 65532, as in the distroless Dockerfile. `PUBLIC_URL` and `COOKIE_SECURE` assume HTTPS at the staging address.
- `AUTH_SSO_ENABLED` is set to `false`. Traefik still requires an Authentik sign-in for every request, but the app ignores the `X-authentik-*` headers, so people sign in to the app with an enrolled browser and PIN as they do today.

## Authentik forward-auth: what was checked

Checked against the beekeeper notes in this repo (`docs/requirements.md` section 5) and the previous company's handover:

- Confirmed: beekeeper serves LAN apps through Traefik internal with Authentik forward-auth, and an existing app route there is an `IngressRoute` on `traefik-internal`.
- Confirmed in this repo: when `AUTH_SSO_ENABLED=true`, the app refuses to start without `AUTH_TRUSTED_PROXIES` and an `AUTH_SSO_PROXY_SECRET` of at least 32 characters. It trusts `X-authentik-username` and `X-authentik-groups` only from those proxy addresses and only with the secret in `X-HD-Proxy-Secret`.

Not confirmed (no beekeeper source was available):

- The entry point. `websecure` is a guess; beekeeper may select the internal Traefik by entry point, ingress class or annotation.
- The Authentik Middleware name and namespace, and whether Traefik allows cross-namespace Middleware references. Both names in `ingress.yaml` are placeholders.
- Which headers the Authentik outpost passes through (`authResponseHeaders`), and whether Traefik strips client-supplied `X-authentik-*` headers before they reach the app.
- The certificate source for TLS.

Before `AUTH_SSO_ENABLED` is turned on, staging also needs: the Traefik pod or node addresses for `AUTH_TRUSTED_PROXIES`, the proxy secret delivered as a Kubernetes Secret (never written here), a Middleware that adds `X-HD-Proxy-Secret` only after sign-in, and a separate route for the wall that skips forward-auth and strips `X-authentik-*` and the secret header. None of that is in this draft, so the wall cannot reach staging yet.

## Reachability

- From outside the cluster: only through the IngressRoute, which has the forward-auth Middleware on its only route.
- Inside the cluster: the Service is `ClusterIP` and there is no NetworkPolicy, so any pod in the cluster can reach the app on 8080 without Authentik. The app's own sign-in still applies. Whether beekeeper adds a NetworkPolicy per app is one of the conventions below.

## Open inputs from the owner

All of these are needed before staging is applied. They are not being asked yet; Frank will ask when staging is on the plan.

1. Image: which release to run, by digest, and whether the cluster needs a pull secret for GHCR.
2. Storage: storage class and size for the database (`10Gi` is a placeholder), and the CloudNativePG operator version.
3. Backups: target object store, retention, credential delivery, WAL archiving, and a restore test. The backup stanza in `postgres.yaml` is a comment until these exist.
4. TLS: certificate secret or resolver for `home-staging.example.com`, and the internal entry point.
5. Migration rollout: migrate on app start (`MIGRATE_ON_START=true`, as in `deploy/compose.yml`) or a separate controlled step before rollout.
6. Authentik: Middleware name and namespace, the headers it passes, and the proxy secret, as listed above.
7. Beekeeper conventions: beekeeper's notes say apps use the bjw-s `app-template` HelmRelease, iSCSI volumes, VolSync backups and SOPS secrets, deployed through a beekeeper PR and Flux. These plain manifests may need to become that shape. Also namespace naming, labels, resource limits and NetworkPolicy.
