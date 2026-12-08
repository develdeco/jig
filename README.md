# jig

jig takes a ticket from brief to an evidence-backed pull request inside the
coding agent session you already run. It starts no session and picks no model:
your harness does the work with its own tools, subagents and model, and jig
listens through hooks, proves each commit with the slice's own test command, and
records the review and the publish.

Built with Go as one binary, with git for storage (a store repo beside your
code), session skills embedded in the binary, a Bubble Tea terminal UI, and an
optional mirror onto GitHub issues and a GitHub Project.

[![CI](https://github.com/develdeco/jig/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/develdeco/jig/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/develdeco/jig)](https://github.com/develdeco/jig/releases/latest)
[![License: MIT](https://img.shields.io/github/license/develdeco/jig)](LICENSE)

https://github.com/user-attachments/assets/75e02ade-400d-4cea-b01d-bbcdeba6cd13

Demo: on the left, a Claude Code session works on a small shop project; on the
right, `jig tui` opens the ticket as soon as the session creates it and follows
it from its brief to its pull request. The person types one prompt that names
no ticket and answers the session's two questions:

> Fix a bug: cart.Total takes the discount off each line and truncates, so three
> items at 3.33 with 10% off cost 8.97 instead of 8.99. [...] Take it from brief
> to PR.

The session drafts the brief, builds the fix, has a fresh reviewer find a
missing test, adds it, and publishes the pull request; jig records each step.
The [walkthrough](docs/walkthrough.md) follows it step by step.

## Architecture

```mermaid
flowchart TB
  person(["Person"])
  harness["Harness session<br/>own model, tools, subagents<br/>jig never starts it"]
  clone[("Person's clone<br/>branch id-slug")]
  subgraph jigBox ["jig binary"]
    doors{{"Doors<br/>hooks, skills, MCP, CLI"}}
    verbs["jig verbs<br/>claim, validate, gate, publish"]
    hook["post-commit hook<br/>global, or a block in the clone's"]
    verify["jig verify<br/>witnessed oracle run"]
  end
  store[("Store repo<br/>tickets, charts, journals")]
  home[("jig home<br/>ledger, logs, evidence")]
  github(["GitHub<br/>issues, board, PRs"])

  person -->|prompts| harness
  harness -->|events, calls| doors
  doors -.->|context, notes| harness
  doors -->|observe, verbs| verbs
  verbs -->|checkpoints| store
  verbs -->|ledger lines| home
  store -.->|"mirror: issues, board"| github
  verbs -->|"publish: push head, open PR"| github
  harness -->|edits, commits| clone
  clone -->|commit| hook
  hook -->|"git-commit line only"| home
  harness -->|"runs jig verify"| verify
  verify -->|oracle, verified| store
```

jig is one binary reached through four doors: hooks, skills, MCP and the CLI.
It never starts the harness session. Hooks tell jig what the session does, and
jig tells the session, once, what it has not heard yet. The builder proves each
commit by running `jig verify`, which runs the slice's own oracle in the
builder's worktree and records the run; a slice is green only on a run jig
witnessed. A gate round hands a reviewer that built none of the change what to
review, and publish pushes the reviewed head. The facts live in a store, a git
repo of tickets, briefs, slices and journals beside your code, and in the jig
home on your machine; a store can mirror onto GitHub issues and a Project
board.

The pipeline, store schema, modules and safety model are in
[ARCHITECTURE.md](ARCHITECTURE.md); the vocabulary is in
[CONTEXT.md](CONTEXT.md); [docs/diagrams.md](docs/diagrams.md) has the domain
model, a ticket's phases, a commit's verification and a slice's states.

## How it maps to a team's workflow

| Workflow piece | In jig |
|---|---|
| Tracker | The store: a git repo of tickets, charts, briefs, slices and journals, shared by pushing; optionally mirrored onto GitHub issues and a Project board |
| Spec | `brief.md` and `slices.yaml`, drafted with the intake skill and approved by a person |
| CI on each commit | `jig verify`: the builder runs the slice's own test command, and jig records the run |
| Code review | Gate rounds: a reviewer in a fresh context that built none of the change; findings route into fix slices, and asks go to a person |
| Pull request | `jig publish`: renders the body, pushes the reviewed head, opens the PR after a person's yes |
| Merge | `jig land` names the merge the session makes at a person's word, and records it |
| Dashboard | `jig tui`, `jig status` and `jig events --follow` |

## Run it

The latest release, v0.1.2, predates the commands described here, so install
from `main`, with Go 1.27.4 or newer:

```sh
go install github.com/develdeco/jig/cmd/jig@main
```

The installers ([`install.sh`](scripts/install.sh),
[`install.ps1`](scripts/install.ps1)) need no Go toolchain but install that
release ([setup](docs/setup.md#installers) has the one-line commands).

Then, once per machine and once per repository:

```sh
jig setup --global --artifacts --yes   # skills, hooks, git's post-commit hook and a hint, for your agents
cd my-repo && jig init                 # this repo is a jig project: a jig.yaml here, a my-repo-tickets store beside it
```

Then talk to your agent, with `jig tui` open next to it:

| You ask your agent | What happens |
|---|---|
| "Plan a ticket for <what you want>" | the session drafts the brief and slices with you; jig records your approval |
| "Build SHOP-1" | the session builds each slice and runs `jig verify`; jig marks a slice green on a covering pass |
| "Review SHOP-1" | a reviewer that built none of the change reports findings; jig routes them into fix slices |
| "Publish SHOP-1" | the session pushes the reviewed head and opens the pull request after your yes |
| "Take SHOP-1 from brief to PR" | all of the above in order, still asking you every decision |

Charts, questions and handing decisions to the session are in
[Working with jig](docs/working-with-jig.md).

**You need** `git` with an identity (jig authors every store commit as you) and a
harness. Claude Code is proven end to end; hook files for Codex, Gemini CLI,
Cursor, GitHub Copilot and OpenCode are written from their documentation.
[`gh`](https://cli.github.com/) is needed to open pull requests on GitHub.

To work on jig itself: test the packages you touch and `go test ./lint/`, the
repo-wide checks; `go test -timeout 30m ./...` runs the whole suite.
[CONTRIBUTING](.github/CONTRIBUTING.md) has the rest.

## Repository layout

```
cmd/jig/            the CLI: every verb, its flags and its output
internal/
  store/ journal/ ledger/ events/   the store, ticket journals, the machine ledger, the event stream
  observe/ setup/ mcp/              the hooks' entry, harness setup, the MCP server
  phase/ ready/ stack/ land/        where a ticket or chart stands, what is ready, stacking, landing
  verify/ envrun/ manifest/         witnessed oracle runs, env classes, the repo's manifest
  verifydeliver/                    gate rounds, findings and publish
  mirror/ repohost/                 the GitHub mirror and pull requests
  tui/                              the terminal UI
  gitx/ project/ locate/ migrate/   git, project config, where a directory is, store migrations
  ...                               the rest are in ARCHITECTURE.md's module table
skills/             the session skills embedded in the binary
e2e/                end-to-end tests: a fixture repo and a fake harness
lint/               repo checks: docs, skills, ADR numbering, git budgets, dependencies
scripts/            release installers
docs/               guides, diagrams, ADRs, inside notes (build history, status)
```

## Known limitations

- The latest release predates the commands described here; install from `main`.
- The demo video was recorded with an earlier jig, which ran a slice's oracle
  itself; the [walkthrough](docs/walkthrough.md) describes jig as it is.
- No harness but Claude Code is checked live; hook files for the others are
  written from their documentation.
- Cloud sessions get a printed setup script only (`jig setup --cloud`).
- The mirror is GitHub only.

## Docs

- [Walkthrough](docs/walkthrough.md) - the demo's ticket, from brief to pull
  request, and the store and mirror it left.
- [Working with jig](docs/working-with-jig.md) - every prompt, the four
  moments that need you, what jig tells your session, and every command.
- [The TUI](docs/tui.md) - its screens and keys.
- [Setups](docs/setup.md) - every way to attach jig, working with several
  people, and the GitHub mirror.
- [Safety](docs/safety.md) - what jig runs, edits, commits, records and serves.
- [ARCHITECTURE.md](ARCHITECTURE.md), [CONTEXT.md](CONTEXT.md),
  [docs/diagrams.md](docs/diagrams.md) - how it works and its vocabulary.
- [docs/adr/](docs/adr/) - why each structural decision was made;
  [ADR 0032](docs/adr/0032-jig-attaches-to-the-harness.md) decides that jig
  attaches to the harness, and [ADR 0033](docs/adr/0033-phases-are-asked-for-by-prompt.md)
  that a phase is asked for by prompt.
- [skills/](skills/) - the session skills embedded in the binary.
- [.github/CONTRIBUTING.md](.github/CONTRIBUTING.md) - how to build, test and
  change jig; [.github/SECURITY.md](.github/SECURITY.md) - reporting a
  security issue.
- [docs/inside-notes/](docs/inside-notes/README.md) - how jig was built, its
  release status and open work, kept out of the docs above.
