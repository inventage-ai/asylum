# Tasks

## 1. Session umask in the base image

- [x] 1.1 Add an integration test (`integration/`, against the base image built by `ensureBaseImage`, which includes the shell kit) that runs zsh from a parent shell and checks: a `umask 000` parent gives `022` for `zsh -c umask`; the same holds for zsh run as root with `HOME=/root`; a `umask 077` parent gives `077`; `zsh -c 'echo $?'` prints `0`; an interactive `zsh -i` started under `umask 000` leaves `~/.oh-my-zsh/cache/completions` at mode `755`. Verify the test compiles with `go vet -tags integration ./integration/`. It runs in 3.2.
- [x] 1.2 In `assets/Dockerfile.core`, in the root section right after the user is created (before `USER ${USERNAME}`), add one step that writes `if [[ $(umask) == 000 ]]; then umask 022; fi` to `/root/.zshenv` and `${USER_HOME}/.zshenv`, and changes the user's copy to `${USER_ID}:${GROUP_ID}`. Add a one-line comment on why: some runtimes start exec sessions with umask 0000. Verify `go test ./...` passes, including the image-hash tests.

## 2. Onboarding through zsh

- [x] 2.1 In `internal/onboarding/onboarding.go`, move the argument building out of `execInContainer` into its own function. Add a table test covering a known container `PATH` (`zsh -c "export PATH='…'; 'npm' 'ci'"`) and an unknown one (`zsh -c "'npm' 'ci'"`), each with `-w <dir>` and the container name. Verify the test fails against the current bash and direct-exec behaviour.
- [x] 2.2 Make the function always run through `zsh -c`, adding the `export PATH=…;` prefix only when the `PATH` is known, and update the comment that says bash. Verify the test from 2.1 passes.
- [x] 2.3 Add one line under `## Unreleased` → `### Fixed` in `CHANGELOG.md`: sessions and onboarding no longer create world-writable files when the container runtime starts exec sessions with umask 0000 (seen as oh-my-zsh's "insecure completion-dependent directories" warning). Verify there is exactly one new line under the existing heading.

## 3. Review follow-ups

- [x] 3.1 Install uv with `UV_NO_MODIFY_PATH=1` in `assets/Dockerfile.core`, so its installer does not append `. "$HOME/.local/bin/env"` to the new `~/.zshenv`. Extend the test from 1.1 to check that `~/.zshenv` has exactly one line. Verify with `go vet -tags integration ./integration/`; the test runs in 4.2.
- [x] 3.2 Add a line under `## Unreleased` → `### Changed` in `CHANGELOG.md`: `asylum shell --admin` opens a prompt directly instead of zsh's new-user setup menu. Verify there is exactly one new line under that heading.
- [x] 3.3 Correct `design.md` (uv installer, admin-shell side effect, the storage that keeps old modes, the `~/.zshenv` risk), `proposal.md`, the spec wording ("before the per-user shell configuration") and the comment on `TestSessionUmask`. Verify with `openspec validate fix-session-umask --strict`.

## 4. Final checks

- [x] 4.1 `go test ./...` and `go vet ./...` pass.
- [x] 4.2 `make test-integration` passes, including the umask test from 1.1 and 3.1.

## Workflow follow-up

- Ask the reporter for `grep Umask /proc/1/status /proc/self/status` inside a session and their Docker engine. That tells us whether PID 1 is affected too, which this change leaves out of scope.
- Archive the change after review.
