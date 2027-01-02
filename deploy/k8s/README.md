# Kubernetes manifests

Reference manifests for one household's cluster, built with kustomize.

- `base/`: the namespace, a ConfigMap, a CloudNativePG database, the Deployment and Service, two NetworkPolicies and a Traefik IngressRoute. Every host, namespace, storage class and digest in it is a placeholder.
- `overlays/example/`: what a cluster supplies. Reference only: nothing here is deployed from this repository. Copy it and replace each value. The namespace is set once, in its `kustomization.yaml`. The storage class is required: the base names none that exists.
- `overlays/example/reach.yaml`: what the app may reach. The base lets it reach only its database and DNS; every other service, in the cluster, at home or on the internet, is an entry here. A service in the cluster is named by its namespace, its pod labels and its pod port, never the Service port. Home Assistant needs no entry: its integration connects in.
- `examples/`: files an owner applies by hand, not part of the overlay. `allow-from-homedashboard.yaml` is the other side of a reach entry, added in the service's own namespace. `database-egress.yaml` and, with Cilium, `database-egress-cilium.yaml` are for a namespace that denies outgoing traffic: the database pods then need DNS and the Kubernetes API.

`make k8s-check` builds both, reads the files in `examples/`, and checks every object against the Kubernetes schema and the CloudNativePG, Traefik and Cilium CRD schemas, which are in `deploy/k8s/schemas` (the check never downloads; `schemas/README.md` says how to refresh them). It is part of `make check`.

The database address in the Deployment is the CloudNativePG read-write service, a direct connection. Keep it that way: a transaction-mode pooler between the app and Postgres breaks the locks and the listening connection the server holds, which more than one copy of it depends on.

The repository README, section "Kubernetes", says what these are and are not: a starting point, not a supported path. The supported deploy, with its secrets, seal key and first boot, is under "Deploying" there.

## More than one copy

`DATABASE_URL` must reach Postgres directly, or through a pooler in session mode: never a pooler in transaction mode (with CloudNativePG, the `-rw` service, not the pooler's). The copy that runs the timer jobs holds a session advisory lock, and every copy listens for the others' changes with LISTEN; a transaction-mode pooler keeps neither per client. The timer jobs run on one copy at a time and the OAuth refresh runs under a row lock in Postgres, so those are safe across copies, and a change on one copy reaches the screens open on another over the event bus. The setup code and its guess counts are in Postgres, so any copy redeems the code the leader prints; read the log of the copy that leads (a copy that starts leading prints a fresh code). Behind an ingress every guess may share one address, so the cap of 20 wrong codes on the code is the limit that matters. How many copies run is the owner's choice: keep `replicas: 1` until they say.
