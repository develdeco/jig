# Inside notes

How jig was built and where its build stands, kept out of the product docs
(README, ARCHITECTURE.md, CONTEXT.md, the ADRs, the skills and code comments),
which describe jig as it is. Read this for the project's backstory, its release
status and what is left to do; read the product docs for what jig does.

## How it was built

- The first commit is dated 2026-09-15; main held 325 commits on 2026-12-05.
  The code was written by coding-agent sessions (Claude Code) directed by the
  owner, with pull requests reviewed by fresh-context agent reviewers.
- From its early weeks jig built itself: its own changes went through jig's
  tickets, briefs, slices, gate rounds and publishes, and several of its ADRs
  record what those runs measured.
- The public repository is a fresh one whose history was rewritten and audited
  before its first push; the first public tag is v0.1.1.
- Work was planned as charts and run as chart runs: a main session briefs every
  ticket, then one build subagent per ticket works in its own worktree, each
  reviewed in recorded gate rounds.
- Dependabot keeps the Go dependencies current; its pull requests are judged
  and landed by a scheduled agent run.

## The brief, summarized

A CLI that a coding agent's own session uses to take a ticket from brief to
merged pull request, phase by phase: jig plans the work into a brief and slices,
witnesses the builder's own oracle runs, records an independent review, and
writes the publish. jig itself starts no model session and runs no suite; it
records and advises, and the session does the work.

## Status (2026-12-08)

- Releases: the latest release is v0.1.2 (2026-09-29). It and v0.1.1 are the
  earlier design, which ran its own builder sessions; the design the product
  docs describe is installed from `main`. The README states this as a current
  fact in Run it and Known limitations, and docs/setup.md in Installers and
  the cloud-session row.
- v0.1.1 installed and printed its version but failed at the first thing a user
  did with it; the release smoke workflow (`.github/workflows/smoke.yml`) exists
  for that reason.
- Visibility: the repository is public.
- Demo recording: the README video shows one Claude Code session (Sonnet 5)
  beside `jig tui` on the demo shop, with Opus 5 reviewer subagents. The video
  runs at three times its speed with the waits cut, and stops briefly on each of
  the session's questions and on each sub-step as it starts and ends. The
  person answered the session's two questions with the answers it recommended
  and allowed the shell commands Claude Code asked about; the frames of three,
  which showed a home folder, are cut. The session took 11m 29s. It was
  recorded on 2026-10-28, before ADR 0052, so jig ran the slice's oracle
  itself in it.
- CI: Linux, macOS and Windows legs; a docs-only pull request runs `./lint`.
  Windows is the slowest leg. Undated figures removed from `ci.yml` comments:
  verifydeliver 843 s beside cmd/jig's 852 s in a 1,050-1,110 s step; gitx 61 s
  alone against 149 s in the shared step; the other legs end in about 200 s and
  400 s; ordering the longest package first once saved the Windows step 10%;
  the cache check was 110-210 s of windows-verifydeliver's step.
- `deadcode` v0.39.0 panics building the standard library with Go 1.27.4;
  v0.50.0 is the oldest release measured to run clean, so `ci.yml` pins it.
- `docs/diagrams.md` was drawn from the code at `cc02c78` and checked again at
  `2691036`.

## Open work

1. Cut a release that carries the current design (`.github/workflows/release.yml`,
   `.goreleaser.yaml`), then update README.md's Run it and Known limitations, docs/setup.md's Installers and cloud-session
   row and Known limitations, and the Status above.
2. `jig watch`: not built.
3. Cloud sessions and Remote Control beyond the setup script `jig setup --cloud`
   prints.
4. A live check of every harness but Claude Code; their hook files
   (`internal/setup/testdata/*.golden.*`) are written from documentation.
5. Jira and Linear mirrors beside the GitHub one (`internal/mirror`), and nix
   packaging.
6. A `retro` command that runs the mining `skills/retro/SKILL.md` does by hand.
7. Shrink the list of internal test files exempt from
   `lint.TestNoGlobalStateEditInInternalTests` (`lint/global_state_test.go`)
   until it is empty.
8. Windows CI: the test diets of `cmd/jig` and `e2e`; until they land `cmd/jig`
   bounds the Windows step (`.github/workflows/ci.yml`).
9. ADR 0067, measure and revert: judge it on at least five tickets built wholly
   after it, with an independent PR reader as the yardstick. Figure: the
   reader's medium-or-worse findings per ticket after a clean gate, from 2.1 to
   at most 1.0; reviewed rounds per ticket, median 5 to 1 or 2; reviewer test
   runs per ticket (about 41) should fall. Revert the change's own diff above
   1.5 findings per ticket. Its 2026-11-25 amendment is judged the same way on
   the reader's findings the round did not report: undone first above 1.5, then
   the decision judged on the next five tickets. Removing the probe record is a
   later decision, taken only if the decision is kept.
10. ADR 0036: bring back the parked builder probes (branch
    `parked/builder-probes-and-pinned-text`) only if later runs show the same
    miss on two or more tickets; record review escapes (a finding a later round
    raises in code an earlier round reviewed) to tune reviewer effort and grow
    the review eval corpus, in an ADR of its own; run the rebuilt demo
    review-eval case live (about ten reviewer runs, roughly 5M cache-read
    tokens) when the owner asks.
11. ADR 0009: capture review-eval cases from real tickets into a corpus;
    multi-round drift; a triage that adds a missed finding.
12. ADR 0007: an ask answered like a builder's question (`jig answer`).
13. ADR 0012: find the authoring session when `jig gate` runs from it by the
    session's first record rather than its transcript's mtime.
14. ADR 0030: flush observe-hook journal lines at session end.
15. ADR 0038: one stack-aware derivation for every reader, so the TUI's ticket
    screens show a behind ticket as `jig status` does.
16. ADR 0039: read git's worktree records in process if the git process
    budget asks for it.
17. ADR 0054: workload metrics, a future slot, advice on machine load.
18. ADR 0057: move charts with no issue onto the issue model, one decision per
    chart.
19. ADR 0060: check the squash-case reasoning on the first real shared task,
    and the mirror's link between a shared task's issues and Land's merge
    order; ADR 0061: what the mirror shows of a landing and the order across
    issues.
20. ADR 0063: whether jig's own repo declares a `suite` oracle (the owner's
    call).
21. Re-record the README demo with jig as it is, then drop the demo line from
    README.md's Known limitations and the caveat in `docs/walkthrough.md`.

## Decision backstory

What the ADRs no longer say about who decided, when, and on which run. Each
ADR keeps its decision, evidence and revisions.

- ADR 0007: the gate-reviewer rework replaced an earlier branch (PR #8) that
  put rules in five places.
- ADR 0010: amended by the phases build (merged blockers hold dependents until
  their work has merged; stacked children get restack advice).
- ADR 0012: the `inferred` intent source was planned first and built later.
- ADR 0014 and 0029: the owner decided on 2026-10-05 that demos are recordings
  of the build's end-to-end scenarios; on 2026-10-06 jig's own end-to-end tests
  became the exception that records by stamping pipe writes. The change was
  built in seven steps, each its own PR (format, capture, build-phase
  collection, jig's tests record, publish picks and the reviewer reads, gate
  demo retired, tapes and demo fixture retired); #78 needed a hand fix when a
  prompt changed a VHS tape.
- ADR 0018 and 0024: the owner chose to measure before enforcing; on
  2026-10-06 a Sonnet builder on the store-layout build backgrounded the full
  suite and lost its attempt, the recurrence behind the 0018 amendment.
- ADR 0019 and 0023: the first ticket measured on the Haiku-first staircase
  (2026-10-06) needed three fix rounds, about 3.5M weighted tokens and 95
  minutes of rework; the owner then put the reviewer on the dearest rung.
- ADR 0020 to 0023: their figures came from the first measured run (a build of
  about 200 minutes where `go test` took 143; 9 minutes of every 18 to 22
  minute gate round on a Windows dev machine; a round-3 reviewer rewrote 15
  carried notes for 3 new findings).
- ADR 0026: v0.1 shipped a graphify plane with no caller; on jig's own repo
  (about 400 files) `graphify update .` took 25 to 36 s and a query about 4 s.
- ADR 0027: two principles settled by the owner on 2026-10-05;
  CONTRIBUTING's rule on process-global state came from the first measured run.
- ADR 0030: the owner called the external bridge's design flaw on 2026-10-04;
  #102 made the ground safe (jig mints and claims ids, `internal/repohost`, the
  `trackers:` list) and #84 passed the client's endpoint and token source as
  arguments; the checkpoint-landing amendment was found while recording the
  README demo; one ticket, one PR cut the bridge over.
