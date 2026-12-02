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
listed again.

- `profile` — `githerd profile [profile-name]`
- `profile use` — `githerd profile use <profile-name>`
- `profile create` — `githerd profile create <profile-name> [--from <from-profile-name>] [--edit]`
- `profile drop` — `githerd profile drop <profile-name>`
- `profile edit` — `githerd profile edit <profile-name>`
- `report` — `githerd [global options] report [SCM selection options] [report options]`
- `clone` — `githerd [global options] clone [SCM selection options] [clone options]`
- `publish` — `githerd [global options] publish <root> [publish options]`
- `sync` — `githerd [global options] sync <branch-name> [sync options]`
- `merge` — `githerd [global options] merge <from> [to] [merge options]`
- `switch` — `githerd [global options] switch <branch> [start-point] [switch options]`
- `pull` — `githerd [global options] pull [prefix flags] [git pull arguments]`
- `push` — `githerd [global options] push [prefix flags] [git push arguments]`
- `fetch` — `githerd [global options] fetch [prefix flags] [git fetch arguments]`
- `remote` — `githerd [global options] remote [prefix flags] [git remote arguments]`
- `skill` — `githerd [global options] skill [skill options]`
