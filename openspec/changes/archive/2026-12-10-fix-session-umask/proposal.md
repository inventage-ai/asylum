# Proposal

## Why

Some container runtimes start `docker exec` processes with umask `0000`. Asylum runs every session and every onboarding workload through `docker exec` and never sets a umask, so on those runtimes every file an agent creates is world-writable. That includes new files in the project directory, which is mounted from the host. A user reported the visible symptom: oh-my-zsh warns about an insecure completions directory (`drwxrwxrwx ~/.oh-my-zsh/cache/completions`) at every session start.

## What Changes

- The base image gets a `~/.zshenv` for both the container user and root that sets the umask to `022` when the shell started with `0000`. zsh reads `~/.zshenv` first for every invocation, so the line applies to shell, admin shell, run and agent sessions before oh-my-zsh or anything else in `~/.zshrc` runs. A umask other than `0000` is left alone.
- The line lives in `Dockerfile.core`, not in the shell kit, so it also applies when the shell kit is disabled.
- The uv installer no longer edits shell files; otherwise it would append a line to the new `~/.zshenv`. The Dockerfile already sets the `PATH` that line provided.
- As a side effect, `asylum shell --admin` no longer opens zsh's new-user setup menu, because root now has a zsh startup file.
- Onboarding workloads run through `zsh -c` instead of `bash -c`, so they pick up the same `~/.zshenv`. Today a first `npm install` on an affected runtime produces a world-writable `node_modules`.
- Changing `Dockerfile.core` changes the base image hash. Existing users get a rebuild, and the stale-container check recreates their container, which removes the world-writable directories that oh-my-zsh already created.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `container-exec`: adds a requirement that shell, admin shell, run and agent sessions do not run with umask `0000`.
- `project-onboarding`: adds a requirement that onboarding workloads follow the same umask rule as sessions.

## Impact

- `assets/Dockerfile.core`: one added step that writes `/root/.zshenv` and the user's `~/.zshenv`, and `UV_NO_MODIFY_PATH=1` on the uv install.
- `internal/onboarding/onboarding.go`: workloads run through `zsh -c`, also when the container `PATH` is unknown.
- `integration/`: a test that the image corrects a `0000` umask, for the user and for root, keeps any other, and has nothing else in `~/.zshenv`.
- `CHANGELOG.md`: one line under Unreleased → Fixed, one under Changed for the admin shell.
- No config options, no new dependencies.
