# Setups

Install is in the [README](../README.md#run-it); this page is every way to
attach jig, share a project and mirror it.

## Installers

The installers install the latest release, which predates the commands these
docs describe; they need no Go toolchain, verify the release checksum and
install to a user directory.

```sh
curl -fsSL https://raw.githubusercontent.com/develdeco/jig/main/scripts/install.sh | sh
```

```powershell
irm https://raw.githubusercontent.com/develdeco/jig/main/scripts/install.ps1 | iex
```

## Attaching jig

`jig setup` always names its scope: `--global` (you, on this machine), `--here`
(the project you are in; `jig attach` is the same) or `--project <name>`.

- The pieces are `--skills`, `--hooks`, `--githook` and `--hint`;
  `--artifacts` is all four.
- `jig doctor` lists what is in place and what each missing piece costs, and
  `--uninstall` takes away exactly what the same flags wrote.
- Globally, Claude Code's skills, hooks and hint go in `~/.claude`, or in
  `$CLAUDE_CONFIG_DIR` when it is set, where Claude Code reads them. Run
  `jig setup` and `jig doctor` with the same `CLAUDE_CONFIG_DIR` as the sessions
  they serve, once for each directory you use.

| You are | Run | What you get |
|---|---|---|
| on your own machine in Claude Code | `jig setup --global --artifacts --yes`, then `jig init` in each repo | jig in your own configuration; each repo gets only a `jig.yaml` |
| in a repo that should carry nothing of jig but `jig.yaml` | `jig attach` | skill stub, hooks and hint in files git ignores (`.git/info/exclude`) |
| on a team repo that should carry jig | `jig attach --tracked` | committed skills, hooks and an `AGENTS.md` line; each teammate needs the jig binary |
| in several repos under one directory | `jig init` in that directory, `jig attach --members` | one project and one store over every nested repo; a ticket can build in several, with a slice naming its repo (`api/server`), a gate that reviews each and one pull request per repo, each linking the others |
| in another harness | `jig setup --global --hooks --harness codex,gemini --yes` (`all` for every one) | hook files for that harness |
| in a cloud session | `jig setup --cloud` | prints the environment setup script and writes nothing; the script installs the latest release, which predates these commands |
| in a harness with no hooks | `jig mcp` | the same commands as MCP tools over stdio |
| unattended | start the session yourself and claim with `--unattended` | refused claims and Stop for anything left undone |
| ready to share the project | `jig share` | sets the remotes and pushes the store and the repos |

A project is local until `jig share` publishes it, unless its store mirrors to
GitHub (below), which syncs from inside every command.

## Working with several people

A store is a git repo everyone pushes to. `jig store migrate --writers` gives
each clone a branch of its own and keeps the facts only one person may hold - a
minted id, a ticket's driver - on an append-only claims branch; `jig status`
names who drives a ticket. Every store commit carries the identity git resolves
in your clone. `jig share` sets up the remotes when you are ready.

## GitHub mirror

jig can mirror the store onto GitHub issues and a GitHub Project from inside
every command. Add to the store's `store.yaml`:

```yaml
trackers:
  - github:
      repo: your-org/your-tracking-repo
      project: https://github.com/orgs/your-org/projects/7
```

- A project of a personal account is `https://github.com/users/<login>/projects/<n>`.
- Issues live in `repo:`; jig creates the project's `Status` and `Store ID`
  fields on its first sync. The `gh` token needs the `project` scope.
- A `publish-terms.txt` in the jig home names terms that must never reach a
  public issue.
- Edits made on GitHub to fields jig owns are reported as drift and
  overwritten; `jig trackers sync --dry-run` shows what a sync would change.
- What jig knows of each issue is kept in the store's `trackers/` tree, one
  record and one link to the ticket per issue.
- A ticket closed with `jig close` has its issue closed.

Stores made by an older jig are upgraded with `jig store migrate`; its `-h`
explains each step.
