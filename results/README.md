# Results

What has been run, and nothing else. Each row says who did the work and what
was real.

## Real agents

| Run | Change | Start | Agent | Time | Verdict | Details |
|---|---|---|---|---|---|---|
| Baseline v1.1.0 | price import | `v1.0.0` | one agent (Claude Code, Opus 5.5), prompted by the owner in the app folder; no workflow | 64 s | PASS (38/38, 7/7) | branch `runs/baseline-v1.1.0`, `results/baseline-v1.1.0.md` |
| Baseline v1.2.0 | Saturday hours | `v1.0.1` | the same, with the admin's message in plain words | 89 s | PASS (38/38, 11/11) | branch `runs/baseline-saturday-v1.2.0`, `results/baseline-saturday-v1.2.0.md` |

These baselines set the expectation for how long one agent takes, with no
workflow around it.

## Workflow rehearsals (sandboxes, fake accounts, no real agent)

The same workflow the product runs, end to end in containers. Every account is
a fake, and a stand-in replays a prepared change instead of an agent writing
one. So these rows show that the workflow connects; they do not show how long
an agent takes. Run on 2026-12-05.

| Case | Who | Verdict |
|---|---|---|
| Single owner | the owner asks, shapes and approves | PASS |
| Single owner, without the owner's delegation | the approval must stay pending | PASS (refused, with cause and fix) |
| Owner, admin and contractor | the admin asks, the contractor's director starts the work, the owner approves | PASS |
| Owner and admin | the admin asks, the owner shapes and approves | PASS |
| Visitor's Saturday question | a visitor asks "Can I book on Saturday?" on the site; the admin passes it on; the contractor's director starts the work; the owner approves | PASS |
| Visitor questions turned off | the visitor's question is refused; nothing is sent | PASS |

Visitor's Saturday question, step by step (seconds from the visitor's question):

| Step | At |
|---|---|
| The site accepts the visitor's question | 0.0 |
| The admin reads it | 0.1 |
| The admin sends the request, with the hours | 0.5 to 1.2 |
| The test starts the contractor's steward (setup; a live seat would already be running) | 1.2 to 27.5 |
| The contractor's director starts the work; the stand-in applies the change | 27.5 to 47.6 |
| A question round between the harness and the director | 47.6 to 68.0 |
| The change is verified | 71.2 |
| The owner's agent approves, under the owner's delegation | 86.4 |
| A Saturday booking is accepted on the served shop | 86.5 |

What was replaced with a stand-in in these rehearsals: the accounts and the
hub; the owner's sign-in check; the agent (a prepared change); the step that
verifies and activates the change (run inside the test rather than through
the `bashy shape` commands); the preview (not run); the route a public visitor
takes to the site (the visitor calls the site directly). Real runs with real
agents and people are not published yet.
