# Proposal

## Why

A read-only volume in `~/.asylum/config.yaml` is a sensible way to give every project read access to a repository, e.g. `~/Tools/asylum:ro`. But when that repository is opened as the project itself, the global `:ro` entry overrides the project-directory mount, and the agent can't write to its own project. Every user volume gets the "config" priority, which beats the core project mount. If the project's own `.asylum` mounts the same path read-write instead, startup aborts with a "conflicting docker args" error, because both entries get the same priority. In both cases, the setting that is closer to the project should win.

## What Changes

- The project directory counts as a project-level mount. A volume from the global config that targets the project directory's container path is dropped, so the project is mounted read-write as usual.
- A volume from a more specific layer (`.asylum`, then `.asylum.local`, then CLI `-v`) replaces every volume from an earlier layer that mounts the same container path, instead of conflicting with it.
- Within a single layer, two volumes at the same container path with different values still abort with the conflict error, as they do today.
- Volumes at different container paths are unaffected, including a read-only parent with a read-write project nested inside it, which already works because Docker mounts the deeper path on top.
- An explicit project-level volume at the project directory (e.g. `.asylum.local` mounting the project read-only) still overrides the implicit project mount, as it does today.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `config-loading`: volumes are no longer purely concatenated across layers. A later layer's volume replaces earlier layers' volumes at the same container path, and the project directory shadows global volumes at that path.
- `container-assembly`: the "user volume overrides core mount" rule no longer applies to a global volume at the project directory, so the project mount stays read-write.

## Impact

- `internal/config/config.go`: `Load` removes shadowed volumes between layers. A small helper compares container paths using `ParseVolume`.
- `internal/config/config_test.go`: layer precedence tests for volumes.
- `internal/container`: no code change. It receives the already-resolved volume list. `container_test.go` gets an end-to-end test from config files through `RunArgs`.
- Container drift detection: the config hash changes only for configs where a volume is now dropped, so asylum prints its "config changed … restart with --rebuild to apply" warning for a container that is already running. The corrected mounts apply once that container is recreated.
- Docs: the merge rules table in `docs/configuration/index.md`, the custom volumes section in `docs/concepts/mounts.md`, and the merge rules in `assets/asylum-reference.md` (the in-container reference).
- `CHANGELOG.md`: a **Fixed** entry for the read-only project, and a **Changed** entry for the conflict that is now a replacement.
