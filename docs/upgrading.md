# Upgrading

What to do, beyond a new image, when moving from one release to the next. Read the sections between your version and the new one before you change `IMAGE`. README "Deploying" has the steps for the upgrade itself and for rolling back.

## Rules

- A release that needs a manual step has a section here, headed by its version (`## 0.2.0`). A release with no section needs nothing: set the new image and start it.
- A pull request that needs such a step says `Upgrade step:` in its body and adds the section in the same change. The release notes link this file.
- A section says what to do, in order, and says whether the release migrates the database and whether that migration can go down.
- Steps are things like a new secret key, a new config value, a migration that cannot go down, or a change to `deploy/compose.yml` to copy from the release's tag.
- Rolling back is setting the older image when the release did not migrate. If it did, `docs/ship.md` section 5 has the two paths (restore the backup from before the upgrade, or `down-to N` with the newer image), rehearsed on a scratch copy. The server refuses to start on a schema newer than its image, by name.
- Sections are never rewritten after a release ships. A correction is a new line under the same version.

## 0.1.0

First install. No upgrade steps. See README, "Deploying".
