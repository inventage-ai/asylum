# Design

## Context

`config.Load` merges global, project and local layers with `Merge`, then appends CLI `-v` flags in `applyFlags`. Volumes from all four sources are concatenated into one `[]string`, so the layer each entry came from is lost. `container.RunArgs` turns every entry into a `RunArg` with source `user config (volumes)` and `PriorityConfig` (2). The pipeline deduplicates by container path:

- Config volume vs. the core project mount (`PriorityCore`, 0): the config volume wins. This is the reported bug when it comes from the global layer.
- Config volume vs. config volume with a different value: equal priority, so `ResolveArgs` aborts with "conflicting docker args".

Docker mounts nested destinations on top of their parents (verified: `-v a:/x:ro -v a/b:/x/b` leaves `/x/b` writable), so only exact same-path collisions need handling.

## Goals / Non-Goals

**Goals:**
- Resolve volume precedence by layer, using one rule for both the project directory and explicit volumes.
- Keep same-layer duplicates as an error, since they are a mistake within one file.

**Non-Goals:**
- Ports have the same cross-layer conflict (global `3000` vs. project `3000:3000`). That fix is left for a separate change.
- Git worktree mounts (the main repo's `.git` and the worktree gitdir) are not treated as project-level. A global volume at exactly those paths is an unlikely edge case.
- Symlinked paths aren't resolved. Paths are compared as written, after tilde expansion and `filepath.Clean`.
- No new log output when a volume is dropped.

## Decisions

### Resolve in `config.Load`, not in the RunArg pipeline

`Load` is the only place that still knows which layer a volume came from, and it knows the project directory. Before merging each layer, it removes earlier volumes that the incoming layer shadows. One helper does this:

```go
// withoutShadowed returns base minus the volumes whose container path one of overlay's volumes also mounts.
func withoutShadowed(base, overlay []string, home string) []string
```

It is called in three places in `Load`:
1. After the global layer: `withoutShadowed(cfg.Volumes, []string{projectDir}, home)`. The project directory parses as a shorthand volume at its own path, so it acts as an implicit project-layer volume.
2. Before merging each project layer (`.asylum`, `.asylum.local`): `withoutShadowed(cfg.Volumes, loaded.Volumes, home)`.
3. Before `applyFlags`: `withoutShadowed(cfg.Volumes, flags.Volumes, home)`.

Entries that `ParseVolume` rejects are never dropped and never shadow anything. `configVolumeArgs` still reports them.

**Alternative considered:** carry the layer on each volume into `container` and give each layer its own `RunArg` priority, with the project mount slotted between global and project config. That would show the override in `--debug`, but it needs a layer-tagged volume type through `Config`, `ConfigHash` and `container`, plus a priority scheme that applies only to `-v`. It is a lot more code for a diagnostic.

**Alternative considered:** raise the project mount's priority above `PriorityConfig`. That is less code, but `.asylum.local` could then no longer mount the project read-only, and global-vs-project volume conflicts would still abort.

### Compare container paths after `filepath.Clean`

`ParseVolume` cleans tilde paths (via `filepath.Join`) but leaves absolute paths as written, and `projectDir` comes from `filepath.Abs`. Cleaning both sides makes `/home/user/repo/` and `~/repo` match the project directory. The pipeline's own dedup key isn't changed.

### `Merge` stays home-agnostic

`Merge` keeps concatenating, and shadowing happens around it in `Load`. Container paths can contain `~`, so parsing them needs the home directory. Threading `home` into the exported `Merge` would change its signature for one field.

## Risks / Trade-offs

- [A dropped volume doesn't appear in `--debug`'s Overrides section] → The behavior is documented in the merge rules table and the mounts page. `--debug` still shows the winning mount.
- [A committed `.asylum` can now turn a global `:ro` mount into a read-write one, where it previously aborted] → This adds no real exposure. `.asylum` can already mount any host path read-write at any container path, so the global `:ro` was never a guard against it.
- [The config hash changes for affected setups] → This is intended. A running container keeps its old mounts, and asylum warns about the config drift until the container is recreated (after the last session exits, or with `--rebuild`). Setups without shadowed volumes keep their hash.

## Migration Plan

None. Configs that aborted with a conflict now start. Configs where a global `:ro` shadowed the project mount it read-write once the container is recreated. A container that is already running keeps the read-only mount until then.
