# Result: baseline v1.1.0 (price import, one agent, no seats)

| Field | Value |
|---|---|
| Label | Baseline: a single owner prompts their own agent in the app folder. No steward, no circle, no second host. Not the `bashy shape` workflow. The agent was pointed at the change contract (`spec/CONTRACT.price-import.md`) as its instructions, besides the email and the sheet. |
| What the agent saw | The prompt in `results/baseline-v1.1.0.prompt.txt` (verbatim), plus the app folder: the reference build, `spec/` (v0.3, including both contracts) and `scenario/admin/` |
| Start | `v1.0.0` (8e1f3ae) = `runs/reference` 02038bc, the spec v0.2 reference build, with spec v0.3 (7d95edc) overlaid so `spec/CONTRACT.price-import.md` is present |
| Request | `scenario/admin/request.txt` ("New-season retail prices from Monday") and `scenario/admin/new-season-prices.csv` |
| Agent | Claude Code CLI 2.1.331, model Opus 5.5, headless, one session |
| Change | ec82c64: `riverside prices import FILE [--preview] [--json]` (`cmd/riverside/prices.go`, `cmd/riverside/cli.go`) |
| Agent time | 64 s wall (12 turns), including its own build and judge |
| Build (independent, clean clone) | 3 s with a warm toolchain cache |
| Judge (independent, fresh home) | 1 s; `CONTRACT.md` 38/38 PASS, `CONTRACT.price-import.md` 7/7 PASS (I-01 to I-07) |
| Request to passing | 64 s (agent) + independent re-judge |
| Verdict | PASS |
| Answer key | The agent's tool calls read only `spec/`, `scenario/` and `cmd/riverside/` in its folder; no access to any prepared patch or test fixture |
| Date | 2026-12-05 |

This is the expectation for how long this change takes one agent with no
workflow around it. The single-owner and three-person runs start from a clean
`v1.0.0` and are measured from the request to the live page.
