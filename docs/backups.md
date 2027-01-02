# Backups

A nightly dump, kept on storage that is not the database's own, a copy off the machine, and a restore into a second database that proves the app opens it with the saved seal key. Compose and Kubernetes each have their own half. Every step is a plain command; there is no backup or restore script.

> **Proven by a run:** the dump, the copy off the machine and the restore with `seal check`, on both paths, and the Kubernetes schedule firing by itself. **Not yet:** cron firing the Compose lines by itself, and dumps on network storage.

Two things make a restore whole, and they are kept apart:

- **The dump.** It holds every table, the sealed keys among them.
- **The seal key**, `INTEGRATIONS_SEAL_KEY`. It is not in the dump. Without it every connection is made again and every typed key typed again (README, "Backups"). Keep it in a password manager, never next to the dumps: together they give every sealed key to whoever holds both.

A dump holds the family's data and the records of enrolled screens. Treat every copy as private as the database, and remove the copies you no longer need.

`homedashboard seal check` is the proof at the end of both halves. Pointed at the restored copy with the saved key, it prints one line per sealed table (`integration_secrets: 2 opened, 0 failed`) and exits non-zero when the key is missing or any row does not open. It makes no outside call, writes nothing and starts no server. It never prints a value or the key. An image from before the command does not have it: use one whose release notes list it.

## Kubernetes

The example overlay adds the component `deploy/k8s/backup`. It is a CronJob that runs `pg_dump` every night at 03:30 UTC. The dump goes to its own volume, `homedashboard-backup`. The job reads the file back and then removes dumps older than 14 days. The command is in `deploy/k8s/backup/backup.yaml`, in view. Two NetworkPolicies let that pod reach the database on 5432 and DNS, and nothing else.

In your own overlay:

```yaml
components:
  - ../../backup
```

and set the volume's storage class, the line marked `BACKUP STORAGE` in `backup.yaml` (the example overlay patches it). Pick a class whose disks are not the database's: `kubectl get storageclass` lists yours. To send the dumps to a bucket instead, replace the volume with your bucket's CSI volume, or copy each dump off the cluster as in step 3.

These steps use the namespace `homedashboard`. If yours is different, change `-n homedashboard` to your namespace (`kubectl get ns`).

### 1. Save the seal key

Once, right after the install, and again if it is ever changed. This writes the key to a file only you can read, with no newline. Put the file's contents in your password manager, then delete the file.

```bash
umask 077
kubectl -n homedashboard get secret homedashboard-integrations -o jsonpath='{.data.INTEGRATIONS_SEAL_KEY}' | base64 -d > seal.key
```

### 2. Run a dump now, and see the file

The CronJob runs at night. This runs the same job now:

```bash
kubectl -n homedashboard create job --from=cronjob/homedashboard-backup homedashboard-backup-now
kubectl -n homedashboard wait --for=condition=complete job/homedashboard-backup-now --timeout=10m
kubectl -n homedashboard logs job/homedashboard-backup-now      # ls -l of the new dump
kubectl -n homedashboard delete job homedashboard-backup-now
```

The log ends with `ls -l` of the file, `homedashboard-<date>T<time>.dump`, on the backup volume. Its mode is `-rw-------`: only the database user reads it. Its name is what step 3 copies.

### 3. Copy the dump off the cluster

The backup volume is in the cluster too. A pod that mounts it, runs nothing and reaches nothing, then `kubectl cp`:

```bash
kubectl -n homedashboard apply -f - <<'EOF'
apiVersion: v1
kind: Pod
metadata:
  name: homedashboard-backup-reader
spec:
  automountServiceAccountToken: false
  securityContext:
    runAsNonRoot: true
    runAsUser: 26
    runAsGroup: 26
    fsGroup: 26
    seccompProfile:
      type: RuntimeDefault
  containers:
    - name: reader
      image: ghcr.io/cloudnative-pg/postgresql:19.0-standard-trixie@sha256:d4d779d419b39affea1877ef054e387c2738eef11e22d87ef8f0658b9fa48cf0
      command: [sleep, "3600"]
      securityContext:
        allowPrivilegeEscalation: false
        readOnlyRootFilesystem: true
        capabilities:
          drop: [ALL]
      volumeMounts:
        - name: backup
          mountPath: /backup
          readOnly: true
  volumes:
    - name: backup
      persistentVolumeClaim:
        claimName: homedashboard-backup
EOF
kubectl -n homedashboard wait --for=condition=Ready pod/homedashboard-backup-reader --timeout=5m
kubectl -n homedashboard exec homedashboard-backup-reader -- ls -l /backup
DUMP=homedashboard-2027-01-01T0330.dump      # the name from the listing
umask 077
kubectl -n homedashboard cp homedashboard-backup-reader:/backup/$DUMP ./$DUMP
ls -l ./$DUMP                                # -rw-------
kubectl -n homedashboard delete pod homedashboard-backup-reader
```

The image is the database's own, the `imageName` in `deploy/k8s/base/postgres.yaml`: keep the two equal. The pod has no label the NetworkPolicies name, so it reaches nothing. Move the file to a machine or a disk that is not the cluster.

### 4. Restore into a second database

A namespace of its own, with a CloudNativePG cluster of its own, so nothing here can reach the household's database. Run from a checkout of the release you run:

