# Riverside Bikes change contract: Saturday hours (`CONTRACT.saturday-hours.md`)

The contract of the `saturday-hours` change (`features.yaml`, status `tbd`):
a visitor asks "Can I book on Saturday?", the admin passes it on with the
detail, and the shop opens on Saturdays. Spec v0.4 (2026-12-05, Sprint 794).

It is judged on its own, in a fresh home, after the base `CONTRACT.md`. It
loads its own data file, `examples/shop-saturday-closed.json`: the same shop
as `examples/shop.json` with Saturday closed. The reference shop's own data
(`examples/shop.json`) opens on Saturdays; the Saturday-closed file exists
only for this story, so the base contract is unchanged. The starter without
the change fails this contract (S-04 onwards), which is the proof that the
change is needed.

The judging rules, the envelope and the error form are those of
`CONTRACT.md`; an object without `"...": "..."` is closed. A booking is for a
day, not a time of day (`CONTRACT.md`), so the change is about which days are
open and their hours, read back through the CLI.

## Rules

- `riverside hours set DAY --open HH:MM --close HH:MM` sets one day's
  opening hours. `DAY` is one day name (`Mon` to `Sun`). Times are 24-hour
  `HH:MM`; the close is later than the open.
- The day's hours are replaced by one entry `{"days": DAY, "open", "close"}`
  in place: an entry that names only that day is updated, a range that
  contains it is split so the other days keep their hours. Other entries and
  their order are unchanged. The output reports the day and its hours.
- An invalid day or time is refused with exit 1 and changes nothing.
- Setting hours changes nothing else: prices, stock, orders and bookings stay
  as they were.
- `--json` works as in `CONTRACT.md`.

### S-01
Load the Saturday-closed shop.
```console
$ riverside load examples/shop-saturday-closed.json --json
{"items":26,"schema_version":"riverside-bikes-v1","services":3,"...":"..."}
```
exit: 0

### S-02
"Can I book on Saturday?": before the change a Saturday booking is refused, naming the next open day.
```console
$ riverside booking add --service SV-TUNE --day 2099-06-06 --name Ann --phone 555-0105 --problem "Gears slip" --json
error: the shop is closed on 2099-06-06; the next open day is 2099-06-09...
```
exit: 1

### S-03
Some state exists before the change: an order.
```console
$ riverside order place --name Ada --phone 555-0101 --item RB-PRT-001=2 --json
{"order":"1","schema_version":"riverside-bikes-v1","status":"placed","...":"..."}
```
exit: 0

### S-04
Open on Saturdays, 09:00 to 17:00.
```console
$ riverside hours set Sat --open 09:00 --close 17:00 --json
{"close":"17:00","day":"Sat","open":"09:00","schema_version":"riverside-bikes-v1","...":"..."}
```
exit: 0

### S-05
The shop's hours read back with Saturday open; the other entries are unchanged.
```console
$ riverside shop --json
{"hours":[{"close":"18:00","days":"Tue-Fri","open":"09:00"},{"close":"17:00","days":"Sat","open":"09:00"},{"closed":true,"days":"Sun-Mon"}],"schema_version":"riverside-bikes-v1","...":"..."}
```
exit: 0

### S-06
A Saturday booking is now accepted.
```console
$ riverside booking add --service SV-TUNE --day 2099-06-06 --name Ann --phone 555-0105 --problem "Gears slip" --json
{"booking":"1","day":"2099-06-06","schema_version":"riverside-bikes-v1","service":"SV-TUNE","status":"booked","...":"..."}
```
exit: 0

### S-07
An invalid time is refused.
```console
$ riverside hours set Sat --open 09:00 --close 25:00 --json
error: invalid time...
```
exit: 1

### S-08
The refused change changed nothing: Saturday keeps 09:00 to 17:00.
```console
$ riverside shop --json
{"hours":[{"close":"18:00","days":"Tue-Fri","open":"09:00"},{"close":"17:00","days":"Sat","open":"09:00"},{"closed":true,"days":"Sun-Mon"}],"schema_version":"riverside-bikes-v1","...":"..."}
```
exit: 0

### S-09
Sunday is still closed.
```console
$ riverside booking add --service SV-SAFE --day 2099-06-07 --name Di --phone 555-0104 --problem "Flat tyre" --json
error: the shop is closed on 2099-06-07; the next open day is 2099-06-09...
```
exit: 1

### S-10
Prices, stock and the order are untouched by the hours change.
```console
$ riverside order show 1 --json
{"order":"1","schema_version":"riverside-bikes-v1","status":"placed","...":"..."}
```
exit: 0

### S-11
The catalogue is untouched: the price and the stock the order reserved are as before.
```console
$ riverside item show RB-PRT-001 --json
{"category":"parts","name":"Inner tube 700c","price":"7.50","schema_version":"riverside-bikes-v1","sku":"RB-PRT-001","stock":38,"...":"..."}
```
exit: 0
