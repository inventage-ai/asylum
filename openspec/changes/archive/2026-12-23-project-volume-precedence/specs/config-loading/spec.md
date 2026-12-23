# Spec Delta

## MODIFIED Requirements

### Requirement: List merge semantics
List config values (ports, volumes) SHALL be concatenated across layers. For volumes, this is subject to volume layer precedence: a volume from a later layer replaces every earlier-layer volume that mounts the same container path.

#### Scenario: Ports concatenation
- **WHEN** global config has `ports: ["3000"]` and project config has `ports: ["8080"]`
- **THEN** the merged result has `ports: ["3000", "8080"]`

#### Scenario: Volumes at different paths concatenate
- **WHEN** global config has `volumes: ["/a"]` and project config has `volumes: ["/b"]`
- **THEN** the merged result has `volumes: ["/a", "/b"]`

### Requirement: CLI flag overlay
CLI scalar flags SHALL override all config layers. CLI list flags SHALL be appended to merged config values, except that a CLI volume replaces config volumes at the same container path (see volume layer precedence).

#### Scenario: Agent flag overrides config
- **WHEN** config sets `agent: claude` and CLI flag sets `-a codex`
- **THEN** the final agent is `codex`

#### Scenario: Kits flag overrides config
- **WHEN** config has `kits: {java: {}, python: {}}` and CLI passes `--kits java`
- **THEN** the final kits map contains only java

## ADDED Requirements

### Requirement: Volume layer precedence
When a volume in a later layer mounts the same container path as volumes from earlier layers, the earlier volumes SHALL be dropped. The layer order is global, project, local, then CLI `-v` flags. Container paths SHALL be compared after tilde expansion and path cleaning. Volumes at different container paths SHALL be kept. This includes a path nested inside another volume's path.

#### Scenario: Project layer replaces global volume
- **WHEN** global config has `volumes: ["/data:ro"]` and project config has `volumes: ["/data"]`
- **THEN** the merged result has `volumes: ["/data"]`

#### Scenario: Local layer replaces project volume
- **WHEN** project config has `volumes: ["/src:/data"]` and local config has `volumes: ["/other:/data:ro"]`
- **THEN** the merged result has `volumes: ["/other:/data:ro"]`

#### Scenario: CLI volume replaces config volume
- **WHEN** global config has `volumes: ["/data"]` and the CLI passes `-v /data:ro`
- **THEN** the final volumes are `["/data:ro"]`

#### Scenario: Paths compared after tilde expansion
- **WHEN** home is `/home/user`, global config has `volumes: ["~/data:ro"]` and project config has `volumes: ["/home/user/data/"]`
- **THEN** the merged result has `volumes: ["/home/user/data/"]`

#### Scenario: Nested path is not replaced
- **WHEN** global config has `volumes: ["/data:ro"]` and project config has `volumes: ["/data/sub"]`
- **THEN** the merged result has `volumes: ["/data:ro", "/data/sub"]`

#### Scenario: Same-layer duplicates are kept
- **WHEN** a single layer has `volumes: ["/a:/data", "/b:/data"]`
- **THEN** both entries are kept, and container assembly aborts with its conflict error as before

#### Scenario: Invalid volume is kept
- **WHEN** global config has an unparsable volume entry and project config has a valid volume
- **THEN** the invalid entry is kept, so container assembly reports it as before

### Requirement: Project directory shadows global volumes
The project directory SHALL count as a project-layer volume at its own path. A global-config volume whose container path is the project directory SHALL be dropped, so the project is mounted read-write. Project, local and CLI volumes at the project directory SHALL be kept.

#### Scenario: Global read-only mount of the project
- **WHEN** the project directory is `/home/user/repo` and global config has `volumes: ["~/repo:ro"]`
- **THEN** the merged result has no volume at `/home/user/repo`

#### Scenario: Global read-only mount used by other projects
- **WHEN** the project directory is `/home/user/other` and global config has `volumes: ["~/repo:ro"]`
- **THEN** the merged result keeps `~/repo:ro`

#### Scenario: Local layer mounts the project read-only
- **WHEN** the project directory is `/home/user/repo` and local config has `volumes: ["/home/user/repo:ro"]`
- **THEN** the merged result keeps `/home/user/repo:ro`
