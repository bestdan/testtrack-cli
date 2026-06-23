# Upgrading testtrack-cli

## 1.x to 2.0.0

2.0.0 changes the on-disk schema format (`testtrack/schema.{yml,json}`).

### What changed

The schema's applied-migration high-water mark used to be a single scalar
field:

```yaml
serializer_version: 1
schema_version: "20200115000000"
```

Every new migration rewrote that one line, so any two branches that added
migrations conflicted on it. 2.0.0 replaces the scalar with a list of every
applied migration version (`serializer_version` bumps to `2`):

```yaml
serializer_version: 2
schema_versions:
- "20200601000000"
- "20200115000000"
```

The list is ordered by a hash of each version (not chronologically), so
concurrently added migrations scatter through the file instead of clustering
on one line. The ordering is otherwise meaningless — don't rely on it.

### This is a breaking format change

A 2.0.0 CLI **refuses to read** an old (`serializer_version: 1`) schema file —
`create`, `sync`, `migrate`, and `schema load` will error and tell you to
regenerate. This is deliberate: the old scalar can't be losslessly converted in
place, so the CLI makes you rebuild from the migrations on disk rather than
silently dropping your migration history.

Conversely, a pre-2.0.0 CLI does **not** understand `schema_versions`. If it
reads a v2 schema it ignores the field, and the next time it regenerates the
schema it rewrites the file back to the v1 format. So the whole team — and every
CI/build environment — has to be on 2.0.0 before you commit a v2 schema, or the
format will flip-flop between commits.

### How to upgrade

1. **Get everyone onto 2.0.0 first.** Bump the CLI everywhere it runs: each
   developer's install (e.g. `brew upgrade testtrack-cli`) **and** every
   CI/build image that downloads the `testtrack` binary. Pin those CI downloads
   to `v2.0.0`. The build pipeline is the easy one to forget.

2. **Regenerate and commit the schema, once.** In your app root:

   ```sh
   testtrack schema generate
   ```

   This rebuilds `testtrack/schema.{yml,json}` from the migration files in
   `testtrack/migrate`, producing the v2 format with every version recorded.
   Commit the result. Expect a large one-time diff — the format conversion plus
   the hash ordering touches the whole file.

3. **Done.** Subsequent `create`/`migrate`/`load` work as before, and new
   migrations no longer collide on the version line.

### Notes

- `schema generate` is the only command that can read a v1 file (it doesn't read
  the old schema — it rebuilds from migrations), so it's always the recovery
  path if you hit the "older schema format" error.
- No server-side change is required. The TestTrack server tracks applied
  migrations itself; `schema_version`/`schema_versions` is a CLI-only artifact.
