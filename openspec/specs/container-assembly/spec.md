# container-assembly Specification

## Purpose

Assemble the full `docker run` argument list for a project's container — name, hostname, volume mounts, environment variables, port forwarding, agent config, and shell mode — by combining config, agent, kit, and image inputs through the unified RunArg pipeline.

## Requirements

### Requirement: Container naming
Container name SHALL be derived from the project directory and the agent set. For the project's configured agent set the name SHALL be `asylum-<sha256(project_dir)[:12]>-<sanitized_basename>` (the primary container, byte-identical to the prior project-only name) and hostname SHALL be `asylum-<sanitized_basename>`. For a requested agent set that the primary container does not support, the name SHALL be derived from `sha256(project_dir + sorted_agents)` (a secondary container). On first run, old-format project directories (`asylum-<hash>` without suffix) SHALL be migrated to the primary format.

#### Scenario: Naming from project path
- **WHEN** the project directory is `/home/user/code/myapp` and the configured agent set is used
- **THEN** the container name is `asylum-<hash(project)[:12]>-myapp` and hostname is `asylum-myapp`

#### Scenario: Secondary naming for an unsupported agent
- **WHEN** the project's primary container does not support the requested agent set
- **THEN** the container name is derived from `sha256(project_dir + sorted_agents)` and differs from the primary name

#### Scenario: Migration of old project directory
- **WHEN** `~/.asylum/projects/asylum-<hash>` exists but `~/.asylum/projects/asylum-<hash>-<project>` does not
- **THEN** the old directory is renamed and port allocations are updated

### Requirement: Common volume mounts
The container SHALL include all common mounts: project dir at real path, gitconfig, caches (as named Docker volumes), history, custom volumes, and direnv. SSH mounts are handled by the SSH kit's credential function. All mounts SHALL be represented as RunArgs with source `core` and priority 0, except user-configured volumes which SHALL have source `user config (volumes)` and priority 2. The docker subcommand (`run`) and mode flag (`-d`) SHALL NOT be emitted as RunArgs; they are prepended during flattening.

#### Scenario: All common mounts present
- **WHEN** gitconfig exists and project has .envrc
- **THEN** all conditional mounts are included as RunArgs with source `core`

#### Scenario: Missing optional paths
- **WHEN** gitconfig does not exist
- **THEN** that mount is omitted, all others remain

#### Scenario: Cache directories use named volumes
- **WHEN** the container is started
- **THEN** cache directories are mounted as named Docker volumes via `--mount` RunArgs with source `core`

#### Scenario: User volume conflicts with core mount
- **WHEN** a user-configured volume that remains after config loading mounts to the same container path as a core mount
- **THEN** the user volume (priority 2) SHALL override the core mount (priority 0)

#### Scenario: Global volume at the project directory
- **WHEN** global config mounts the project directory read-only (e.g. `~/repo:ro` while `~/repo` is the project)
- **THEN** the project directory SHALL be mounted read-write by the core project mount, since config loading drops that global volume

#### Scenario: No run or -d in RunArgs
- **WHEN** `RunArgs()` is called
- **THEN** the returned resolved args SHALL NOT contain entries with Flag `run` or `-d`

### Requirement: Agent-specific mounts and env vars
The container SHALL mount the agent's asylum config dir and set agent-specific env vars. These SHALL be represented as RunArgs with source `core`.

#### Scenario: Claude agent
- **WHEN** agent is claude
- **THEN** RunArgs for the config dir mount and env vars SHALL have source `core`

### Requirement: Kit-contributed environment variables in container
The container assembly SHALL collect environment variables from all active kits that provide an `EnvFunc`. These SHALL be represented as RunArgs with source `kit` and priority 1, and SHALL NOT be hardcoded per-kit in the container assembly code.

#### Scenario: Java kit contributes ASYLUM_JAVA_VERSION
- **WHEN** the java kit is active with `default-version: 21`
- **THEN** the container run args SHALL include `-e ASYLUM_JAVA_VERSION=21` with source `kit`

