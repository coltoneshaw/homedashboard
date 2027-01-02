# Schemas for `make k8s-check`

`make k8s-check` checks the manifests against the JSON schemas in this folder and never goes to the network: its `kubeconform` is given only these two locations (no `default`, which is a download), and a kind with no schema here fails with "could not find schema". A test in `internal/buildtest` fails if the recipe ever names a remote location.

| Folder | What | Source | License |
|---|---|---|---|
| `kubernetes/v1.35.0-standalone-strict/` | Deployment, NetworkPolicy, ConfigMap, Namespace, Service | github.com/yannh/kubernetes-json-schema at the commit `K8S_SCHEMA_COMMIT` in the Makefile | Apache 2.0 (`licenses/kubernetes-json-schema.LICENSE-APACHE-2.0.txt`) |
| `crds/` | CloudNativePG `Cluster`, Traefik `IngressRoute`, Cilium `CiliumNetworkPolicy` | github.com/datreeio/CRDs-catalog at `CRDS_CATALOG_COMMIT` | MIT (`licenses/CRDs-catalog.LICENSE-MIT.txt`) |

About 1.3 MB in all, nearly all of it the Deployment (0.7 MB) and the Cluster CRD (0.4 MB).

## Refreshing

After a change of `K8S_VERSION`, either pinned commit, or a new kind in `deploy/k8s`:

1. Edit the pins and, for a new kind, `K8S_SCHEMA_KINDS` or `K8S_SCHEMA_CRDS` in the Makefile (file names are `<kind>-<group>-<version>` for Kubernetes, with the group left out for the core group, and `<group>/<kind>_<version>` for a CRD, in lower case).
2. `make k8s-schemas-refresh` (the one place that downloads), then `make k8s-check`.
3. Commit the changed files.