- ADR 0031: jig's own store was migrated after the ADR's ticket merged: a
  rename map gave its 43 tickets nine area keys and kept every old id as an
  alias, a `pre-v2` tag marks the store as it was, and the v3 step followed;
  each step was a reviewed PR rehearsed on a scratch clone, after twelve stale
  leases of merged tickets were removed; the first sync after the move updated
  the 46 issues in place and created none.
- ADR 0032: the owner confirmed the attach-to-the-harness design on
  2026-10-23.
- ADR 0033: the first run of a whole ticket, brief to pull request, in one
  session, found a reviewer started in the background, a planner that made a
  ticket's folder by hand and a reviewer that edited the clone it read; the
  intake skill was trimmed to fit the 6000-byte lint.
- ADR 0034: the owner's rule of 2026-10-26 that jig runs no context tool for
  the agent.
- ADR 0035: on 2026-10-27 the owner ruled that a start-to-finish run goes on
  to the next phase without a prompt, not that it decides for the person.
- ADR 0036: a reach step added on 2026-11-22 (#530) was taken out on
  2026-11-24 after the next chart run. The demo shop's PRs #24 and #26 held the
  `cart.Total` gap; #24 took three rounds and #26 shipped the gap.
- ADR 0037: on 2026-10-29 the owner walked a harness session beside `jig tui`
  in a six-frame mockup and approved the chart-run shape; the detail panel
  (2026-11-02) and the drafter and publisher subagents (2026-11-03) followed,
  open questions taken at the recommended answers. A main session had run out
  of context once in publish work after spending it on seven briefs.
- ADR 0042: a chart run on 2026-11-02 built seven tickets with sh-quoted
  oracles; every one failed `jig verify` on Windows (cmd reads `|` as a pipe)
  and was verified only because the session put an sh-forwarding stand-in for
  cmd.exe first on PATH.
- ADR 0007: its three founding ideas (incremental rounds, mechanical bundling,
  human judgment at one seam) came from earlier review work.
- ADR 0030: the handoff from the bridge program was to be confirmed by the
  first real sync afterward reporting zero changes and no drift when the two
  agree.
- ADR 0035: the README demo once ran a single prompt that asked both for a
  start-to-finish run and to go with the session's recommendations; it was
  re-recorded without recommendations so the person is seen answering.
- ADR 0036: the motivating miss came from two demo-shop pull requests with the
  same `cart.Total` fix, where round-1 and round-2 reviewers missed the
  quantity-factor gap; a third round with seven mutants ran in 2m05s, the
  cheapest of five rounds (the others took 1m38s to 2m55s).
- ADR 0037: walking a harness session beside `jig tui` surfaced its four gaps;
  ADR 0038's three further gaps showed up while finishing the stacked-child
  work it describes.
- ADR 0044: whether hooks can tell a nested subagent apart was settled by the
  live end-to-end test `TestHooksLiveNested` before the decision.
- ADR 0044 and 0045: the review of #213 found two first-version bugs (only the
  latest claimer held a claim; a stacked pair was relisted after a clean parent
  round). 0044's nested-builder test passed on Claude Code 2.1.232. On
  2026-11-08 `jig depend` began writing `blocked_by` after graduation.
- ADR 0046: on 2026-11-04 the owner asked for review independence to be
  recorded, not enforced; #198 (a headless session per round) was closed
  unmerged, its ADR draft numbered 0043, which is why no ADR 0043 exists.
- ADR 0047: on 2026-11-05 the owner said the launch question after a chart
  verdict was asked too often.
- ADR 0049: trimming skills to the cap dropped rules twice in one run.
- ADR 0055 and 0056: jig's own declaration (only `test:` and an unread
  `light:`) was deleted; `BUILT_COMMITS_MISSING` was renamed from
  `BUILD_LEASE_MISSING`.
- ADR 0057: the store held 205 tickets when the issue model was added.
- ADR 0067: the first measured evidence was 3,050 probes over 83 rounds.

## Sources from agent tooling

- ADR 0049 keeps, as evidence for the skill size cap, the instruction-file
  limits other harnesses publish (Cursor, Windsurf, Codex, Copilot code
  review); they were read from those products' docs and are not kept current.

## Removed wording, verbatim

Kept so the original text can be found without digging through git history.
Relative links in the quotes are rewritten to resolve from this file.
Every entry was moved on 2026-12-08, when these notes were made.

### README.md
- 2026-12-08, release status, rewritten as current fact: "No release carries this design yet (v0.1.x is the earlier one, which ran its own builder sessions), so install from `main`, with Go 1.27.4 or newer:"
- 2026-12-08, release status, rewritten as current fact: "Once a release has it, the installers need no Go toolchain: they verify the release checksum and install to a user directory."
- 2026-12-08, release status, rewritten as current fact: "the script installs the latest release, so it works once a release carries this design"
- 2026-12-08, backstory wording, rewritten as what each ADR decides: "[ADR 0032](../../docs/adr/0032-jig-attaches-to-the-harness.md) is the one behind this design, and [ADR 0033](../../docs/adr/0033-phases-are-asked-for-by-prompt.md) the one behind asking for a phase by prompt."
- 2026-12-08, open work, replaced by Known limitations: "## Roadmap

Not built yet: `jig watch`, cloud sessions and Remote Control beyond the printed setup script, and a live check of any harness but Claude Code. Further out: Jira and Linear mirrors and nix packaging."
- 2026-12-08, demo production notes, rewritten as a "Demo:" description: "On the left, one Claude Code session (Sonnet 5) works on a small shop project; on the right, `jig tui` opens the ticket as soon as the session creates it and follows it from its brief to its pull request. The video runs at three times its speed with the waits cut, and stops briefly on each of the session's questions and on each sub-step as it starts and ends. The person typed one prompt that names no ticket, answered the session's two questions with the answers it recommended, and allowed the shell commands Claude Code asked about (the frames of three, which showed a home folder, are cut); the session took 11m 29s:"
### CONTEXT.md
- 2026-12-08, change history: "no `kind` reads as a task, so every ticket recorded before the field is one."
- 2026-12-08, change history: "it has a brief, slices and a pull request, as every ticket had before kinds."
- 2026-12-08, history of an older worker, rewritten as a current reader fact: "A `verify-pending` or `verify-spawned` line is an old worker's history that a reader skips and never reads as work in flight."
- 2026-12-08, retired design: "ADR 0014's gate demo session, which dispatched a model after a clean reviewer round to make the media, is retired (ADR 0029)."
- 2026-12-08, old records: "(a round an older jig recorded `not-independent` still is not)"
- 2026-12-08, legacy framing: "A chart with no `issue:` is a legacy chart: it validates and graduates as it always did and its tickets read as tasks with no parent."
- 2026-12-08, legacy framing: "A ticket of a legacy chart or of no chart has none, and reads as it always did;"
- 2026-12-08, time-bound "Today's": "Today's one mirror projects every ticket and chart onto a GitHub"
- 2026-12-08, time-bound "today": "Claude Code today; Codex, Gemini CLI, Cursor, GitHub Copilot and OpenCode by the same floor."
- 2026-12-08, claim the code no longer backs (review eval removed): "Every decision is recorded and becomes eval gold."
- 2026-12-08, history word: "The others' writer branches and the legacy main are merged read-only"
- 2026-12-08, wording: "the fleet frontier lists the queued slice"

### ARCHITECTURE.md
- 2026-12-08, retired design, history table: "Before the digester, `jig run` (and `jig solve`, which chained run, gate and publish) was the second and third stage."
- 2026-12-08, retired design, the Dispatched (retired) column and path section (kept: Attached column as a plain table): "**The path it replaced.** Before the digester, `jig run` (and `jig solve`, which chained run, gate and publish) was the second and third stage. The two paths side by side:

