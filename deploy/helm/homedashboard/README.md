# homedashboard Helm chart

The dashboard, its database in a CloudNativePG cluster, a Service, an ingress and two network policies. The same objects as `deploy/k8s`, set from one settings file.

## What you need

- Kubernetes 1.30 or later, `kubectl` and Helm 3.
- CloudNativePG 1.30.3 or later, installed before the chart. The chart does not install it. Check: `kubectl -n cnpg-system rollout status deploy/cnpg-controller-manager`.
- An ingress controller.
- A storage class made for a database (`kubectl get storageclass`), not network file storage.
- A namespace holding the pods to the restricted standard, and the secrets, made before the install. The chart never makes a secret:

```
kubectl create namespace homedashboard
kubectl label namespace homedashboard pod-security.kubernetes.io/enforce=restricted
kubectl -n homedashboard create secret generic homedashboard-integrations --from-literal=INTEGRATIONS_SEAL_KEY="$(openssl rand -base64 32)"
kubectl -n homedashboard create secret tls homedashboard-tls --cert=cert.pem --key=key.pem
```

Save the seal key in a password manager (`kubectl -n homedashboard get secret homedashboard-integrations -o jsonpath='{.data.INTEGRATIONS_SEAL_KEY}' | base64 -d`). It cannot be made again. With GitOps, an encrypted secret (Sealed Secrets, SOPS) takes the place of the plain command.

## Install

```
helm install homedashboard deploy/helm/homedashboard -n homedashboard -f my-values.yaml
```

`examples/values-example.yaml` is a settings file to copy. A missing required value fails the render with a message that names it.

## Values

| Value | Default | What it is |
|---|---|---|
| `name` | `homedashboard` | Every object's name: the app `<name>`, the database `<name>-db`, the pod label `app: <name>`. The namespace is `helm -n`. |
| `image.tag`, `image.digest` | required | A release's tag and digest together, from the release notes. |
| `publicUrl` | required | The https address people type. The ingress host comes from it. |
| `trustedProxies` | `[]` | `AUTH_TRUSTED_PROXIES`: the ingress controller pods' network. Without it every screen looks like one address to the wrong-code limits. |
| `secrets.integrations` | required | The Secret with `INTEGRATIONS_SEAL_KEY`. |
| `secrets.sso`, `sso.enabled` | `""`, `false` | The Secret with `AUTH_SSO_PROXY_SECRET`; SSO also needs `trustedProxies`. |
| `extraConfig` | the PIN timeouts | More app settings, added to the ConfigMap. Never a secret. A setting the chart sets itself is refused. |
| `ingress.kind` | `Ingress` | `Ingress`, or `IngressRoute` for Traefik's own kind. `ingress.enabled: false` for none. |
| `ingress.className` | `""` | `ingressClassName`. Empty: the cluster default. |
| `ingress.tlsSecret` | `""` | A TLS Secret. Empty: the controller's default certificate. |
| `ingress.ingressRoute.entryPoints`, `.certResolver` | `[websecure]`, `""` | For `IngressRoute` only. |
| `postgres.image` | 19.0-standard-trixie by digest | The Postgres image. |
| `postgres.storage.className` | required | The database's storage class. |
| `postgres.storage.size` | `10Gi` | The database's volume. |
| `networkPolicy.enabled` | `true` | The app's and the database's network policies. |
| `networkPolicy.ingressNamespace` | required when on | The ingress controller's namespace. `ingressPodLabels` narrows it to its pods. |
| `networkPolicy.operatorNamespace` | `cnpg-system` | The CloudNativePG operator's namespace. |
| `networkPolicy.internetHttps` | `true` | Port 443 to the internet, private ranges excepted. Off: YNAB, Google sign-in and phone push stop working. |
| `networkPolicy.allow.inCluster` | `[]` | A service in the cluster: `namespace`, `podLabels` and the pod `port`. |
| `networkPolicy.allow.addresses` | `[]` | An address at home: `cidr` and `port`. |
| `backup.enabled` | `false` | A nightly `pg_dump` CronJob. It reads the dump back before keeping it, takes the password from the environment, never its arguments, and reaches only DNS and the database. |
| `backup.existingClaim` | required when on | A claim you made, on other storage than the database. |
| `backup.schedule`, `backup.keepDays` | `0 3 * * *`, `14` | When it runs, and how many days of dumps stay. |

An `inCluster` entry names the pod port, never the Service port: a rule on the Service port silently fails when the two differ (Service port 80, pod port 9000). The service's own namespace must let the app in too, from this namespace and pod label `app: homedashboard`, on that port. Home Assistant needs no entry: it connects in.

## Upgrade

Change the values and run `helm upgrade homedashboard deploy/helm/homedashboard -n homedashboard -f my-values.yaml`. A new release is a new `image.tag` and `image.digest`. The app migrates the database before it starts.

A changed Secret does not restart the pod, since the chart never holds secret values. Restart it after changing one: `kubectl -n homedashboard rollout restart deploy/homedashboard`.

## Uninstall

`helm uninstall homedashboard -n homedashboard` keeps the database cluster, its volumes, its `homedashboard-db-app` Secret and its network policy (the `helm.sh/resource-policy: keep` annotation). A later `helm install` with the same release name and namespace takes them back. Turning `networkPolicy.enabled` off leaves the database's policy in place: delete it by hand.

To really remove the database, and every row in it, then its network policy last:

```
kubectl -n homedashboard delete cluster.postgresql.cnpg.io homedashboard-db
kubectl -n homedashboard get pods,pvc
kubectl -n homedashboard delete networkpolicy homedashboard-db
```

Delete the policy only when the database's pods are gone.

Deleting the namespace deletes the database and the backup claim too.

Deleting the cluster deletes its volumes. Whether the data on disk goes too is the storage class's reclaim policy.
