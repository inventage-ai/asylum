# Spec Delta

## ADDED Requirements

### Requirement: Session umask
Shell, admin shell, run and agent sessions SHALL NOT run with umask `0000`. When the container runtime starts an exec session with umask `0000`, the session SHALL switch to `022` before the per-user shell configuration runs. A session started with any other umask SHALL keep it. This holds whether or not the shell kit is active.

#### Scenario: Runtime starts the session with umask 0000
- **WHEN** the container runtime starts a shell, run or agent session with umask `0000`
- **THEN** the session runs with umask `022`, so new files are created `644` and new directories `755`

#### Scenario: Admin shell started with umask 0000
- **WHEN** the container runtime starts `asylum shell --admin` (root) with umask `0000`
- **THEN** the admin shell runs with umask `022`, so files root creates in the mounted project directory are not world-writable

#### Scenario: Correction precedes shell configuration
- **WHEN** a session starts with umask `0000` in a fresh container
- **THEN** directories created while the shell configuration loads, such as oh-my-zsh's completion cache, are created `755`, and oh-my-zsh reports no insecure directories

#### Scenario: Runtime umask other than 0000 is kept
- **WHEN** a session starts with umask `022`, `077` or any value other than `0000`
- **THEN** the session's umask is unchanged

#### Scenario: Shell kit disabled
- **WHEN** the shell kit is disabled and the runtime starts a session with umask `0000`
- **THEN** the session still runs with umask `022`
