---
name: riverside-bikes
description: Lifecycle of the Riverside Bikes shop (source, build, test, install, run, serve, stop). Each build provides the launcher `riverside.bsh` these steps call.
type: dag
default: run
---

# riverside-bikes: lifecycle

Every step is exact and non-interactive. Run one from the app's folder with
`bashy dag -f spec/dag.md <step>`. `$BASHY` is set by `bashy dag`. The
launcher `riverside.bsh` and the `bin/` it builds belong to the build, not
to this spec.

## Tasks

### source
Where the source is: the run's branch of this repository. Nothing to fetch.
Effects: read
Band: none

```bash
echo "source: this repository's working tree; nothing to fetch"
```

### build
Build the server and the frontend into `bin/riverside` with the tools bashy provisions (go, node, npm).
Effects: read, write, exec, net
Band: unmeasured

```bash
"$BASHY" --bashsharp ./riverside.bsh build
```

### test
Judge the build against the contract in a fresh home; any result other than PASS fails.
Effects: read, write, exec, net
Band: none

```bash
cd spec && "$BASHY" conform run CONTRACT.md --path ../bin --fresh-home
```

### install
Nothing to install: the shop runs from `bin/`. Shop data is loaded once, with `run ARGS='load spec/examples/shop.json'`, and never by a step, so a rebuild keeps the shop's prices and orders.
Effects: read
Band: none

```bash
test -x ./bin/riverside && echo "install: bin/riverside is ready"
```

### run
Run `riverside` with `ARGS`, split with shell quoting and never evaluated. Default: `shop --json`.
Effects: read, write, exec, net
Band: unmeasured

```bash
mapfile -d '' -t argv < <(printf '%s' "${ARGS:-shop --json}" | xargs printf '%s\0')
./bin/riverside "${argv[@]}"
```

### serve
Start the shop's pages on loopback and print the URL.
Effects: read, write, exec, net
Band: unmeasured

```bash
./bin/riverside start --json
```

### stop
Stop the shop's server. Exits 0 when none is running.
Effects: read, exec
Band: unmeasured

```bash
./bin/riverside stop
```
