# Kubernetes manifests

Reference manifests for one household's cluster, built with kustomize.

- `base/`: the namespace, a ConfigMap, a CloudNativePG database, the Deployment and Service, two NetworkPolicies and a Traefik IngressRoute. Every host, namespace, storage class and digest in it is a placeholder.
- `overlays/example/`: what a cluster supplies. Reference only: nothing here is deployed from this repository. Copy it and replace each value.

`make k8s-check` builds both and checks every object against the Kubernetes schema and the CloudNativePG and Traefik CRD schemas, which are in `deploy/k8s/schemas` (the check never downloads; `schemas/README.md` says how to refresh them). It is part of `make check`.

The repository README, section "Kubernetes", says what these are and are not: a starting point, not a supported path. The supported deploy, with its secrets, seal key and first boot, is under "Deploying" there.

## More than one copy

`DATABASE_URL` must reach Postgres directly, or through a pooler in session mode: never a pooler in transaction mode (with CloudNativePG, the `-rw` service, not the pooler's). The copy that runs the timer jobs holds a session advisory lock, which a transaction-mode pooler does not keep per client. The timer jobs run on one copy at a time and the OAuth refresh runs under a row lock in Postgres, so those are safe across copies. What still stands in the way of several copies, each in its own slice of issue 266: the event bus (a change on one copy does not reach the screens open on another), the setup code (each copy prints its own, and guesses are counted per copy) and the PIN gate (each copy lets through its own guesses in flight). The manifests stay at one replica until they land. Keep `replicas: 1`.
