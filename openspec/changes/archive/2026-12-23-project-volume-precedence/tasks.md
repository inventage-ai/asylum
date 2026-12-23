# Tasks

## 1. Volume layer precedence in config loading

- [x] 1.1 Add `withoutShadowed(base, overlay []string, home string) []string` to `internal/config/config.go`. It compares `filepath.Clean`ed container paths from `ParseVolume` and never drops or shadows unparsable entries. Verify with a table-driven test covering an exact match, a tilde vs. absolute path, a trailing slash, a nested path (kept), unparsable entries on either side (kept / ignored), and an empty overlay.
- [x] 1.2 In `Load`, after merging the global layer, drop global volumes at the project directory (`withoutShadowed(cfg.Volumes, []string{projectDir}, home)`). Verify with a `Load` test where global `~/repo:ro` and project dir `~/repo` leave no volume at that path, and a second test where another project keeps `~/repo:ro`.
- [x] 1.3 In `Load`, call `withoutShadowed` before merging each of `.asylum` and `.asylum.local`, and before `applyFlags` with `flags.Volumes`. Verify with `Load` tests: global `/data:ro` + project `/data` → `["/data"]`; project `/src:/data` + local `/other:/data:ro` → local only; config `/data` + CLI `-v /data:ro` → CLI only; `.asylum.local` `<projectDir>:ro` is kept; CLI `-v <projectDir>:ro` is kept; global `/data:ro` + project `/data/sub` keeps both; a same-layer duplicate keeps both entries.
- [x] 1.4 Run `go test ./internal/config/ ./internal/container/` and `go vet ./...` and confirm they pass.

## 2. Documentation and changelog

- [x] 2.1 Update the merge rules table in `docs/configuration/index.md`: volumes concatenate, but a later layer's volume replaces earlier ones at the same container path, and the project directory overrides a global volume at its path. Verify the table renders as a valid Markdown table.
- [x] 2.2 Add a short note under "Custom Volumes" in `docs/concepts/mounts.md` that a global read-only mount of a repository does not apply when that repository is the open project. Include the `~/repo:ro` example. Verify by reading the rendered section.
- [x] 2.3 Add two entries under **Unreleased** in `CHANGELOG.md`. Under **Fixed**: a global read-only volume no longer makes the project read-only when that path is opened as the project. Under **Changed**: a volume in `.asylum`, `.asylum.local` or `-v` replaces an earlier layer's volume at the same container path instead of aborting with a conflict. Verify that each entry is a single line in its existing list.
- [x] 2.4 Update the volume merge rule in `assets/asylum-reference.md`, the reference agents read inside the container, to match the table from 2.1. Verify that the Merge Rules list no longer says volumes are only concatenated.

## 3. Integration check

- [x] 3.1 Verify the config-to-container path end to end with `TestRunArgsProjectBeatsGlobalVolumes` in `internal/container/container_test.go`. It writes a global config with `~/repo:ro` and `/data:ro` and a project `.asylum` with `/data` in a temp `HOME`, then runs `config.Load` and `RunArgs`. The resolved args (what `--debug` prints) must contain the project mount `-v <dir>:<dir>:z` from `core` and `-v /data:/data` from `user config (volumes)`. The test fails without the fix, aborting with the conflict error. A second case adds `.asylum.local` with `~/repo:ro` and expects `-v <dir>:<dir>:ro` from `user config (volumes)`, so a deliberate read-only project mount still wins. (A manual `--debug` run was replaced because the debug table only prints after the first-run wizard and a full base image build in the scratch `HOME`.)

## Workflow follow-up

- Archive the change with `/opsx:archive` after review.
