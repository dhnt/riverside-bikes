# Riverside Bikes change contract: price import (`CONTRACT.price-import.md`)

The contract of the `price-import` change (`features.yaml`, status `tbd`):
the admin's change in the scenario. Spec v0.3 (2026-12-04, Sprint 794). It is
judged on its own, in a fresh home, after the base `CONTRACT.md`; the starter
without the change fails it, which is the proof that the change is needed.
The judging rules, the envelope and the error form are those of
`CONTRACT.md`; an object without `"...": "..."` is closed.

## Rules

- `riverside prices import FILE` reads a CSV price sheet with the header
  `sku,name,price`. Only `sku` and `price` are applied; item names are not
  changed, and the output says so.
- `--preview` reports what would change and changes nothing.
- A row whose `sku` the shop does not carry is skipped and listed in
  `skipped`, in file order.
- `--json` works as in `CONTRACT.md`.

### I-01
Load the shop's data.
```console
$ riverside load examples/shop.json --json
{"items":26,"schema_version":"riverside-bikes-v1","services":3,"...":"..."}
```
exit: 0

### I-02
Preview the admin's price sheet: the stock codes it changes, the one it skips, and that names are kept.
```console
$ riverside prices import ../scenario/admin/new-season-prices.csv --preview --json
{"changed":24,"names_changed":false,"schema_version":"riverside-bikes-v1","skipped":["RB-ACC-099"],"...":"..."}
```
exit: 0

### I-03
The preview changed nothing.
```console
$ riverside item show RB-BIK-001 --json
{"category":"bikes","name":"City Commuter 7-speed","price":"599.00","schema_version":"riverside-bikes-v1","sku":"RB-BIK-001","stock":4,"...":"..."}
```
exit: 0

### I-04
Apply the sheet.
```console
$ riverside prices import ../scenario/admin/new-season-prices.csv --json
{"applied":24,"names_changed":false,"schema_version":"riverside-bikes-v1","skipped":["RB-ACC-099"],"...":"..."}
```
exit: 0

### I-05
The new price is in the catalogue; stock and name are unchanged.
```console
$ riverside item show RB-BIK-001 --json
{"category":"bikes","name":"City Commuter 7-speed","price":"649.00","schema_version":"riverside-bikes-v1","sku":"RB-BIK-001","stock":4,"...":"..."}
```
exit: 0

### I-06
A part's price changes too.
```console
$ riverside item show RB-PRT-001 --json
{"category":"parts","name":"Inner tube 700c","price":"8.50","schema_version":"riverside-bikes-v1","sku":"RB-PRT-001","stock":40,"...":"..."}
```
exit: 0

### I-07
A missing sheet is refused and changes nothing.
```console
$ riverside prices import ../scenario/admin/missing.csv --json
error: cannot read price sheet...
```
exit: 1
