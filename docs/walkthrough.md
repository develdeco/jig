# A ticket from brief to pull request

What the [README](../README.md)'s demo shows, step by step: one Claude Code
session takes a bug fix on a small shop project from a prompt that names no
ticket to a published pull request, with `jig tui` open beside it. The video
was recorded with an earlier jig, which ran a slice's oracle itself and whose
screens differ; the steps below are what jig does now.

The prompt:

> Fix a bug: cart.Total takes the discount off each line and truncates, so three
> items at 3.33 with 10% off cost 8.97 instead of 8.99. [...] Take it from brief
> to PR.

The person answers the session's two questions: confirming the brief and
approving the publish.

A prompt that names several phases is a start-to-finish run: the session runs
the phases one after another, each with its skill, without waiting for a prompt
per phase, and still asks the person every decision. Each skill starts and ends
with `jig next`, which says where the ticket stands and what comes next.

The TUI shows:

- the five steps, with how long each has taken and their total;
- the step under way, with its part under way opened: how far it has come, what
  it is and its latest move;
- one activity log, newest first, each line tagged with its step and sub-step.

The run goes like this:

1. **Brief.** The prompt names no ticket, so intake makes the issue and its chart with
   `jig chart new --need`, `jig graduate` mints SHOP-1, and the TUI opens it. It drafts `brief.md` and
   `slices.yaml` with the intake skill, asks the person to confirm the brief,
   and records the approval.
2. **Build.** The session claims the slice, commits with a `Jig-Slice:`
   trailer and runs `jig verify` in its worktree; jig records the run and
   counts the slice green: green is what jig witnessed, never what the model said.
3. **Review.** The session built the change, so `jig gate` advises a reviewer
   in a fresh context, and the session runs one as a subagent (Opus 5) for each
   round, waiting for its verdict in the same turn. Round 1 finds no test that
   pins rounding to the nearest cent (dropping the rounding term passes the
   suite); it sends back a fix, the session adds the test and checks that it
   fails with the bug put back, and round 2 comes back clean. jig checks that
   each round's reviewer built none of what it reviewed.
4. **Publish.** The session asks before it publishes; on the person's yes it
   renders the body with `jig publish --body`, pushes the reviewed head, opens
   the pull request with `gh`, and records it with `jig publish --pr`
   ([develdeco/jig-demo-shop#26](https://github.com/develdeco/jig-demo-shop/pull/26)).

The shop's store is shared, and jig mirrors it onto GitHub at every checkpoint:

- **The store.** [develdeco/jig-demo-shop-tickets](https://github.com/develdeco/jig-demo-shop-tickets)
  holds SHOP-1 under [`tickets/SHOP-1`](https://github.com/develdeco/jig-demo-shop-tickets/tree/main/tickets/SHOP-1):
  its brief, its slices, the review rounds, the pull request's body and the
  journal the TUI reads. Each change is a commit of its own.
- **The mirror.** SHOP-1 is issue
  [develdeco/jig-demo-shop#25](https://github.com/develdeco/jig-demo-shop/issues/25),
  whose body jig renders from the store (the slices, the pull request and the
  brief). It sits with its pull request on the
  [jig demo shop board](https://github.com/users/develdeco/projects/3), in the
  column the ticket has reached. Its record is
  [`trackers/github/develdeco/jig-demo-shop/25.yaml`](https://github.com/develdeco/jig-demo-shop-tickets/blob/main/trackers/github/develdeco/jig-demo-shop/25.yaml)
  in the store.
- **The branch.** A mirrored ticket's branch is named by its issue, so the
  pull request's branch is `25-cart-total-discount-once-on-order-round`.

Adding "go with your recommendations" to the prompt would hand those decisions
to the session, and the run would need no one.

By default each phase waits for its own prompt ("Plan SHOP-1", "Build SHOP-1",
"Review SHOP-1", "Publish SHOP-1"), in one session or in several, so a person
can look at each outcome before the next. A phase asked for before it is ready
is refused with what the ticket needs.