| Stage | Dispatched (retired) | Attached |
|---|---|---|
| build | `jig run` handed each queued, unblocked slice to a build session jig started in a lease, with a `slice.json`, a permission box and a model chosen by a staircase, and read back a `result.json` | the session is the person's own; it takes a slice with `jig claim`, pulls what it needs with `jig context`, builds in its own clone and commits with a `Jig-Slice:` trailer |
| green | the oracle ran when the builder reported green, in the lease, and a red run resumed the same session | the builder runs `jig verify` in its own worktree, in the foreground: the oracle runs there and the run is recorded, and a red run is a record the session reads at its next turn |
| gate | jig launched a reviewer session on the dearest rung, an intent summarizer first, and prompted for triage | `jig gate` opens a recorded round; any fresh-context agent reports it; independence is recorded from who built, not enforced |
| publish | reconciled, revalidated, wrote the memorize commit and squashed on the branch, launched a pick session, then pushed | pushes the reviewed head unchanged, or only renders the body, or records a PR; the demo is a picks file |

Every branch is now built outside jig, so there is no separate entry for one: `jig claim` records the branch the work is on when it names no ticket ([A ticket's branch](../../ARCHITECTURE.md#a-tickets-branch)), and `jig gate <ticket> --branch <name>` still adopts a branch for a ticket that has no brief and no slices at all, which `publish` then pushes as it is. See [A ticket's branch](../../ARCHITECTURE.md#a-tickets-branch) and [Publish](../../ARCHITECTURE.md#publish)."
- 2026-12-08, old journal: "(an older journal wrote the round on it)"
- 2026-12-08, old ledger lines: "and, in a ledger an older jig wrote, `verify-spawned`, which nothing reads (a ledger written before ADR 0034 may also hold `graph` lines, which nothing reads)."
- 2026-12-08, old ledger lines: "and a line an older jig wrote that names none is on none"
- 2026-12-08, old journal: "(an older journal wrote it on a `verify-pending` line)"
- 2026-12-08, old records: "(an older jig also wrote a `lease`, read as nothing)"
- 2026-12-08, change history: "write, as before, and now also after a checkpoint's pull"
- 2026-12-08, change history: "(which only ever fed publish's now-gone route step)"
- 2026-12-08, retired bridge: "replacing a bridge program that used to run outside jig and could not run while jig used the store."
- 2026-12-08, retired bridge: "(adopted from the bridge, which never kept one)"
- 2026-12-08, earlier jig: "(the directory an earlier jig kept leases in, read only by `migrate.CheckNoLeases`)"
- 2026-12-08, retired build sessions: "The request keeps the disk-only contract of the build sessions it once sat beside."
- 2026-12-08, old records: "A draft of a part jig no longer takes, which an older jig drafted into a round still open, is left out and the round still closes."
- 2026-12-08, old records: "A round's `findings.yaml` that an older jig wrote may hold keys of the work list that jig kept then; they are ignored."
- 2026-12-08, old records: "A line or report an older jig wrote has none."
- 2026-12-08, old records: "(`ReadRounds` reconstructs it from the round before only for a round an older jig recorded)"
- 2026-12-08, old records: "which a round an older jig recorded `not-independent` still is."
- 2026-12-08, change history: "Triage has no prompts any more:"
- 2026-12-08, old tickets, rewritten as current fact: "(an older ticket derives it on read, and recording a branch writes it)"
- 2026-12-08, change history: "`jig/<id>` is no longer produced anywhere, and a branch led by it still binds to its ticket."
- 2026-12-08, older jig naming, rewritten generally: "so an older jig refuses a ticket that has `slug:` (`TICKET_RECORD_INVALID`, help: upgrade jig)."
- 2026-12-08, earlier jig leases, rewritten: "the pool of leases an earlier jig kept under the jig home is left alone, and its build leases, which can hold work nobody pushed, still refuse a store migration that would rename their tickets (`migrate.CheckNoLeases`)."
- 2026-12-08, old publish: "an extra entry of the ticket that an older publish appended is dropped"
- 2026-12-08, time-bound: "(Claude Code today; Codex, Gemini CLI, Cursor, GitHub Copilot and OpenCode by the same floor)"
- 2026-12-08, backstory of a removed stage: "The stages after the digester:"
- 2026-12-08, false claim + time-bound: "the verifier is a separate process started by git or by a hook, and the store on disk and the machine ledger are the entire interface between them and the session. That's [ADR 0004](../../docs/adr/0004-disk-only-pipeline-seam.md) made literal, and deliberate: any of them is splittable into its own binary later with a `git mv`, no refactor required."
- 2026-12-08, history framing: "with none, every word is read as it was before refs."
- 2026-12-08, time-bound: "(the mirror still writes one for a chart with no issue)"
- 2026-12-08, wording ("fleet frontier" read as the removed package): "carries the same rule to the fleet frontier, which offers its queued slices"
- 2026-12-08, history framing: "a legacy chart has none of these keys."
- 2026-12-08, stale ledger claim: "`verify-spawned`, which nothing reads."
- 2026-12-08, history: " (they once floored a builder's model to the dearest rung)"
- 2026-12-08, history/time-bound: "Nothing in the binary reads the declared invariants today. They floored a dispatch's model rung to the dearest model while jig chose models ([ADR 0019](../../docs/adr/0019-builders-open-on-sonnet-and-climb-on-failure.md)); with the staircase gone from the binary ([ADR 0032](../../docs/adr/0032-jig-attaches-to-the-harness.md)) the list is still validated and `Manifest.MatchesInvariant` still answers, so existing manifests keep loading and a later check can use it."
- 2026-12-08, history: "The first layout kept the link at `65` and the record beside it as `65.yaml`; a record there is read as a fallback where its folder has none, and the next sync moves it into the folder (`Store.MoveFlatTrackerRecords`) and replaces the old link, with no schema bump because both layouts read the tree." and "a record still in `<ticket>/tracker/github.yaml` or `charts/<name>/github.yaml`, where the mirror first kept them,"
- 2026-12-08, history: "Every approval recorded before illustrations existed keeps its hash and stays current."
- 2026-12-08, history framing: "so a jig that predates `closed:` refuses"
- 2026-12-08, history: "which is what every store was and is untouched"
- 2026-12-08, time-bound: "A v2 store is a first-class citizen until its owner migrates it; the test fixture is pinned to write v2 on purpose"
- 2026-12-08, history of removed keys' reads: "A schema-2 `project.yaml` refuses the two keys `jig store migrate` rewrites away: `ticket_format` (keys:' predecessor) and `tracker:` (`trackers:`'s predecessor, including its one old legal value, `tracker: local`) - both the reads that once made sense of them are gone, so a schema-1 store still carrying either loads untouched by `project.Load`"
- 2026-12-08, time-bound "still": "are still accepted and validated (...), so an existing configuration keeps loading"
- 2026-12-08, "today", bridge history: "is the one GitHub client today, a thin GraphQL wrapper (`internal/mirror/github/client.go`) over the mutations and queries the bridge proved,"
- 2026-12-08, bridge/cutover episode: "match the bridge's own output byte for byte, so the cutover changes nothing already on the board."
- 2026-12-08, bridge history: "in the bridge's own shape" (record paragraph and module table)
- 2026-12-08, cutover episode: "- the cutover's own critical path -"
- 2026-12-08, "is not built" (time-bound): "(moving issues to a new repo is not built)"
- 2026-12-08, build-doc reference with no reader value: "- the second of the two places brief.md names."
- 2026-12-08, history of record location: "(moved there from the old per-ticket places)"
- 2026-12-08, removed-package history: "no model summarizes it, so the summarizer dispatch, its scratch directory and its restore of the lease went with the dispatch path."
- 2026-12-08, history framing "no longer": "A draft of a kind jig no longer takes, such as a skip,"
- 2026-12-08, history of harness: "Claude Code 2.1.277 removed TaskOutput"; "(Task in older versions)"
- 2026-12-08, time-bound "still": "jig's long-lived repos still get upkeep:"
- 2026-12-08, one-time measurement: "(a Windows runner pays ten to thirty times a Linux one for each)"
- 2026-12-08, history word "legacy": "merges every other writer branch and the legacy main"
- 2026-12-08, time-bound "later": "the seam a later suite precondition fills."
- 2026-12-08, removed-package reference: "recorded as the frontier recorded a builder's green run"
- 2026-12-08, module table, entry points the code no longer has: "`Main`" (cmd/jig), "`KeptFor`" (gitx), "`Pending`" (journal), "`FindPullRequests`" (mirror), "`Run`" (observe); stale constant: "within one minute" (`liveWindow`)

### docs/diagrams.md
- 2026-12-08, build status: "Each diagram was drawn from the code at `cc02c78` and checked again at `2691036`."
### .github/CONTRIBUTING.md
- 2026-12-08, open work framing: "enforces this as a ratchet; a debt list names the files that may still offend today, and only shrinks as offenders are fixed."
### .github/workflows/ci.yml
- 2026-12-08, tooling history: "The list was first measured with deadcode@v0.39.0 ./cmd/jig, which panics building the standard library for linux with this Go (go.mod's, 1.27.4); v0.50.0 is the oldest release measured to run clean on it, and prints the same list on linux, darwin and windows."
- 2026-12-08, timing history: "Putting the longest-running package first once saved the Windows step 10%, but that package, verifydeliver, is the one that leg now skips, and the other legs end in about 200 s and 400 s, far under Windows."
- 2026-12-08, timing measurement: "That check was 110-210 s of windows-verifydeliver's step."
- 2026-12-08, timing figures and in-flight work: "It is one of the leg's two longest (843 s, beside cmd/jig's 852 s, in a step of 1,050-1,110 s) and the floor once the in-flight diets of cmd/jig and e2e land; until then cmd/jig bounds the step and the saving does not show. A package alone on the runner runs faster than inside a shared step (gitx: 61 s alone, 149 s in the full step)."
### .github/workflows/smoke.yml
- 2026-12-08, release history: "v0.1.1 did."
### skills/retro/SKILL.md
- 2026-12-08, open work: "The `retro` binary verb (running this mining as one command) is deferred: v0.2. Until then, this skill performs the mining by hand."



### docs/adr/0007-gate-reviewer-owns-bookkeeping-not-judgment.md
- 2026-12-08, amendment narration (deferred item done): "the deferred "oracle written specifically for the finding" is done: a finding names the literal command"
- 2026-12-08, PR id and build story: "An earlier branch (PR #8) kept that vocabulary but replaced the mechanism with rules in five places:"
- 2026-12-08, PR id: "What stayed unchanged from PR #8:"
- 2026-12-08, pending plan (later eval rework): "so a later eval rework replaces it with a single generic matcher"
- 2026-12-08, pending status: "What this buys an unattended run at this stage is a stop, not a park:"
- 2026-12-08, pending status: "An ask is deliberately not yet a parked question in the builder's sense, with a `questions.yaml` entry and an `--answer` that clears it; that is its own change, and nothing here should be read as claiming it already ships."
- 2026-12-08, later/follow-up framing: "Six more places were considered and left for later, each recorded so a later PR doesn't have to re-derive why:"
- 2026-12-08, pending plan (revisit once headless runs): "Stronger evidence, but it only works for the headless backend; revisit once headless runs for real."
- 2026-12-08, pending plan ('for now'): "Proving a fix red-then-green** with an oracle written specifically for the finding. For now, the next round's review of that file stands in as the proof."
- 2026-12-08, deferred framing: "deferred until a real diff actually needs them."
- 2026-12-08, follow-up framing: "so it gets its own follow-up rather than riding along with this one."
- 2026-12-08, origin backstory: "carried in from earlier review work"
- 2026-12-08, ticket-referential "this rework": "This rework replaces every one of them"
- 2026-12-08, time-bound "until": "Not part of the original design: the next round's review of that file stood in as the proof, until the amendment above."

### docs/adr/0008-headless-permission-model.md
- 2026-12-08, status remark (today): "or documents the gap, as `herdr` does today."
- 2026-12-08, pending plan (future change): "is the fix for the rest, a separate future change, not a bigger denylist."
- 2026-12-08, time-bound "now" (3 spots): "`CLAUDE.md` is now read from", "is now denied outright instead of let through by the previous fail-open default", "the session bound now says"

### docs/adr/0009-review-eval-structural-gold.md
- 2026-12-08, build story (ported corpus): "The five cases ported from the earlier corpus kept their code, but `clean`, `loopvar-trap` and `tenant-leak` lost sentences that gave the reviewer the verdict: a brief saying the diff is correct, a brief explaining the rule the trap tests, and a comment arguing the trap is safe. A case must not tell the reviewer what it is testing, so this is a deliberate content change, not only a translation to the new gold shape."
- 2026-12-08, pending plan (left for later): "and free-running drift is left for later."
- 2026-12-08, deferred/own-change framing: "Deferred, each recorded so later work does not have to re-derive why:  - **Capturing cases from real tickets into a corpus.** Today's cases are   hand-built; growing the corpus from what a real reviewer actually missed   or invented on a real ticket is its own change, and probably belongs   outside this repo rather than in it."
- 2026-12-08, pending plan (not yet): "way is a real thing a good review process could do; jig's triage does   not do it yet."
- 2026-12-08, historical code narration: "the four unexported helpers `gate.go` used to wire together inline" and "`Gate` itself now calls `FoldBefore`"
- 2026-12-08, earlier-default narration: "the earlier default returned the cheapest rung itself, only what `Gate` picks before any builder has dispatched, the wrong default once a ticket has slices."

### docs/adr/0010-ticket-dependencies-live-on-the-ticket.md
- 2026-12-08, jig build name: "**Amended by the phases build**:"
- 2026-12-08, pending plan (later enforcement): "Enforcing this is out of scope for this ticket - today nothing stops a stacked child from starting early - but the dependency's own kind is defined now so that the later enforcement has one clear rule to implement rather than inventing one against whatever trackers happen to expose by then."

### docs/adr/0011-the-store-runs-git-in-process.md
- 2026-12-08, time-bound "now"/"as before": "which jig now writes into", "keeps the git program, as before."

### docs/adr/0012-intent-provenance.md
- 2026-12-08, status (planned, not yet built): "A later source, `"inferred"` (a planned addition, not yet built: reading Claude Code transcripts for a file-overlap match), is a hint rather than binding:"
- 2026-12-08, status (later addition not free): "What that later addition brings: a fourth source, `"inferred"`, from a summarizer session reading local Claude Code transcripts for a file-overlap match with this round's own scope diff, dispatched only when no intent is already recorded. It is a hint, not binding, and it still goes through `intent.md` - the same file, a different source value. `resolveIntent` accepts only the source values jig itself ever records to `intent.md` - today, only `"explicit"` - and refuses anything else with `INTENT_INVALID_SOURCE`, so this later addition is not free: landing it means adding `"inferred"` to that accepted set, the one place the precedence's own source check lives, not a change to the precedence itself."
- 2026-12-08, build status heading: "## Amendment: inference is built"
- 2026-12-08, build status: "`"inferred"` now exists, in `internal/intent` plus `internal/verifydeliver/intent_infer.go`. It runs where the earlier text above already said it would need to: the reviewer source"
- 2026-12-08, build narration (a new function): "through a new `verifydeliver.operatorClone`"
- 2026-12-08, open work (tracked separately): "is a known gap of that shared restore, tracked separately from this inference, which neither adds to it nor closes it."
- 2026-12-08, open work (a follow-up): "would keep it; a follow-up."

### docs/adr/0013-a-ticket-branch-is-recorded.md
- 2026-12-08, build narration (removed notes directory): "The retrieval notes were a per-ticket file kept in the repository so a later session could skip a search. Publish now commits nothing on the branch: the memorize commit above no longer exists, the notes' directory is removed from the repository, and origin's branch is exactly the reviewed head."
- 2026-12-08, version-bound wording: "A ticket of this version whose green claims all failed verification", "since only this version adopts."
- 2026-12-08, past-behavior narration: "`pool.Acquire` kept an existing local branch as it was, so a lease of a branch that someone else keeps pushing to fell behind and stayed there."

### docs/adr/0014-demo-session-at-the-gate.md
- 2026-12-08, open work (follow-up): "that summary. Keeping an env class up for a demo is a follow-up."
- 2026-12-08, who decided: "The owner's decision draws that line at the render"
- 2026-12-08, backstory (gate finding): "unrewritten rather than fixing it. A gate finding showed that reference form is exactly the one `gh` does not reliably rewrite - a bare path - so every published body, images included, carried dead relative"
- 2026-12-08, build narration (build-time call): "This reverses the build-time call that publish"
- 2026-12-08, time-bound "now": "`renderDemoSection` now renders"
- 2026-12-08, dangling "This fixture's": "This fixture's own `gh` stub"

### docs/adr/0015-gate-fix-budget-and-risk-floor.md
- 2026-12-08, backstory (earlier incident): "An earlier incident (not in this repo) showed 8 gate rounds on low-risk findings   alone,"
- 2026-12-08, time-bound "today/now" (4 spots): "keeps today's id", "does today.", "which now carries", "`findings.yaml` now carries"

### docs/adr/0018-builders-test-narrowly.md
- 2026-12-08, jig-own measurement: "jig's own slowest package takes about 9 minutes on a Windows dev machine,"
- 2026-12-08, date in heading: "## Amendment: no background shell runs (2026-10-06)"
- 2026-12-08, build run, who decided: "On a store-layout build, a Sonnet builder ran the full suite with the shell's background option and ended its turn "waiting for the notification": nothing was committed and the attempt was lost. The owner had chosen to measure before guarding shell calls (ADR 0024); this is the recurrence that decision waited for."
- 2026-12-08, one run's model: "A Sonnet builder ran"
- 2026-12-08, time-bound "now": "`--settings` env now also sets"

### docs/adr/0019-builders-open-on-sonnet-and-climb-on-failure.md
- 2026-12-08, date, first-ticket backstory: "The first ticket measured on this (2026-10-06) paid for that order:"
- 2026-12-08, first measured run: "to Opus, the first measured run's by its second slice."
- 2026-12-08, who decided, pending work: "The owner has decided the reviewer runs on the dearest rung every round, with independence coming from its fresh read-only session; that change belongs to the reviewer work that follows. Superseded for the reviewer by [ADR 0023]"

### docs/adr/0020-jig-runs-the-slice-oracle-at-green.md
- 2026-12-08, first measured run: "The first measured run's builders ran a whole package"
- 2026-12-08, change-history, follow-up: "Every green slice now costs one oracle run by jig, where builders used to spend several. In jig's own suite, the frontier's tests take the oracle through `frontier.Deps.Oracle`. Tests that are not about the oracle hand in one that passes, which is what they had before this change. The oracle tests use the real one. Measured alone on the Windows dev machine, the frontier package went from 226 s to 357 s with the real oracle everywhere, and to 265 s with the stub (about 25 s of that is the new oracle tests). The CLI's end-to-end tests run the real binary, so each green slice there runs the fixture's oracle once more. The gate reusing a pass recorded for the same tree, instead of rerunning its oracles, is the follow-up that pays that back."

### docs/adr/0021-the-gate-reuses-an-oracle-pass-on-the-same-tree.md
- 2026-12-08, first measured run: "In the first measured run that rerun was about 9 minutes of every 18 to 22 minute gate round on the Windows dev machine."

### docs/adr/0022-the-reviewer-confirms-an-unchanged-finding-by-id.md
- 2026-12-08, first measured run: "In the first measured run's third round the reviewer"

### docs/adr/0023-the-reviewer-runs-on-the-dearest-rung-and-builds-and-reviews-get-an-effort.md
- 2026-12-08, first measured run: "that gave the first measured run a Sonnet reviewer"
- 2026-12-08, later measured run: "a later measured run's builder spent 863 s"

### docs/adr/0024-builders-are-told-how-long-the-oracle-took.md
- 2026-12-08, jig-own repo measurement: "On jig's own repo the suite takes 10 to 15 minutes on the Windows dev machine."
- 2026-12-08, who decided, run story: "The owner chose to measure before enforcing anything: a measured Sonnet builder made 59 shell calls without setting its own timeout or backgrounding one, so no guard on shell calls is added here. The duration ships as context. (The guard came later, when a Sonnet builder on another run backgrounded the full suite and lost its attempt: ADR 0018's amendment turns background shell runs off in headless sessions.)"

### docs/adr/0025-a-builder-reads-what-earlier-slices-built.md
- 2026-12-08, measured run id: "One measured run's builder spent its first ten minutes"

### docs/adr/0026-a-code-graph-gives-the-builder-its-starting-points.md
- 2026-12-08, measured run id: "a measured run's builder spent its first ten minutes"
- 2026-12-08, change-history (shipped in v0.1): "jig shipped a graphify plane in v0.1 (an interface,"
- 2026-12-08, jig-own repo, internal slice id: "On jig's own repo (about 400 files) on the Windows dev machine, `graphify update .` takes 25 to 36 s and a query about 4 s, and the query for 6h's goal put `ApplyRound`, `findings.go`, `review.go`, `gate.go` and revieweval's runner first."
- 2026-12-08, build-infrastructure remark: " nothing fails. jig's own CI needs no Python."
- 2026-12-08, pending plan (later uses): "are later uses of the same plane."

### docs/adr/0027-jigs-testing-method-and-what-a-project-owns.md
- 2026-12-08, who decided, date: "Two principles the owner settled on 2026-10-05 had no home,"
- 2026-12-08, date: "(ADR 0029), decided 2026-10-05; ADR 0014's"
- 2026-12-08, run reference, stale example: "Example: jig's own CONTRIBUTING rule that no test in `internal/` edits process-global state, from the first measured run, and jig's own `test` oracle with its longer timeout."
- 2026-12-08, run reference: "Example: the build-speed run's verifydeliver-first diet."

### docs/adr/0028-jig-mints-and-claims-every-ticket-id.md
- 2026-12-08, build narration (no command yet): "field is; no command in this ticket renames a ticket or writes a real one - only a test does, standing in for the migration that will."

### docs/adr/0029-demos-are-recordings-of-the-builds-end-to-end-scenarios.md
- 2026-12-08, PR id, who decided, date: "(#78 needed a hand fix), and the demo session re-does by hand what the end-to-end tests already drive. The owner settled a different source on 2026-10-05: the demo is"
- 2026-12-08, jig-own build remark: " (ADR 0027's chain per critical path). For jig's own repo, its end-to-end tests are the scenarios."
- 2026-12-08, removed-file narration: "CI records nothing, so the VHS tapes and `demo.yml` go."
- 2026-12-08, who decided, date: "jig's own end-to-end tests are the exception (owner, 2026-10-06): they record by stamping each write to the pipes they already read."
- 2026-12-08, pull-request wording (the numbered parts stay in the ADR as "## Parts"; only "Each step is its own pull request" and the heading's build framing were removed), original: "## Built in steps  Each step is its own pull request. ADR 0014's demo session stood until step 6 and the tapes until step 7: 1. The recording format and its SVG rendering (`internal/termrec`). 2. Capture: a pseudo-terminal recorder, and the pipe-stamping one jig's own tests use. 3. Build-phase collection: jig's oracle run at a builder's green gives the scenarios a directory to record into, verifies what they wrote, and records the manifest with the commit. 4. jig's own end-to-end tests record. 5. Publish picks the recordings and composes the flows (5a); the reviewer reads them as evidence (5b). 6. The gate demo session is retired: `jig gate --no-demo` (and `jig solve`'s), `Dispatch.ExtraWriteDir`, the gate-demo dispatch, `demo.yaml`, the gate report's demo rows and publish's fallback to a recorded demo go, and a pull request has a `## Demo` section only from a pick. That breaks the `--no-demo` flag: a script that passes it fails on an unknown flag. 7. The tapes, `demo/fixture` and `demo.yml` are retired."

### docs/adr/0030-jig-mirrors-the-store-onto-github-from-inside-every-command.md
- 2026-12-08, who decided, date, PR id, build change story: "board at all - a design flaw, by the owner's own call (2026-10-04). An earlier change (develdeco/jig#102) made the ground safe to build this on: jig mints and claims every ticket id itself (ADR 0028), the tracker package is gone, pull requests come from `internal/repohost`, and `project.yaml`'s `trackers:` list replaces the single `tracker:` key."
- 2026-12-08, cutover narration: "settled. One ticket, one pull request cuts the bridge over in one piece, since the two could never both write the same issues at once."
- 2026-12-08, PR/issue id: "- no environment variable redirects either, per `develdeco/jig#84`), so"
- 2026-12-08, pending layout plan: "## Until the store's layout moves, the mirror keeps the bridge's shape  The rest of the store layout comes after this one (area-key ids, `tickets/<id>/`, the tracker tree); until then, the mirror keeps its records exactly where the bridge kept them - `<ticket>/tracker/github.yaml`, `charts/<name>/github.yaml`, in the bridge's own keys - so the bridge's records are adopted as they are rather than migrated, and a later ticket's layout change carries the mirror along rather than this one reaching ahead of it."
- 2026-12-08, cutover narration: "the critical path the cutover itself depends on ("
- 2026-12-08, cutover narration: "`jig trackers sync` instead; the cutover and a store migration each run one   full `jig trackers sync` rather than waiting out the backlog."
- 2026-12-08, cutover narration: "- This supersedes the bridge program as this project's GitHub mirror, in   one cutover: the bridge's own `tracker/github.yaml` is deleted once   `trackers:` names the same repo and project, and the first real sync   afterward reports zero changes and no drift when the two agree, which is   how the operator confirms the handoff."
- 2026-12-08, stale location: "- A record is `<ticket>/tracker/github.yaml` or `charts/<name>/github.yaml`   with `repo`, `issue` and `node_id`, and a `synced:` block"
- 2026-12-08, backstory (README demo run): "Recording the README demo against a store with an origin and a mirror found the gap in "goes in with the next checkpoint's commit": `jig publish --pr` is"
- 2026-12-08, pending (not built): "would remove that wait; it is not built."
- 2026-12-08, one-time handoff procedure of jig's own migration: ", and the first real sync afterward reports\n  zero changes and no drift when the two agree, which is how the operator\n  confirms the handoff."

### docs/adr/0031-store-layout-v2-and-its-migration.md
- 2026-12-08, build narration (earlier slice of this ticket): "Both landed with an area key on every id (ADR 0028's `ticket_format` replaced by `keys:`, an earlier slice of this same ticket): an id"
- 2026-12-08, migrating jig's own store (pending): " jig's own store's migration - the owner's rename map and the rehearsal-then-cutover procedure - runs after this ticket merges, using the command this ADR describes."
- 2026-12-08, migrating jig's own store (done): "## Amendment: jig's own store was migrated  The last paragraph above said jig's own store would be migrated after this ticket merged. It was: the owner's rename map gave its 43 tickets nine area keys and kept every old id as an alias, a `pre-v2` tag marks the store as it was, and the v3 step followed. Each step was a reviewed pull request of its own, rehearsed first on a scratch clone, after the twelve stale leases of merged tickets (which the migration refuses to move past) were removed. The first sync after the move updated the 46 issues in place and created none.  "
- 2026-12-08, migrating jig's own store: "so after jig's own store migrated they named ids that no longer existed"

### docs/adr/0032-jig-attaches-to-the-harness.md
- 2026-12-08, stale present tense (the eval and `internal/session` are removed): "The reviewer evaluation (ADR 0009) still launches reviewers on `internal/session`, and the binary links none of that code (`lint TestCLIDoesNotLinkSession`)."
- 2026-12-08, who decided, date: "The owner's design for attaching jig to the harness (confirmed 2026-10-23) settles it the other way:"
- 2026-12-08, status (not built): "jig counts only its own run: counting the session's own is not built."
- 2026-12-08, chart/build status: "## Not built  These were named in the chart and no ticket of the build carries them:  - `jig watch`, a fog item. - Counting the session's own run of the oracle; the `source` field on the `oracle` line stays for it. - Cloud sessions and Remote Control (local first; `jig setup --cloud` only prints an environment script), multi-repo v2 stores in `jig store migrate`, and a live check of any harness but Claude Code (the other adapters and hook files are read from each vendor's documentation and pinned by golden files)."
- 2026-12-08, pending (deferred): "the deferred "files the reviewer opened" evidence becomes available"
- 2026-12-08, build status: "The ledger half is built for tickets whose sessions ran hooks,"
- 2026-12-08, build narration: "Where the build landed differently from this map:"
- 2026-12-08, build status: "A session stating its intent at claim is not built."
- 2026-12-08, build narration: "for what the build changed in them;"
- 2026-12-08, time-bound ("today"): "(Claude Code today; Codex"  -> "(Claude Code; Codex"

### docs/adr/0033-phases-are-asked-for-by-prompt.md
- 2026-12-08, first-run backstory: "The first run of a whole ticket, brief to pull request, in one session, found the rest:"
- 2026-12-08, who asked: "The owner asked for four things: phases that run"
- 2026-12-08, change-history: "The Stop hook's publish note became a next-phase note: it keeps its old rule (a clean round, a person's approval of the reviewed head, not yet published) and gained a review note, and the review note is for an unattended session only."
- 2026-12-08, change-history: "`jig next <T>` gained `phase`, `ready` and `prompt`"
- 2026-12-08, build narration: " The intake skill had to be trimmed to make room."

### docs/adr/0034-jig-advises-context-and-runs-no-context-tool.md
- 2026-12-08, who decided, date: "The owner's rule (2026-10-26): jig does not run"
- 2026-12-08, pending (not built): "which ADR 0026 named as later uses of the plane, are not built:"
- 2026-12-08, change-history: "The ledger no longer records which starting points a session was handed. Nothing read that record."
- 2026-12-08, time-bound ("Today"): "Today, when a store's config" -> "Under ADR 0032, when a store's config"

### docs/adr/0035-start-to-finish-and-recommendations-are-separate.md
- 2026-12-08, owner attribution and date: "The owner's rule (2026-10-27): running from start to finish means"
- 2026-12-08, README recording production narration: "The README's recording read \"Take SHOP-1 from brief to PR ... go with your recommendations, then build it, review it and publish it\", so the one run showed both at once, and a prompt that only named the phases already gave the publish away."
- 2026-12-08, recording narration: "and in the recording it looks like the person answering them"
- 2026-12-08, recording narration: "- The README's recording asks without recommendations, so the session's questions and the approvals show the person answering them."

### docs/adr/0036-the-reviewer-probes-the-critical-paths-and-jig-keeps-the-probes.md
- 2026-12-08, dates and PR number in amendment: "**Amended 2026-11-24:** the reach step added on 2026-11-22 (develdeco/jig#530: before probing, every round listed what the change reaches past the code it alters, and read it) was tried and taken out. On the next chart run, five tickets took 6 to 11 rounds, and the rounds after the first found 29 new medium findings, against 6 across the 14 tickets reviewed before it."
- 2026-12-08, date in prose: "**Amended 2026-11-18:** a probe's"
- 2026-12-08, demo PR numbers: "In jig-demo-shop's PRs #24 and #26 the same fix to `cart.Total`"
- 2026-12-08, demo PR numbers in evidence bullets: "#24's went on to the quantity factor and found the gap, so #24 took three rounds. #26's stopped there and went clean, so #26 was published with the gap." and "#24's round 3 checked seven mutants,"
- 2026-12-08, build-state size figure: " and is at 5523 bytes, so existing text is shortened to fit."
- 2026-12-08, not-yet-measured note: "; not measured yet."
- 2026-12-08, demo PR numbers: " (#24's round-2 verdict to its round-3 clean), 32 to 35 minutes in an earlier measured ticket"
- 2026-12-08, pending measurement: " The first real ticket built after this journals its probes per round, and its reviewer minutes are compared with those of the earlier measured tickets."
- 2026-12-08, commit shas and run cost of a build-time eval case: "the shop at `1fd962b`, round 1 at `c37e7f5` with gold for both gaps, round 2 at `fbd8f46` handed recorded round 1's one probe. Its live runs are report-only (ADR 0009) and run when the owner asks: about ten reviewer runs, roughly 5M cache-read tokens."
- 2026-12-08, demo PR numbers: "the one #26's round 2 picked." and "a gap found then costs another round: #26 would have gone like #24, in three rounds."
- 2026-12-08, pending plan (bring back on repeat): " The branch `parked/builder-probes-and-pinned-text` keeps them, to bring back if later runs show the same miss on two or more tickets."
- 2026-12-08, pending plan: " Recording escapes, to tune the reviewer's effort per scope (ADR 0023) and to grow the review eval's corpus from real misses, is left to its own ADR."
- 2026-12-08, one review episode told as a story; restored as evidence after a check found the rewrite stated it as general law. Original passages:
  - "A gate round after the first reviews the delta since the last reviewed head (`scope: delta`), and `must_review` and `reviewed_paths` prove it read every file the delta changed. Nothing records which behavior a round tested. In two pull requests of the demo shop the same fix to `cart.Total` passed every oracle with a test suite that pinned no line total's quantity factor: dropping the factor changed no test result."
  - "- Both round-1 reviewers had `scope: full`, read all of `cart.go`, made one mutation check each (of the rounding term), found that gap and missed this one."
  - "- Both round-2 reviewers read `cart.go` again and mutated the rounding term again to confirm its fix. One went on to the quantity factor and found the gap, so that ticket took three rounds. The other stopped there and went clean, so its pull request was published with the gap."
  - "- A third round checked seven mutants, one per term of the function, in one script, in 2m05s: the cheapest of the five review rounds (the others took 1m38s to 2m55s)."
  - "The miss was in what a reviewer probed, not in what it read or in the round's scope: a review of the whole change missed it twice. Which mutations a reviewer makes follows what is salient, usually the open finding. The review skill allowed a mutation check but never asked for one, nothing recorded it, and no round knew what an earlier one had checked."
### docs/adr/0037-a-chart-is-run-from-the-main-session.md
- 2026-12-08, owner/date: "The owner walked a harness session beside `jig tui` through the whole flow in a mockup session (2026-10-29, six frames) and approved its shape. It showed four gaps in what jig did that day."
- 2026-12-08, owner attribution: "The owner decided that a screen that waits on a merge is read again on a timer, every two minutes."
- 2026-12-08, owner attribution: "The owner decided the chart screen shows them as part of its activity."
- 2026-12-08, date in heading: "## Amendment: the chart screen details the ticket under the cursor (2026-11-02)"
- 2026-12-08, owner/date: "The owner decided the chart screen details the ticket under the cursor from what the ticket screens already read. What the owner left open was taken at the recommended answer (2026-11-02, proceed with the plan)."
- 2026-12-08, date in heading: "## Amendment: a subagent drafts each brief and publishes each ticket (2026-11-03)"
- 2026-12-08, session ran out of context, owner/date: "The main session ran out of context once, in the publish work (rendering bodies, picking demos, keeping each pull request within the CI budgets), not while briefing, and it had spent a share of its context on seven briefs. The owner decided the `chart` skill hands both to subagents. What the owner left open was taken at the recommended answer (2026-11-03, take them, continue)."
- 2026-12-08, run-incident phrasing: "It spent its context on seven briefs, and the questions wait on the drafts."
- 2026-12-08, build size bookkeeping: "- The skill text grew by at most 150 net bytes, inside the budget the chart skill shares with ADRs 0044 and 0045 (6000 bytes and 100 lines)."
- 2026-12-08, episode narration of a walkthrough session: "Walking a harness session beside `jig tui` through the whole flow showed four gaps."
- 2026-12-08, stale/time-bound claim about a branch (ADR 0039 since gives the worktree advice): "That is advice `jig next` does not give on this branch, and the panel reads nothing new."

### docs/adr/0038-a-published-stacked-ticket-can-be-behind.md
- 2026-12-08, dates in prose: "**Amended 2026-11-21:**" and "**Amended 2026-11-22:**"
- 2026-12-08, follow-up: " One stack-aware derivation for every reader is a follow-up."
- 2026-12-08, episode narration: "Finishing that work showed three more gaps."

### docs/adr/0039-jig-advises-a-tickets-worktree-and-makes-none.md
- 2026-12-08, follow-up: " Reading git's worktree records in process is a follow-up if the git budget asks for it."

### docs/adr/0040-a-chart-is-made-and-checked-by-verbs.md
- 2026-12-08, owner attribution: "The owner dropped it: the verbs people already use keep their names,"
- 2026-12-08, time-bound: "A chart folder made by hand before this still works"

### docs/adr/0041-a-subagents-spend-is-its-own-tickets.md
- 2026-12-08, time-bound "now": "A subagent's tokens now count against"

### docs/adr/0042-every-oracle-runs-through-sh.md
- 2026-12-08, run story: "The 2026-11-02 chart run built seven tickets whose oracles all used sh quoting, such as `go test ./internal/x -run 'A|B'`: cmd reads the `|` as a pipe into a command named `B'`, so every one of those oracles failed `jig verify` on Windows while it passed on Linux and macOS. The run verified them only because the session put a stand-in for cmd.exe first on PATH, one that handed such commands to sh. A Windows gate would have failed the slices as written."
- 2026-12-08, time-bound "now": "jig on Windows now needs Git"

### docs/adr/0044-a-multi-repo-ticket-is-built-by-nested-builders.md
- 2026-12-08, PR number and first-version story: "The first version kept one claim per session, so only the latest claimer was held; the review of #213 found it, and `TestSubagentStopHoldsEachClaimHolder` covers two claimers at once."
- 2026-12-08, past-run note: " It passed on Claude Code 2.1.232."
- 2026-12-08, episode narration of an open question: "The open question was whether a subagent can start a subagent of its own and still be told apart by the hooks."
- 2026-12-08, episode narration ("proven first"): "**The nesting was proven on the real CLI first.**"
- 2026-12-08, time-bound "now": "and a test now says so."

### docs/adr/0045-an-overlap-in-a-chart-run-is-a-stacked-edge.md
- 2026-12-08, first-version story and PR number: " (The first version listed a stacked pair again once the parent's round was clean; the review of #213 found it.)"
- 2026-12-08, dated aside: "jig never edits a ticket's `blocked_by` after graduation. (2026-11-08: `jig depend` now writes `blocked_by` after graduation; this decision keeps the session's edge, not jig's own run, as the overlap answer.)"

### docs/adr/0046-a-rounds-independence-is-recorded-not-enforced.md
- 2026-12-08, issue number: "(develdeco/jig#198)"
- 2026-12-08, owner/date: " The owner asked, on 2026-11-04, for the review's independence to be recorded and not enforced."
- 2026-12-08, issue number and draft numbering: "(develdeco/jig#198, closed unmerged; its draft was numbered 0043)"
- 2026-12-08, time-bound "now": "review notes now open with every reviewer round"

### docs/adr/0047-after-a-chart-verdict-the-prompts-intent-decides.md
- 2026-12-08, owner/date: "The owner clarified (2026-11-05) that the question was asked too often and too uniformly."
- 2026-12-08, time-bound: "Before this, the chart run took the whole chart, so naming two tickets built them all."
- 2026-12-08, time-bound "today's": "A done unnamed blocker keeps today's rules."

### docs/adr/0049-a-skill-is-a-short-core-with-reference-files.md
- 2026-12-08, run incident: "trimming a skill to fit dropped rules twice in one run, each time"
- 2026-12-08, episode narration: "trimming a skill to fit dropped rules, each time a review round to put back."

### docs/adr/0051-heavy-runs-share-the-machine-by-measured-need-in-arrival-order.md
- 2026-12-08, time-bound "now": "The oracle line now carries"

### docs/adr/0052-jig-witnesses-a-run-and-starts-none.md
- 2026-12-08, pending work: " for the work that removes the states built on them."

### docs/adr/0054-the-suite-slot-is-removed-and-nothing-replaces-it.md
- 2026-12-08, parked plan: "is the first input of workload metrics, which are parked."
- 2026-12-08, pending work: "- Workload metrics, a future slot or any advice on machine load are separate work, not started here."

### docs/adr/0055-a-repo-with-no-declaration-has-no-named-oracle.md
- 2026-12-08, clean-up story and jig's own declaration: "Nothing has acted on `light:` since `jig verify` stopped substituting a lighter run. Its type and validation were all that was left, so they are removed, and jig's own declaration, which held only a `test:` oracle and a `light:` rule that nothing read, is deleted."

### docs/adr/0056-a-gate-round-and-publish-work-in-no-lease-of-jigs.md
- 2026-12-08, rename history: " (what was `BUILD_LEASE_MISSING`, with the build lease gone from it)"

### docs/adr/0057-a-ticket-has-a-kind-and-a-chart-is-one-issues-plan.md
- 2026-12-08, store count: "without rewriting the 205 tickets already in it."
- 2026-12-08, status (now false, `Store.ChartOfIssue` exists): "and nothing resolves an issue id to a chart yet."
- 2026-12-08, pending work: "Moving the existing charts onto the model is not done here: it is a decision per chart about which need it plans."
- 2026-12-08, pending work: " How an issue's pull requests, the suite run for a multi-task, and the tracker mirror treat the new kinds are later tickets of the chart that made this one. A chart run does not yet leave a multi-task or an issue entry out of its briefs."

### docs/adr/0058-the-stack-plan-holds-the-base-a-ticket-starts-from-and-goes-into.md
- 2026-12-08, pending work: " Publishing an issue or a multi-task, running the full suite before the issue's pull request, and naming a container that moved past a task are later entries; this one only says where each ticket starts and goes."

### docs/adr/0060-a-shared-task-is-a-listing-with-a-pull-request-into-each-issue.md
- 2026-12-08, status: " It was reasoned, not run: the first real shared task is the check."
- 2026-12-08, pending work: " The mirror's link between a shared task's issues, and the order in which Land merges them, are other entries'."

### docs/adr/0061-land-is-a-phase-the-session-merges-at-the-persons-word.md
- 2026-12-08, pending work: " What the mirror shows of a landing, and the order across issues, are later entries."
- 2026-12-08, time-bound "today": "as it merges a ticket into the target today."

### docs/adr/0062-a-container-publishes-once-its-children-have-landed.md
- 2026-12-08, pending work: "`func(Container) ([]Unmet, error)`, empty here; ... A later ticket adds an entry, and nothing else changes." (reworded to "A new precondition is one more entry")

### docs/adr/0063-an-issue-runs-the-repos-suite-once-by-witnessing.md
- 2026-12-08, jig's own config and owner call: "jig's own repo declares no `suite`: whether its issues run CI's suite locally is the owner's call. "

### docs/adr/0065-a-tracker-item-can-be-intake-input-bound-once-as-an-issues-own.md
- 2026-12-08, build clean-up story: "so each skill gained a clause and none repeats them; intake's core moved one paragraph to its needs reference to keep its size cap."

### docs/adr/0067-a-gate-round-reads-the-whole-change-and-runs-a-test-only-to-prove-a-finding.md
- 2026-12-08, date and measurement plan in amendment: "**Amended 2026-11-25:** the review skill now states" ... " This is judged by the independent reader's medium or worse findings per ticket that the same round did not report, the reader running beside round 1 on the same head, over at least five tickets; the decision's own figure is now read the same way. Above 1.5 this amendment is undone first, by a revert of its own diff, and the decision is then judged on the next five. The tickets in its window count for both, and reviewed rounds per ticket are reported beside the figure and revert nothing."
- 2026-12-08, chart-run phrasing: "On the chart runs that followed," and "in one chart run about 27%"
- 2026-12-08, pending decision: " Removing it is a later decision, taken only if this one is kept."
- 2026-12-08, whole section "## Measure and revert": "Judged on the first tickets built wholly after this decision and the change that follows it have landed, over at least five, with an independent reader of each pull request kept as the yardstick. The figure it must move is the reader's medium or worse findings per ticket after a clean gate: from 2.1 to at most 1.0. Reviewed rounds per ticket should fall from a median of 5 to 1 or 2, and the reviewer's test runs per ticket, about 41, should fall. Above 1.5 reader findings per ticket, the change is undone by a revert of its own diff, which brings back the sweep, its work list and the skips; the probe record never left."

### docs/adr/0069-the-mirrors-card-never-runs-ahead-of-the-issue.md
- 2026-12-08, unverified status clause: "and whether GraphQL's `closeIssue` changes it was not checked against GitHub." (now "and GraphQL's `closeIssue` is not used to correct a reason"; `closeIssue` is used elsewhere in internal/mirror/github/client.go only to close as not planned)

### Go comments

| File | Date | Reason | Original text |
|---|---|---|---|
| internal/mirror/mirror.go (pkg doc) | 2026-12-08 | build-slice narration | This slice ("tracer") is narrow by design: it creates the issue for a ticket or chart that has none yet, with its title and footer, and writes the record the bridge used to keep. Updating an existing issue, the board, links and drift are later slices' own work. The "safety" slice scans a title and body for every ticket or chart Sync is about to create a new issue for, before writing it, when the issue repo is public: a hit skips that one ticket or chart. |
| internal/mirror/mirror.go (Deps) | 2026-12-08 | internal PR citation | Deps bundles what Sync needs beyond the store and project config, per / #84: a test hands its own Client |
| internal/mirror/mirror.go (client) | 2026-12-08 | internal PR citation | prints, per #84 (no / environment variable redirects either). |
| internal/mirror/status.go (doc) | 2026-12-08 | change history | kept in the / record exactly as before this re-check existed - it is only |
| internal/mirror/status.go (NodeID inline) | 2026-12-08 | change history | with no State, exactly as before this / re-check existed; only the |
| cmd/jig/gate.go | 2026-12-08 | change history | Scope alone used to gate all three, and a scripted round never sets / it: a round that exits 2 over an outstanding ask told the reader to / "decide the listed asks" and listed none, while `jig status` and the / stored round both named it. |
| cmd/jig/gate_test.go | 2026-12-08 | change history | `jig gate <ticket>` the old hint printed there was refused with / GATE_NOT_GREEN the moment anyone ran it. |
| cmd/jig/status_outstanding_ask_test.go | 2026-12-08 | change history | A corrupt report.yaml used to fail the whole command / through the next-step hint, the same way a corrupt findings.yaml did. |
| cmd/jig/trackers_test.go | 2026-12-08 | change history | swallow the / report, as the hook did before this slice. |
| cmd/jig/version_test.go | 2026-12-08 | change history | guards the specific failure mode this package / used to have: Go's |
| internal/verify/record.go | 2026-12-08 | change history | The functions here are the frontier's, made to take what they used to read / from its run context (the jig home, the store id, the ticket and a journal / writer) in a recorder. |
| internal/verifydeliver/adopt_test.go | 2026-12-08 | change history | The gate used to refuse the machine / without a lease over it forever, and ignore it on the machine with one. |
| internal/verifydeliver/gate_test.go (~580) | 2026-12-08 | change history | gate round: it used to be exempted from the frontier / check entirely. |
| internal/verifydeliver/gate_test.go (~829) | 2026-12-08 | change history | The round used to be declared clean without consulting the fold at all. / `jig publish` gates on that verdict, so the ticket squashed, pushed and / opened its PR with the question never answered - while |
| internal/verifydeliver/route_test.go | 2026-12-08 | change history | (hand-written, or / carried in from a chart) used to go through unchanged and would fail / AppendSlices with SLICE_ID_DUPLICATE mid-batch, |
| internal/store/charts_test.go (~650) | 2026-12-08 | change history | setScalarValue's blanket Style reset used to strip exactly that, and for / a quoted "null"-ish title turned it into an actual null. |
| internal/store/charts_test.go (~276) | 2026-12-08 | change history | #3 (formerly #2) |
| internal/gitx/gitx_test.go | 2026-12-08 | change history | cat-file output used to fall into |
| cmd/jig/main_test.go | 2026-12-08 | change history | "env-blocked", the old combined "paused" value's other half / now that parked means needs-input specifically. |
| cmd/jig/skill_test.go | 2026-12-08 | change history | stale copy of / one the old install wrote, are told apart. |
| internal/mirror/render.go | 2026-12-08 | change history | A fourth rank once read the latest committed <ticket>/tracker/ticket.md / (a "# " first line as the title, the rest as the description) whose / commit was not publish's own: a v1 store, before every ticket's title and / description lived in ticket.yaml. `jig store migrate` carries that step / forward one last time, on the v1 store it reads before deleting / tracker/ticket.md, and this function no longer / needs it - a schema-2 store, the only kind any command but `jig store / migrate` ever opens, has already had it rewritten into ticket.yaml. |
| e2e/digester_flow_test.go | 2026-12-08 | change history | and nothing of the old / dispatch: no slice.json anywhere, no jig run. |
| lint/identity_test.go | 2026-12-08 | backstory | The identity the store used to author its own commits with, written as |
| lint/skill_sentences_test.go | 2026-12-08 | change history | The old question about what |
