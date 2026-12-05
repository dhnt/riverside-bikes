# Notes on the Riverside Bikes spec (builder's notes)

The build passes all 37 assertions (`bashy dag -f spec/dag.md build` then
`bashy dag -f spec/dag.md test`, every line PASS), so no assertion is judged
wrong here. The spec is not changed by this build. One operational caveat
below, for whoever runs the judge outside `dag.md`.

## C-01 (and every relative-path console step): run from `spec/`

`conform mutate spec/CONTRACT.md --path bin --fresh-home` run from the
repository root reports "baseline not PASS" for C-01 and 28 other steps,
because `riverside load examples/shop.json` is resolved from the command's
working directory and there is no `examples/` at the repository root — the
shop data lives in `spec/examples/shop.json`. This is a working-directory
matter, not a wrong assertion: the judge's own `test` step (`dag.md`)
runs `cd spec && bashy conform run CONTRACT.md --path ../bin --fresh-home`,
and from `spec/` the mutation run passes its baseline and reports a killed
fraction of 191/191 (1.0). Anyone running `mutate` or `run` from the
repository root should add `--dir spec` (and `--path ../bin`), mirroring
`dag.md`.
