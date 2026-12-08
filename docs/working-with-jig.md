# Working with jig

What you say to your agent, what jig records, and what jig tells the session.
Install is in the [README](../README.md#run-it), every way to attach jig in
[setup.md](setup.md), and the screens in [tui.md](tui.md).

## Phases

Once jig is set up, you talk to your agent and keep `jig tui` open next to it.
Each prompt asks for one phase: the session checks that the ticket is at it, does it,
and stops with the prompt that asks for the next one.

| You ask your agent | What the session does | What jig does |
|---|---|---|
| "Plan a ticket for <what you want>" | drafts `brief.md` and `slices.yaml` with you (the `intake` skill), checking them with `jig validate --check`, and runs `jig validate` once you agree | checks the brief, the slices and the repo agree, and records your approval |
| "Build SHOP-1" | claims each ready slice, builds it, commits with a `Jig-Slice:` trailer and runs `jig verify` in its own worktree | records the run, marks the slice green on a covering pass, and tells the session how it went |
| (the session is unsure) | asks with `jig ask` | parks the question; you answer from the TUI (`a`) or `jig answer` |
| "Review SHOP-1" | in a session that did none of the ticket's work, reads `jig review context`, records findings and closes the round; in the session that built it, spawns a subagent to do that, since a reviewer must not have built what it reviews | routes findings into fix slices, and checks the reviewer built none of the change |
| "Publish SHOP-1" | renders the body with `jig publish --body`, pushes and opens the PR, records it with `--pr` | or pushes and opens it itself with `jig publish` after your yes (the TUI's `p`) |
| "Take SHOP-1 from brief to PR" (or "Build and review SHOP-1") | a start-to-finish run: does the phases in order, each with its skill, without waiting for a prompt per phase, still asking you its questions and approvals, and stops at a refusal | answers each phase as above; `jig next SHOP-1` names the phase a ticket is at and the prompt that asks for the next |
| "Take checkout to PR" (a chart; or "Continue checkout") | a chart run from this session: briefs every ticket with you up front, then one build subagent per ticket in its own worktree, each reviewed by a subagent of its own; asks you what a subagent cannot, relays your answers and asks for the publish approvals together; stops at a ticket behind a `merged` dependency | derives the chart's standing (`jig next checkout`), holds a build subagent at its stop until its commits are verified, and tells each agent only what it has not heard |
| "... and go with your recommendations" | answers its own questions and approvals with what it recommends, in one phase or a whole run | records them as the session's, never as yours |

Four moments need you:

1. agreeing on the brief;
2. answering a question a session asked;
3. deciding what a review asks;
4. approving the pull request.

A run from start to finish still asks you each of them. Only a prompt that says
"go with your recommendations" hands them over: a brief the session approves
for you is recorded as its approval, not yours, and a publish handed over is the
session's own push, recorded with `jig publish --pr`. Ask for both, and the run
needs no one. Everything else is the session's work, proven by jig.

## What jig tells your session

With the hooks installed, a directory in a jig project gets jig's voice at four
moments, and a directory in no project gets nothing:

- **Session start**: what `jig here` prints - the project, the ticket the branch
  names, its slices and their states, open questions, commits not yet verified,
  and the prompt that asks for the ticket's next phase.
  - On a branch with no ticket, it says that work asked for without one is
    planned first with the intake skill, which writes the need first, makes an issue
    and its chart for each need, and decides brief or chart for each (a need
    raised later is another issue).
  - The harness's session id is set as `JIG_SESSION` for the session's shell
    commands where the harness allows it (Claude Code does), and asked of the
    agent where it does not.
- **A commit lands**: git's post-commit hook or the harness's PostToolUse hook
  records it and starts nothing. The builder runs `jig verify` in its own
  worktree, in the foreground or as the harness's background task: the slice's
  oracle runs there, with its output on the builder's screen, and jig records
  the run.
- **The next shell command or prompt**: what the session has not heard yet, once - a
  verification's outcome, an answer to its question, a stall (the same failure
  twice), a brief edited under verified work, a commit outside every slice or one
  that names no slice, a stacked ticket's parent that moved on or merged, a ticket
  over its budget.
- **Stop**: a person at the keys is shown what is left. A session that claimed its
  slice with `--unattended` is held back once for each loose end - a commit with
  no recorded result, uncommitted files, a failed run, an approved publish not yet
  done, every slice green with no review opened. In a chart run the same hold
  falls on the build subagent that claimed (Claude Code's `SubagentStop`), never
  on the main session that started it, and each of them hears a note once.

The hooks always exit 0. `jig doctor` says whether a harness has ever called them,
and `<jig home>/logs/observe.log` has what went wrong.

## The commands, for reference

The sessions run these for you; `jig <command> -h` prints any one's flags.

| Where | Commands |
|---|---|
| Set up | `setup`, `attach`, `doctor`, `hooks`, `githook`, `hint`, `skills`, `skill`, `init`, `repos` (`add`, `remove`, `sync`), `share`, `map`, `ignore` |
| Plan | `ticket new`, `chart new`, `graduate` (a chart's tickets), `recall`, `validate`, `brief show` (a brief and its illustration, served on 127.0.0.1), `slice add`, `rank` (the order to start ready tickets), `depend` (make a ticket wait for another), `close` and `reopen` (a ticket closed without a pull request: covered, superseded or not planned) |
| Build | `here`, `next`, `claim`, `context`, `ask`, `answer`, `note`, `decide`, `verify` |
| Review, publish and land | `gate`, `review context`, `finding`, `probe`, `review done`, `triage`, `publish`, `land` (names the merge and records it; never merges) |
| Watch | `status`, `events`, `tui`, `budget`, `version` |
| Plumbing | `observe` (the hook entry), `session` (`start`, `touch`, `end`, `list`), `mcp`, `store`, `trackers sync`, `requeue` |

A branch you built without a brief can still go through review: mint a ticket
and run `jig gate <ticket> --branch <name>`; the ticket adopts the branch.
