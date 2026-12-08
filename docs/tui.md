# The TUI

`jig tui` is a view of everything in flight, built on the same stream
`jig events --follow` prints. Every action it takes is a jig command, recorded
with your provenance.

## Opening it

- `jig tui` on no ticket opens the first ticket a session creates after it
  started (a brief verdict mints it; a chart verdict creates none), until you
  press a key.
- `jig tui SHOP-1` can be open before SHOP-1 exists, and fills in when it does.
- `jig tui 48` opens what the tracker item 48 is bound to (an issue opens its
  plan); an item with no record is refused, and `jig next 48` reads it.

## A ticket's screen

- **Steps.** A ticket is five steps taken in order (brief, build, review,
  publish, land), each with how long it has taken (the step under way counting
  on, the steps' total in the panel's title) and its state in a few words:
  - "approved by <name> (person) · 5 sections, 3 slices"
  - "1 of 3 green · slice clamp is being built"
  - "round 2 open · reviewer 2 (Claude Code · Opus 5) is reading the change"
  - "pull request opened · <url>"

  The steps are the same answer `jig next` gives, so the screen and the command
  never disagree about where a ticket stands.
- **Parts.** Under them a block named after the step under the cursor lists
  what the step is made of, each with its state: the brief drafted, its slices
  written and its approval; each slice of the build; each review round with its
  asks and fixes; the publish's body, pull request and changelog, with your
  approval first when jig pushes for you.
- **The part that matters now** (your turn, a failure, else the work under way)
  opens. Its line shows how far it has come (`claimed ━━ run ── verified` for a
  slice) and how long it has run. Under it:
  - fields that say what it is: a slice's goal, who holds it, what checks it
    and its commit; a round's reviewer; the brief's sections and slices; the
    pull request's branch;
  - one live line: the latest move and how long ago it was made.

  The other parts stay one line, a done one with what it produced and how long
  it took.
- **Activity**, newest first: every line jig recorded and every call its
  sessions made, in the words each session gave the call ("Run the cart tests",
  "Mutation check: drop the rounding term").
  - Each line is tagged with its step and sub-step (`build·clamp`, `review·r2`)
    and names the sub-step it advances ("slice clamp", "round 1", "body").
  - A session is named by the role it plays (planner, builder, reviewer, or
    reviewer subagent when the session that built the change also reviewed it;
    a reviewer with its harness and model too), a slice by its goal, a commit by
    its subject.

Enter opens a step's screen, with the records behind it: the brief's sections
and the slices that cite them; the build's slices with their workspace and
oracle, their commits and every oracle run (with the end of a failed one); each
review round with its reviewer, what it sent back and the asks it left; the pull
request's body and changelog.

## Keys

Every move is one key, and `?` lists every key of the screen, with why the ones
that cannot run now cannot. Every panel of a screen is a pane with a cursor of
its own.

| Key | What it does |
|---|---|
| `1` to `5` | open a ticket's steps, from any of its screens |
| `[`, `]` | the previous and next sibling (the header says the place, `2 of 5`) |
| `h`, `c`, `o` | the project's list, the ticket's chart (on an issue's plan, `c` on a task goes up to its issue), its pull requests |
| `m` | on an issue's plan, the chart's map |
| `r` | on a chart's screen, read its standing now |
| `tab`, `shift+tab` | move the focus from one pane to the next; the lit border and the hint line name the pane that has it |
| arrows | move the cursor in the focused pane; the mouse wheel moves it too, and a click on a row selects it |
| `enter` | open what the row under the cursor is about (a slice from the build's sub-steps; the slice, round or question an activity line names) |
| `z` | show the focused pane over the whole screen; `z` or `esc` brings the screen back |
| `space` | lay the row under the cursor out whole, where it stands; `space` again folds it back |
| `/` | search the main screen |
| `a` | answer a session's question |
| `k`, `d` | keep or dismiss a review's ask |
| `g` | open a review round |
| `p` | approve and publish: after your `y` it pushes the branch and opens the pull request |

What the screen cuts ends in `…`, and nothing cut is lost: `space` (above) lays
it out.

- On a pane with no rows, `space` lays out every line it cut; with nothing cut
  in the focus, the last command's line. A click on the `…` does what `space`
  does.
- A row taller than its pane is read by lines with `up` and `down`, and `z`
  gives it the whole body.
- What is expanded lasts as long as its screen.

`/` opens a search line, and the list narrows as you type to the rows whose
words start with every word you typed, in any order:

- an id (`shop-11`) or its number (`11`);
- a word of the title, a kind (`issue`) or a chart;
- a state (`waiting`, `landed`, `closed`);
- a pull request's number (`287`, `#287`).

The letters that matched are lit, a task's issue stays above it, and folded
groups open for the search. The header counts the matches, `enter` opens the row
under the cursor, and `esc` clears the search and puts the cursor back where it
was.

## Charts

A chart is a row on the main screen after the tickets, with how many of its
tickets published. Enter opens its screen:

- the chart's map: destination, what was decided, the fog;
- its tickets, with the same five step marks and what each waits for ("waits
  for SHOP-2 merged · its PR is open") or is ready for;
- the run: what to say to your agent, the briefs to write, the build waves, and
  where it ends;
- the tickets' activity together. An agent jig holds back at its stop is an
  activity line of its own ("⏸ agent 4f2a91c0 held at its stop · commit 7f03c55
  for slice apply has no recorded result").

Under the tickets, a Detail panel shows the ticket under the cursor: each slice
being built, how far it has come, the session that holds it and the agent that
claimed it, and an agent jig held at its stop until the ticket moves on. It
reads what the screen already has, so moving the cursor runs nothing. The keys
act on the ticket under the cursor.

The screen is the standing `jig next <chart>` prints, read again once its
tickets' events quiet down. A merge on the host writes no line, so while the
chart ends at a merge the screen reads it every two minutes, and `r` reads it
now.

A chart that plans an issue opens on the issue's plan instead, and so does the
issue's own row: the need, the tasks with where each landed (a multi-task's
tasks under it), and the issue's branch, suite, pull request and landing, one
line each. `m` shows the chart's map, `c` on a task goes up to its issue, and
`esc` comes back.
