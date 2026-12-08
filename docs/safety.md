# Safety

What jig runs, edits, commits, records and serves on your machine. The full
model is in [ARCHITECTURE.md](../ARCHITECTURE.md#safety); reporting a security
issue is in [SECURITY.md](../.github/SECURITY.md).

- **What jig runs.** jig starts no coding session. On your machine it runs
  `git`, `gh`, your repo's own oracle commands (`jig verify` runs them in the
  builder's own worktree, bounded by the manifest's `timeout:`, 30 minutes by
  default), and
  itself. It runs no context tool for a session: finding the code is the
  session's job, with its own tools.
- **What it edits.** It edits your settings and memory files only after a yes,
  keeps everything in them that is not its own, and its uninstall takes out
  only what it wrote.
- **What it commits.** `jig share` is the one verb that commits to your
  repository: after your yes it commits `jig.yaml` on the branch you have
  checked out and pushes it. Otherwise the ticket branch is pushed only by
  `jig publish` after your confirmation, or by your own session, and jig makes
  no commit on it.
- **What it records.** The machine ledger, under the jig home, records for
  sessions in jig projects the first 400 bytes of each command and the files
  touched. With git's global hook installed (`--githook`, part of
  `--artifacts`) it also records every commit made on the machine, in any
  repository: its hash, branch and directory. The ledger never enters the
  store.
- **What a reviewer reads.** A review round with no brief and no stated intent
  reads the local Claude Code transcripts of the sessions that worked the
  ticket (the ones jig's machine ledger names, else a search of your
  transcripts by the files the change touched), and hands the reviewer an
  excerpt of the best match's text (no tool calls). State the intent with a
  brief, `--intent` or `--doc` when a session's text must not reach a reviewer.
- **What it serves.** `jig brief show` listens on 127.0.0.1 only, and answers
  only requests that name a local host.