#### Scenario: Kit returns no env vars
- **WHEN** a kit's `EnvFunc` returns an empty map
- **THEN** no env args SHALL be added for that kit

#### Scenario: No hardcoded kit env vars
- **WHEN** the container is assembled
- **THEN** the container assembly code SHALL NOT contain any kit-specific env var logic (e.g., no `if java` checks)

### Requirement: Port forwarding
Ports from config SHALL be mapped in docker run args for primary containers. Secondary containers (those derived from `project_dir + sorted_agents` because the primary does not support the requested agent) SHALL receive no port-forwarding arguments.

#### Scenario: Simple port
- **WHEN** port is `3000` for a primary container
- **THEN** `-p 3000:3000` is added to args

#### Scenario: Mapped port
- **WHEN** port is `8080:80` for a primary container
- **THEN** `-p 8080:80` is added to args

#### Scenario: Secondary container omits ports
- **WHEN** the container being assembled is a secondary container
- **THEN** no `-p` arguments are added regardless of configured ports

### Requirement: Shell mode selection
The container command SHALL vary based on mode: agent (default), shell, admin shell, or arbitrary command.

#### Scenario: Agent mode
- **WHEN** mode is agent
- **THEN** the agent's Command() output is used

#### Scenario: Shell mode
- **WHEN** mode is shell
- **THEN** the container command is `/bin/zsh`

#### Scenario: Admin shell mode
- **WHEN** mode is admin shell
- **THEN** the container command includes sudo notice and `/bin/zsh`

#### Scenario: Arbitrary command
- **WHEN** mode is command with args
- **THEN** those args are used as the container command

### Requirement: Mount git worktree directories
When the project directory is a git worktree, the volume assembly SHALL mount both the worktree-specific gitdir and the main repo's `.git` directory into the container.

#### Scenario: Project is a git worktree
- **WHEN** the project directory's `.git` is a file containing `gitdir: /repo/.git/worktrees/feature`
- **THEN** both `/repo/.git/worktrees/feature` and `/repo/.git` are mounted at their real host paths

#### Scenario: Project is a regular repo
- **WHEN** the project directory's `.git` is a directory
- **THEN** no additional git-related volumes are added (`.git` is already inside the mounted project dir)

#### Scenario: Project has no .git
- **WHEN** the project directory has no `.git` file or directory
- **THEN** no additional git-related volumes are added

### Requirement: Agent config seeding
On first run for an agent in `isolated` or `project` mode, when the target config directory does not exist, the system SHALL create it and seed it from the agent's native host config according to the agent's seed mode: `full` (default) copies the entire native config directory, `settings` copies only the entries of the agent's settings allowlist that exist, and `none` copies nothing.

#### Scenario: First run with existing native config
- **WHEN** `~/.asylum/agents/claude/` does not exist but `~/.claude/` does, and no seed mode is configured
- **THEN** contents of `~/.claude/` are copied to `~/.asylum/agents/claude/`

#### Scenario: First run without native config
- **WHEN** neither `~/.asylum/agents/claude/` nor `~/.claude/` exists
- **THEN** `~/.asylum/agents/claude/` is created empty

#### Scenario: Seed mode settings
- **WHEN** the seed mode is `settings` and `~/.claude/` contains `settings.json`, `CLAUDE.md`, `agents/` and `projects/`
- **THEN** the target directory contains `settings.json`, `CLAUDE.md` and `agents/`, but not `projects/`

#### Scenario: Seed mode none
- **WHEN** the seed mode is `none` and `~/.claude/` exists
- **THEN** the target directory is created empty

#### Scenario: Project mode target
- **WHEN** the agent runs in `project` mode for the first time in a project
- **THEN** the per-project config directory is seeded according to the same seed mode

#### Scenario: Existing target is left alone
- **WHEN** the target config directory already exists
- **THEN** nothing is copied, regardless of the seed mode