```bash
kubectl create namespace homedashboard-restore
kubectl label namespace homedashboard-restore pod-security.kubernetes.io/enforce=restricted
PGIMAGE=$(awk '/imageName:/ {print $2}' deploy/k8s/base/postgres.yaml)
kubectl -n homedashboard-restore apply -f - <<EOF
apiVersion: postgresql.cnpg.io/v1
kind: Cluster
metadata:
  name: homedashboard-restore
spec:
  instances: 1
  imageName: $PGIMAGE
  bootstrap:
    initdb:
      database: homedashboard
      owner: homedashboard
  storage:
    size: 20Gi
EOF
kubectl -n homedashboard-restore wait --for=condition=Ready cluster/homedashboard-restore --timeout=10m
kubectl -n homedashboard-restore exec -i homedashboard-restore-1 -c postgres -- pg_restore -d homedashboard --no-owner --role=homedashboard --exit-on-error < ./$DUMP
kubectl -n homedashboard-restore exec homedashboard-restore-1 -c postgres -- psql -d homedashboard -tAc 'select count(*) from people'
```

The last line prints how many people the copy holds. The cluster takes the default storage class; add `storageClass:` under `storage` to pick another. Nothing of the household's namespace is read or changed.

### 5. Prove the app opens it with the saved key

The seal key goes into a Secret in the restore namespace, then a Job runs `homedashboard seal check` with the app's own image against the copy:

```bash
kubectl -n homedashboard-restore create secret generic homedashboard-seal --from-file=INTEGRATIONS_SEAL_KEY=seal.key
APPIMAGE=$(kubectl -n homedashboard get deploy homedashboard -o jsonpath='{.spec.template.spec.containers[?(@.name=="app")].image}')
kubectl -n homedashboard-restore apply -f - <<EOF
apiVersion: batch/v1
kind: Job
metadata:
  name: seal-check
spec:
  backoffLimit: 0
  template:
    spec:
      restartPolicy: Never
      automountServiceAccountToken: false
      enableServiceLinks: false
      securityContext:
        runAsNonRoot: true
        runAsUser: 65532
        runAsGroup: 65532
        seccompProfile:
          type: RuntimeDefault
      containers:
        - name: check
          image: $APPIMAGE
          args: [seal, check]
          env:
            - name: DATABASE_URL
              valueFrom:
                secretKeyRef:
                  name: homedashboard-restore-app
                  key: uri
            - name: INTEGRATIONS_SEAL_KEY
              valueFrom:
                secretKeyRef:
                  name: homedashboard-seal
                  key: INTEGRATIONS_SEAL_KEY
          securityContext:
            allowPrivilegeEscalation: false
            readOnlyRootFilesystem: true
            capabilities:
              drop: [ALL]
EOF
kubectl -n homedashboard-restore wait --for=condition=complete job/seal-check --timeout=5m
kubectl -n homedashboard-restore logs job/seal-check
```

Every line must say `0 failed`. If the wait times out, the log says how many rows did not open: the key in `seal.key` is not the one the dump was sealed with. `homedashboard-restore-app` is the Secret CloudNativePG made for the copy.

### 6. Clean up

```bash
kubectl delete namespace homedashboard-restore
rm seal.key
```

Keep the dump you copied off, or delete it when you have a newer one.

## Compose

README, "Backups", has the dump. Here it runs every night, then leaves the machine.

### 1. Save the seal key

It is the `INTEGRATIONS_SEAL_KEY` line of `app.env` in the household's folder. Put it in your password manager.

### 2. Schedule the dump

A folder for the dumps, on a disk that is not the one Docker keeps `pgdata` on if you have one, then three lines in your crontab (`crontab -e`). Cron needs `%` written as `\%`.

```bash
mkdir -p ~/homedashboard-backups && chmod 700 ~/homedashboard-backups
```

```cron
30 3 * * * umask 077 && cd /path/to/household/folder && f=$HOME/homedashboard-backups/homedashboard-$(date +\%F) && docker compose exec -T db pg_dump -U homedashboard -d homedashboard -Fc > $f.part && docker compose exec -T db pg_restore --list < $f.part > /dev/null && mv $f.part $f.dump
0 4 * * * find $HOME/homedashboard-backups -name 'homedashboard-*.dump' -mtime +14 -delete
15 4 * * * rsync -a $HOME/homedashboard-backups/ backup-host:homedashboard-backups/
```

- `/path/to/household/folder` is the folder that holds the household's `compose.yml` and `app.env`.
- `backup-host:homedashboard-backups/` is another machine you can reach with SSH without a password (`ssh backup-host true` must work). For a USB disk or a network share, write its mounted path there instead.
- The user whose crontab this is must be able to run `docker compose` (in the `docker` group).

`umask 077` makes each dump `-rw-------`, and `rsync -a` keeps that mode on the other machine.

The next morning, `ls -l ~/homedashboard-backups` shows the night's dump as `-rw-------`, and the same on the other machine.

### 3. Restore into a second database, and prove the key opens it

Use `docs/ship.md` section 5, steps 2 and 3: a scratch folder of its own, its own database, the dump restored into it. One change: after step 2, open the scratch `app.env` in an editor and replace the new key with the **saved** one, so the key is not typed on a command line or kept in the shell's history.

Do not start the scratch app with the saved key: with it, the copy's connections would work, and a running app reads them on its timers. Run only the check, in `~/scratch-rehearsal`, with the image the household runs (the `IMAGE` line of the household's `.env`):

```bash
IMAGE=ghcr.io/coltoneshaw/homedashboard:v0.2.0@sha256:... docker compose run --rm --no-deps app seal check
```

Every line must say `0 failed`, and the command exits 0. Then, in the same folder, remove the scratch copy:

```bash
docker compose down -v
```
