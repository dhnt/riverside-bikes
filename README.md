# Riverside Bikes

A small web app a neighbourhood bike shop could actually use, and a public
test of software shaping: the app is not written by hand. It is built and
then changed by AI coding agents working from the specs in this repository,
with a person approving each change.

**Status: in preparation.** The specs (`spec/`, v0.2) are approved. A reference build that passes them is on the `runs/reference` branch; no agent run is published yet.

## What this repository is for

- **Real specs.** `spec/` will hold the shapeware specs: what the app does,
  stated as behaviour with checks, and nothing about how to write it.
- **Real agents.** Three coding agents from three different vendors take
  three seats: the shop **owner** (approves), the shop **admin** (asks for
  changes in plain words) and a **contractor** (builds and shapes the app).
- **Real results.** Each run is published: the app the agents produced, the
  record of what each seat did, whether the judge passed, and how long it
  took from the admin's request to the changed page being live.

Anyone can clone this repository and reproduce a run with their own agents.

## Planned layout

| Path or branch | Holds |
|---|---|
| `spec/` | the shapeware specs: `SKILL.md`, `CONTRACT.md`, `features.yaml`, `examples/`, `dag.md` |
| `scenario/` | the story the runs act out, and the admin's files (fake data) |
| `main` | the specs, this README, and the reference build from the first accepted run |
| `runs/<team>` branches | one run each: the generated app, its shaping history and its result |
| `results/` | one row per run: who sat where, on which tool and model, versions, times, verdict |

## Stack

A Go server and a TypeScript frontend, started by a Bash# launcher. Go keeps
it to one binary with nothing to install; TypeScript is what a real small
web app's pages are written in. The specs describe behaviour only, so this is
the stack of the first series of runs, not a requirement of the app.

## How it is judged

The app's own commands and pages are checked against `spec/CONTRACT.md` by
[conform](https://github.com/dhnt/conform). Source code is never compared: any
implementation that passes is Riverside Bikes.

## Tools

Runs use [bashy](https://github.com/qiangli/bashy), a pure-Go Bash with agent
extensions, for the conversation between seats, the approvals and the shaping
steps.

## Licence

MIT. See `LICENSE`.
