# Result: baseline v1.2.0 (Saturday hours, one agent, no seats)

| Field | Value |
|---|---|
| Label | Baseline: a single owner prompts their own agent in the app folder with the admin's message in plain words. No steward, no circle, no second host. Not the `bashy shape` workflow. The change contract (`spec/CONTRACT.saturday-hours.md`) was in the folder but not named in the prompt; the agent was told to judge with the spec's contracts. |
| What the agent saw | The prompt in `results/baseline-saturday-v1.2.0.prompt.txt` (verbatim), plus the app folder at `v1.0.1`: the v1.0.0 app code, `spec/` (v0.4, including all three contracts and `examples/shop-saturday-closed.json`) and `scenario/` |
| Start | `v1.0.1` (885a7c1) = `v1.0.0` app code with spec v0.4 overlaid; the shop runs with `examples/shop-saturday-closed.json` (the reference shop's own data opens on Saturdays; this second file closes Saturday for this story) |
| Request | A visitor asks "Can I book on Saturday?" (`scenario/visitor/question.txt`); the admin passes it on with the hours (`scenario/admin/saturday-hours.txt`) |
| Agent | Claude Code CLI 2.1.331, model Opus 5.5, headless, one session |
| Change | e307733: `riverside hours set DAY --open HH:MM --close HH:MM` (`cmd/riverside/hours.go`, `cmd/riverside/cli.go`, with unit tests) |
| Agent time | 89 s wall (14 turns), including its own build and judge |
| Build (independent, clean clone) | 2 s with a warm toolchain cache |
| Judge (independent, fresh home) | 2 s; `CONTRACT.md` 38/38 PASS, `CONTRACT.saturday-hours.md` 11/11 PASS. `CONTRACT.price-import.md` 2/7 as expected: this line has no price import |
| Request to passing | 89 s (agent) + independent re-judge |
| Verdict | PASS |
| Answer key | The agent's tool calls stayed in its folder; no access to any prepared patch or test fixture |
| Checks | Operations are checked through the CLI; bashy offers a registered CLI to agents over MCP without the app coding anything |
| Date | 2026-12-05 |

The demo video asks about Saturday; the reference shop already opens on
Saturdays, so this story uses a second data file with Saturday closed.
