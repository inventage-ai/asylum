# Design

## Context

Every process tree that creates files in the container starts with `docker exec`, not with the entrypoint, so it gets its umask from the runtime's exec path rather than from PID 1:

```
PID 1  entrypoint.sh             umask from the runtime's init
├─ exec  /bin/zsh                shell        reads ~/.zshenv, ~/.zshrc
├─ exec  zsh -c "source ~/.zshrc && exec …"   run, agent, copilot
├─ exec  bash -c "export PATH=…; npm ci"      onboarding: reads no rc file
└─ exec  -u root /bin/zsh        admin shell: HOME=/root, starts in the project directory
```

A umask is inherited, so setting it once at the start of each exec'd process covers everything the session starts later: agent tool calls, tmux, dev servers.

zsh reads `/etc/zsh/zshenv` and then `~/.zshenv` for every invocation, interactive or not, before `~/.zshrc`. oh-my-zsh creates `$ZSH/cache/completions` while `~/.zshrc` sources `oh-my-zsh.sh`. No `~/.zshenv` exists in the image today, and the oh-my-zsh installer, which replaces `~/.zshrc`, does not touch it. The uv installer, however, adds `. "$HOME/.local/bin/env"` to the first of `.zshrc` and `.zshenv` that exists, so a `.zshenv` written before it runs would receive that line. `/root` has no zsh startup files at all, only `.bashrc`, `.profile` and `.ssh`.

## Goals / Non-Goals

**Goals:**
- One place that defines the umask rule, shared by sessions and onboarding.
- No dependency on the shell kit or on the order of lines in `~/.zshrc`.

**Non-Goals:**
- PID 1 and what the entrypoint creates. On Docker Desktop PID 1 runs with `0022`. Whether the reporter's runtime gives PID 1 `0000` too is unconfirmed and is asked separately.
- Files created world-writable before the fix. Those in the container's own layer disappear when the container is recreated. Files in storage that outlives the container keep their mode: the host project directory, the kits' cache volumes (`~/.npm`, `~/.m2`, `~/.gradle`), the shell history directory and the mounted agent config directories.
- A config option. Nobody needs a session umask of `0000`.

## Decisions

### `~/.zshenv`, not the first line of `~/.zshrc`

The line goes into `~/.zshenv`. zsh reads that file for every invocation and before `~/.zshrc`, so the umask is set before oh-my-zsh runs, without depending on where a line sits in `~/.zshrc`.

Alternatives:
- `sed -i '1i umask 022' ~/.zshrc` after the oh-my-zsh installer. It has to run after the installer, so it would live in the shell kit, and it relies on line order in a file that many kits append to.
- Prefixing every exec command line with `umask 022;`. That touches `ExecArgs`, the agent command, the copilot command and onboarding, and the shell mode, which runs `/bin/zsh` directly, would need a wrapper. Any new exec path could miss it.
- `/etc/zsh/zshenv`. One file would cover the user and root, but it is a config file owned by the Debian zsh package. If a later `apt-get` in a project image upgrades zsh, dpkg asks about the modified file and the non-interactive build fails with "end of file on stdin at conffile prompt".
- A runtime flag. `docker exec` and `docker run` have no umask option.

### In `Dockerfile.core`, for the user and for root

The shell kit can be disabled, and a disabled shell kit still leaves sessions creating files. The base Dockerfile already writes the user's rc files (`~/.bashrc`, `~/.zshrc` PATH lines), so `~/.zshenv` goes in the same file.

The admin shell runs zsh as root with `HOME=/root` and starts in the project directory, so root can write into the mount as well. It gets the same line in `/root/.zshenv`. No package owns that file, and the admin shell's command (`docker exec -it -u root <c> /bin/zsh`) stays as it is.

Both files are written by a single step in the root section, right after the user is created, with the user's copy changed to the user's ownership. The line then appears in the Dockerfile only once.

