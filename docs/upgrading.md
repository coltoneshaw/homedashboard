# Upgrading

What to do, beyond bumping the image, when moving from one release to the next. Read the sections between your version and the new one before you merge the bump in the cluster repo.

## Rules

- A release that needs a manual step has a section here, headed by its version (`## 0.2.0`). A release with no section needs nothing: bump the image.
- A pull request that needs such a step says `Upgrade step:` in its body and adds the section in the same change. The release notes link this file.
- A section says what to do, in order, and says whether the release migrates the database and whether that migration can go down.
- Steps are things like a new secret key, a new config value, a migration that cannot go down, or a manifest change to copy from `deploy/k8s` at the release's tag into the cluster repo.
- Rolling back is a revert of the bump. If the release migrated, run the newer image's `homedashboard-migrate down` to the older version first, or restore the database.
- Sections are never rewritten after a release ships. A correction is a new line under the same version.

## 0.1.0

First install. No upgrade steps. See README, "Deploying on Kubernetes".
