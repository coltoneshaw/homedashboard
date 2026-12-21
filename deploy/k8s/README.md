# Staging manifest draft

These manifests are a draft for `home-staging.silverhollow.xyz`. Nothing here has been applied to a cluster. They assume the CloudNativePG and Traefik CRDs already exist. The task brief mentions a CloudNativePG "3.x API," but the current upstream Cluster API is `postgresql.cnpg.io/v1`. Confirm which operator and API beekeeper actually uses before use.

## Guesses to adapt to beekeeper

- Replace the app image placeholder with a published immutable digest and confirm the registry pull policy.
- Confirm the CNPG operator version, storage class, capacity, resources, backup mechanism, and restore procedure. The `10Gi` storage value is only a placeholder. The backup stanza is intentionally a comment because no object store or credential source has been chosen.
- Confirm the Traefik HTTPS entry point, certificate source, Middleware name and namespace, and whether cross-namespace Middleware references are allowed. The names in `ingress.yaml` are placeholders. Mason must review the Authentik forward-auth route and header behavior before this draft leaves review.
- Confirm beekeeper's namespace, labels, resource limits, rollout settings, and secret delivery conventions. CNPG should generate `homedashboard-db-app` with a `uri` key for the app database; verify that against the installed operator.
- The Deployment sets `MIGRATE_ON_START=true`, following `deploy/compose.yml`. Confirm whether beekeeper wants migrations in the app startup or a separate controlled step before rollout.

## Needed from Colton

- Access or examples of beekeeper's staging conventions, including image registry and TLS handling.
- Approved storage size, storage class, backup target, retention, and credential delivery method.
- The Authentik Middleware identity and Mason's forward-auth review.

The app uses the CNPG-generated connection URI through a Secret reference. No credential value is stored here. The app image runs as uid 65532, as in the distroless Dockerfile. `PUBLIC_URL` and secure cookies assume HTTPS at the stated staging address.
