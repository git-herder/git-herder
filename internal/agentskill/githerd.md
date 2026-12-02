---
name: githerd
description: Use githerd for mass operations on a set of repositories. One repository stays with git.
---

# githerd

githerd is installed. For mass operations on a set of repositories or local
working copies, call `githerd`. Work on a single repository stays with `git`.

Do not record a profile name, a host, or which repositories belong to a set.
The person supplies those.

When the person names the working copies or the remote repositories, pass
each with repeated `--repo` (`-r`). A relative path is relative to
`--workspace`. For `report` and `clone` the value is the repository path on
the platform (`owner/name` or `group/subgroup/project`), not a disk path.
Do not add search flags, `--all`, or `--interactive` to that invocation.

This skill was written by "{{version_line}}". Do not compare versions before
every call. If githerd rejects the invocation (unknown command, unknown flag,
parse failure, or a non-zero exit before it works on repositories), run
`githerd --version`. If the printed line differs from "{{version_line}}", tell
the user this skill is out of date and stop. Do not retry that invocation. A
failure of one repository inside a run githerd already accepted is not this
case.

## Commands

Global options of the installed `githerd` apply to every command. They are not
listed again. Use a command when the situation below matches. The line under
each situation is the invocation to pass.

- `profile` — show the profiles on this machine, or the contents of one
  profile. Use when the person asks which profiles exist or what a profile
  stores. `githerd profile [profile-name]`
- `profile use` — make a profile the default for later runs. Use when the
  person wants that profile without repeating `--profile`.
  `githerd profile use <profile-name>`
- `profile create` — create a profile, optionally copied from another and
  opened for editing. Use when the person wants a new saved set of settings.
  `githerd profile create <profile-name> [--from <from-profile-name>] [--edit]`
- `profile drop` — delete a profile. Use when the person wants that saved set
  removed. `githerd profile drop <profile-name>`
- `profile edit` — change a profile. Use when the person wants to edit a saved
  set of settings. `githerd profile edit <profile-name>`
- `report` — list repositories on the SCM platform. Use when the person wants
  to see which repositories match, without changing the platform.
  `githerd [global options] report [SCM selection options] [report options]`
- `clone` — clone the selected platform repositories into `--workspace`. Use
  when those repositories should become local working copies.
  `githerd [global options] clone [SCM selection options] [clone options]`
- `publish` — create platform repositories for working copies that are not
  published yet, attach the remote, and push branches. Use when local copies
  should appear on the current platform under `<root>`.
  `githerd [global options] publish <root> [publish options]`
- `sync` — pull and push `<branch-name>` for working copies that are already
  on that branch. Use when that branch should match the same branch on the
  remote in both directions. Copies on other branches stay as they are.
  `githerd [global options] sync <branch-name> [sync options]`
- `merge` — merge local branch `<from>` into `[to]` in each selected working
  copy. Use when the same merge should happen across the set.
  `githerd [global options] merge <from> [to] [merge options]`
- `switch` — check out `<branch>` in each selected working copy. Use when the
  set should move onto one branch.
  `githerd [global options] switch <branch> [start-point] [switch options]`
- `pull` — run `git pull` in each selected working copy. Use when the person
  wants those copies updated from their remotes.
  `githerd [global options] pull [prefix flags] [git pull arguments]`
- `push` — run `git push` in each selected working copy. Use when the person
  wants local commits sent from those copies.
  `githerd [global options] push [prefix flags] [git push arguments]`
- `fetch` — run `git fetch` in each selected working copy. Use when the person
  wants remote refs downloaded and does not want a merge.
  `githerd [global options] fetch [prefix flags] [git fetch arguments]`
- `remote` — run `git remote` in each selected working copy. Subcommands such
  as `add` and `set-url` belong in the git arguments. Use when the person
  wants the same remote change or listing across the set.
  `githerd [global options] remote [prefix flags] [git remote arguments]`
- `skill` — write this skill for one agent and one horizon. Use when a new
  dialog of that agent should know the installed githerd, including after an
  upgrade. `githerd [global options] skill [skill options]`