#### Scenario: Unknown seed mode
- **WHEN** the seed mode is a value other than `none`, `settings` or `full` and the target config directory does not exist yet
- **THEN** the run aborts with an error naming the valid values

### Requirement: Shadow node_modules volumes
During volume assembly, the system SHALL detect `node_modules` directories in the project and shadow them with named Docker volumes so host-built native binaries are not visible inside the container.

#### Scenario: Node.js project with node_modules
- **WHEN** the project has a `package.json` and a `node_modules` directory
- **THEN** `--mount type=volume,src=<named-volume>,dst=<node_modules_path>` is added after the project directory mount

#### Scenario: Non-Node.js project
- **WHEN** the project has no `package.json`
- **THEN** no shadow volume mounts are added

#### Scenario: Feature disabled via config
- **WHEN** config has `features: { shadow-node-modules: false }`
- **THEN** no shadow volume mounts are added regardless of project contents

### Requirement: Cache volume ownership normalization

After `docker run` succeeds and the container is ready, the system SHALL chown each cache volume mount point to the host `UID:GID` by running `docker exec --user root chown <uid>:<gid> <mountpoint>` for every entry in the aggregated cache directories map. This SHALL run on fresh container starts only, mirroring the existing shadow `node_modules` chown.

#### Scenario: Cache mountpoints chowned on fresh container start
- **WHEN** a fresh container is started with the `java/gradle` and `java/maven` kits active
- **THEN** `docker exec --user root chown <uid>:<gid> ~/.gradle` and `docker exec --user root chown <uid>:<gid> ~/.m2` SHALL be invoked after the container is ready

#### Scenario: No cache kits active
- **WHEN** a fresh container is started with no kits that contribute cache directories
- **THEN** no cache chown commands SHALL be invoked

#### Scenario: Existing container restart
- **WHEN** an existing container is reused (no fresh `RunDetached`)
- **THEN** no cache chown commands SHALL be invoked

#### Scenario: Idempotent on already-owned mountpoint
- **WHEN** a cache volume mountpoint is already owned by the host UID/GID (e.g. seeded from the image)
- **THEN** the chown SHALL still run and SHALL succeed as a no-op

### Requirement: Active agent identity env var
The container assembly SHALL set an `ASYLUM_AGENT` environment variable carrying the name of the active agent for the run. This SHALL be set for every agent, independent of any agent-specific or kit-contributed environment variables.

#### Scenario: Agent name exposed to container
- **WHEN** a container is assembled for an agent
- **THEN** the container run args SHALL include `-e ASYLUM_AGENT=<name>` where `<name>` is the active agent's name

#### Scenario: Available to in-container scripts
- **WHEN** an in-container script reads `ASYLUM_AGENT`
- **THEN** it SHALL receive the name of the agent driving the current session

### Requirement: Environment values passed via stdin env file
The system SHALL pass environment variables to `docker run` through an env file read from stdin (`--env-file /dev/stdin`) instead of `-e NAME=value` arguments, so their values do not appear in the process arguments. This env file SHALL come after the project's `.env` env file, so asylum's values keep precedence.

#### Scenario: Secret not in process arguments
- **WHEN** the config contains `env: {API_KEY: secret}`
- **THEN** the `docker run` arguments do not contain `secret`, and the container has `API_KEY=secret`

#### Scenario: Asylum values override the project .env
- **WHEN** the project's `.env` sets `FOO=a` and the config sets `env: {FOO: b}`
- **THEN** the container has `FOO=b`

### Requirement: Unrepresentable variables stay inline
A variable the env file format cannot represent SHALL be passed as an `-e` argument instead: a value with a newline or invalid UTF-8, a line of 64 KiB or more, or a name with whitespace or a leading `#`.

#### Scenario: Oversized value
- **WHEN** a variable's `NAME=value` line is 70000 bytes long
- **THEN** it is passed as `-e` and the container starts with the full value