A side effect for root: zsh opens its new-user setup menu (`zsh-newuser-install`) in interactive shells only when the user has no zsh startup files. Root had none, so `asylum shell --admin` opened that menu. With `/root/.zshenv` it opens a prompt directly. This is user-visible, so it gets a changelog line.

### The uv installer does not edit shell files

The uv install runs right after the `.zshenv` step, when `~/.zshrc` does not exist yet. Its installer would therefore append `. "$HOME/.local/bin/env"` to `~/.zshenv`, and every zsh, including scripts and plain `zsh -c` runs, would add `~/.local/bin` to `PATH`. The install runs with `UV_NO_MODIFY_PATH=1`, so the installer leaves all shell files alone. Nothing is lost: the same step already writes the `PATH` line to `~/.bashrc` and `~/.zshrc` itself, and Debian's default `~/.profile` adds `~/.local/bin` when it exists.

Alternatives:
- Create an empty `~/.zshrc` first, so the installer picks it instead. That depends on the installer's file-choice rule.
- Write `~/.zshenv` after the uv install. That depends on the order of steps and splits the root and user copies apart.

### Correct only `0000`, using `if`, not `&&`

```zsh
if [[ $(umask) == 000 ]]; then umask 022; fi
```

`~/.zshenv` runs for nested zsh processes too. An unconditional `umask 022` would quietly loosen a deliberately tighter umask, for example `umask 077; zsh script.zsh`. The condition limits the correction to the broken case. zsh prints the umask with three digits (`000`, `022`).

The shorter `[[ … ]] && umask 022` leaves exit status `1` whenever no correction is needed, which is the normal case. That status leaks into the start of every `zsh -c` command (`zsh -c 'echo $?'` prints `1`). The `if` form ends with status `0`. Both behaviours were checked in a scratch `ZDOTDIR`.

The line deserves a one-line *why* comment, since its purpose isn't visible from the code: some runtimes start exec sessions with umask 0000.

### Onboarding runs through `zsh -c`

Onboarding currently runs `bash -c "export PATH=…; <cmd>"`, or runs the command directly when the container `PATH` could not be read. Neither reads an rc file. It will always run `zsh -c "<cmd>"`, with the `export PATH=…;` prefix only when the `PATH` is known, so it picks up `~/.zshenv` like any session.

Alternative: prefix the bash script with `umask 022;`. That is a second copy of the rule. Bash prints the umask as `0000`, so a conditional copy would differ from the zsh one, and the direct-exec fallback would still be uncovered.

The workload command is already shell-quoted with POSIX single quotes, which zsh parses the same way. A non-interactive `zsh -c` reads only `/etc/zsh/zshenv`, which changes `PATH` only when it is empty or `/bin:/usr/bin`, and `~/.zshenv`.

Building the argument list moves into a function of its own, next to the code that runs it, so a table test can pin it the way `ExecArgs` is tested.

## Risks / Trade-offs

- [The runtime that gives exec sessions `0000` is unconfirmed] → The fix doesn't depend on which runtime it is. The integration test simulates the condition by starting zsh from a parent with umask `0000`.
- [`~/.zshenv` affects every zsh in the container, including scripts and the agent's own tool shells] → It changes only a umask of exactly `0000` and leaves the exit status at `0`.
- [A future installer or kit overwrites `~/.zshenv` or appends to it] → The integration test checks that the file holds exactly one line and that the umask is corrected, against an image that includes kits.
- [Onboarding switches from bash to zsh] → The commands are plain argv lists from onboarding tasks (`npm ci`, `pnpm install --frozen-lockfile`, …), with no bash-specific syntax.

## Migration Plan

Changing `Dockerfile.core` changes the base image hash. On the next run, asylum rebuilds the base and project images, and `checkStaleContainer` replaces the running container: silently if no sessions are active, after a prompt if any are. The new container starts with a fresh home layer, so oh-my-zsh creates its cache directory again, this time as `755`. Rollback is a revert, which triggers the same rebuild.
