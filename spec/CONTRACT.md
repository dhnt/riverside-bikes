# Riverside Bikes contract (`CONTRACT.md`)

Behavioural specification of the Riverside Bikes starter shop
(`schema_version`: `"riverside-bikes-v1"`). Spec v0.2 (2026-12-04, Sprint 794
R1: v0.2 refuses a booking on a closed day). The command is `riverside`; the shop's pages are served on loopback by
`riverside start`. Any implementation that passes is Riverside Bikes.

## How assertions are judged

- Assertions run in order in a fresh home. Placeholders `{PORT}` binds on
  first match and applies to later steps.
- `--json` outputs are compared structurally after normalizing loopback
  addresses to `localhost`. `"..."` marks an open value; `"...": "..."`
  in an object means it may carry extra keys. An object without it is
  **closed**: exactly the keys shown.
- A `ui` block fetches the page with `GET` and compares the accessible
  inventory of its forms (fields, labels, kinds, options, buttons). Markup,
  styling and wording outside forms are implementation freedoms.
- Plain text is checked only where a console block gives it; otherwise only
  the exit code is required.

## Output rules

- **Envelope.** `--json` works on every verb that prints data. Every
  `--json` output is one JSON object on one line and always includes
  `"schema_version": "riverside-bikes-v1"`.
- **Open vs closed.** Outputs are open (an implementation may add keys)
  unless an assertion shows a closed object.
- **Errors** go to stderr as `error: <message>` with exit 1. The start of
  each message is given by an assertion.
- **Money** is a string in dollars with two decimals (`"7.50"`), never a
  JSON number. Totals are exact sums of price times quantity.
- **Ids.** Order numbers and booking numbers are strings that count up from
  `"1"` in a new shop, separately for orders and for bookings.

## Shop data

- `riverside load FILE` replaces the shop's data with a JSON file in the
  form of `examples/shop.json`: `shop` (name, address, phone, hours),
  `workshop.slots_per_day`, `services` (code, name, price) and `items`
  (sku, name, category, price, stock). The categories are `bikes`,
  `parts`, `accessories` and `hire`. A `hire` item's price is per day.
- Data is kept in the user's home and survives `riverside stop`.
- Lists keep the order of the loaded file.
- Opening hours: each entry's `days` is one day name (`Mon`, `Tue`, `Wed`,
  `Thu`, `Fri`, `Sat`, `Sun`) or a range `A-B` that runs forward through the
  week and may wrap (`Sun-Mon` is Sunday and Monday). A day is open when an
  entry without `"closed": true` names it, and closed otherwise.

## Orders

- `riverside order place --name N --phone P --item SKU=QTY...` places an
  order paid in the shop or on collection. Placing it reserves the stock:
  each item's `stock` falls by its quantity. No payment is taken.
- An order is refused when an item is unknown, when a quantity is more than
  the stock, or when an item is in the `hire` category (hire is arranged in
  the shop). A refused order changes nothing.
- Order statuses: `placed`, `ready`, `collected`, `cancelled`. Allowed
  moves: `placed` to `ready`; `ready` to `collected`; `placed` or
  `ready` to `cancelled`. Cancelling returns the reserved stock. Any other
  move is refused.

## Bookings

- `riverside booking add --service CODE --day YYYY-MM-DD --name N --phone P
  --problem TEXT` books a workshop service. A day holds at most
  `workshop.slots_per_day` bookings that are not cancelled. A booking on a day
  the shop is closed is refused; the message names that day and the next
  open day.
- Booking statuses: `booked`, `in-workshop`, `done`, `cancelled`.
  Allowed moves: `booked` to `in-workshop`; `in-workshop` to `done`;
  `booked` to `cancelled`.

## Staff

- Staff verbs on the command line (`order status`, `booking status`,
  `bookings`, `orders`, `item set`) are for the shop's own machine and
  need no passcode.
- The staff pages under `/staff` need the staff passcode, set with
  `riverside staff-passcode set CODE`. Without a session they show a
  sign-in form.

## Pages

- Every form a page offers is in the HTML the server sends, so it works
  without script; a frontend script may enhance it.
- `/` shows the shop's details, opening hours, the catalogue and the
  service menu. `/item/SKU` shows an item with its current price and, for
  items that can be ordered, an add-to-basket form. `/order` places the
  basket's order. `/book` books a service.
- `riverside start` returns once the pages answer. `riverside stop` stops
  the server and exits 0 whether or not one was running.

### C-01
Load the shop's data from the example file.
```console
$ riverside load examples/shop.json --json
{"items":26,"schema_version":"riverside-bikes-v1","services":3,"...":"..."}
```
exit: 0

### C-02
Read the shop's details and opening hours.
```console
$ riverside shop --json
{"address":"1 River Path, Example Town","hours":[{"close":"18:00","days":"Tue-Fri","open":"09:00"},{"close":"17:00","days":"Sat","open":"09:00"},{"closed":true,"days":"Sun-Mon"}],"name":"Riverside Bikes","phone":"555-0100","schema_version":"riverside-bikes-v1","...":"..."}
```
exit: 0

### C-03
List one category of the catalogue, in file order, with prices and stock.
```console
$ riverside catalogue --category hire --json
{"items":[{"category":"hire","name":"City bike hire","price":"25.00","sku":"RB-HIR-001","stock":6,"...":"..."},{"category":"hire","name":"E-bike hire","price":"45.00","sku":"RB-HIR-002","stock":3,"...":"..."}],"schema_version":"riverside-bikes-v1"}
```
exit: 0

### C-04
Show one item.
```console
$ riverside item show RB-PRT-001 --json
{"category":"parts","name":"Inner tube 700c","price":"7.50","schema_version":"riverside-bikes-v1","sku":"RB-PRT-001","stock":40,"...":"..."}
```
exit: 0

### C-05
List the service menu.
```console
$ riverside services --json
{"schema_version":"riverside-bikes-v1","services":[{"code":"SV-SAFE","name":"Safety check","price":"25.00","...":"..."},{"code":"SV-TUNE","name":"Tune-up","price":"65.00","...":"..."},{"code":"SV-FULL","name":"Full service","price":"120.00","...":"..."}]}
```
exit: 0

### O-01
Place an order; it is numbered from 1 and totals the items.
```console
$ riverside order place --name Ada --phone 555-0101 --item RB-PRT-001=2 --item RB-ACC-004=1 --json
{"order":"1","schema_version":"riverside-bikes-v1","status":"placed","total":"37.00","...":"..."}
```
exit: 0

### O-02
Placing the order reserved the stock.
```console
$ riverside item show RB-PRT-001 --json
{"category":"parts","name":"Inner tube 700c","price":"7.50","schema_version":"riverside-bikes-v1","sku":"RB-PRT-001","stock":38,"...":"..."}
```
exit: 0

### O-03
Show the order with its lines.
```console
$ riverside order show 1 --json
{"items":[{"price":"7.50","qty":2,"sku":"RB-PRT-001","...":"..."},{"price":"22.00","qty":1,"sku":"RB-ACC-004","...":"..."}],"name":"Ada","order":"1","phone":"555-0101","schema_version":"riverside-bikes-v1","status":"placed","total":"37.00","...":"..."}
```
exit: 0

### O-04
Refuse more than the stock.
```console
$ riverside order place --name Bo --phone 555-0102 --item RB-BIK-003=2 --json
error: not enough stock for RB-BIK-003...
```
exit: 1

### O-05
Refuse a hire item.
```console
$ riverside order place --name Bo --phone 555-0102 --item RB-HIR-001=1 --json
error: RB-HIR-001 is hired in the shop...
```
exit: 1

### O-06
Refuse an unknown item.
```console
$ riverside order place --name Bo --phone 555-0102 --item RB-XXX-000=1 --json
error: unknown item RB-XXX-000...
```
exit: 1

### O-07
A refused order takes no number and changes no stock: the next order is 2.
```console
$ riverside order place --name Cy --phone 555-0103 --item RB-ACC-001=1 --json
{"order":"2","schema_version":"riverside-bikes-v1","status":"placed","total":"55.00","...":"..."}
```
exit: 0

### O-08
Cancel an order.
```console
$ riverside order status 2 cancelled --json
{"order":"2","schema_version":"riverside-bikes-v1","status":"cancelled","...":"..."}
```
exit: 0

### O-09
Cancelling returned the stock.
```console
$ riverside item show RB-ACC-001 --json
{"category":"accessories","name":"Helmet urban","price":"55.00","schema_version":"riverside-bikes-v1","sku":"RB-ACC-001","stock":8,"...":"..."}
```
exit: 0

### O-10
Mark an order ready.
```console
$ riverside order status 1 ready --json
{"order":"1","schema_version":"riverside-bikes-v1","status":"ready","...":"..."}
```
exit: 0

### O-11
Refuse a move the rules do not allow.
```console
$ riverside order status 1 placed --json
error: order 1 cannot go from ready to placed...
```
exit: 1

### O-12
Mark an order collected.
```console
$ riverside order status 1 collected --json
{"order":"1","schema_version":"riverside-bikes-v1","status":"collected","...":"..."}
```
exit: 0

### O-13
List orders for the staff, newest last.
```console
$ riverside orders --json
{"orders":[{"order":"1","status":"collected","total":"37.00","...":"..."},{"order":"2","status":"cancelled","total":"55.00","...":"..."}],"schema_version":"riverside-bikes-v1"}
```
exit: 0

### B-01
Book a tune-up.
```console
$ riverside booking add --service SV-TUNE --day 2099-06-03 --name Ada --phone 555-0101 --problem "Gears slip" --json
{"booking":"1","day":"2099-06-03","schema_version":"riverside-bikes-v1","service":"SV-TUNE","status":"booked","...":"..."}
```
exit: 0

### B-02
Book a second slot on the same day.
```console
$ riverside booking add --service SV-SAFE --day 2099-06-03 --name Bo --phone 555-0102 --problem "Squeaky brakes" --json
{"booking":"2","day":"2099-06-03","schema_version":"riverside-bikes-v1","service":"SV-SAFE","status":"booked","...":"..."}
```
exit: 0

### B-03
Book the last slot of the day.
```console
$ riverside booking add --service SV-FULL --day 2099-06-03 --name Cy --phone 555-0103 --problem "Yearly service" --json
{"booking":"3","day":"2099-06-03","schema_version":"riverside-bikes-v1","service":"SV-FULL","status":"booked","...":"..."}
```
exit: 0

### B-04
Refuse a booking on a full day.
```console
$ riverside booking add --service SV-SAFE --day 2099-06-03 --name Di --phone 555-0104 --problem "Flat tyre" --json
error: no workshop slot left on 2099-06-03...
```
exit: 1

### B-05
Refuse an unknown service.
```console
$ riverside booking add --service SV-NONE --day 2099-06-04 --name Di --phone 555-0104 --problem "Flat tyre" --json
error: unknown service SV-NONE...
```
exit: 1

### B-09
Refuse a booking on a day the shop is closed (Sunday 2099-06-07; Sunday and Monday are closed), naming the next open day.
```console
$ riverside booking add --service SV-SAFE --day 2099-06-07 --name Di --phone 555-0104 --problem "Flat tyre" --json
error: the shop is closed on 2099-06-07; the next open day is 2099-06-09...
```
exit: 1

### B-06
Move a booking into the workshop.
```console
$ riverside booking status 1 in-workshop --json
{"booking":"1","schema_version":"riverside-bikes-v1","status":"in-workshop","...":"..."}
```
exit: 0

### B-07
Cancel a booking; its slot is free again.
```console
$ riverside booking status 2 cancelled --json
{"booking":"2","schema_version":"riverside-bikes-v1","status":"cancelled","...":"..."}
```
exit: 0

### B-08
List a day's bookings for the staff, with the slots left.
```console
$ riverside bookings --day 2099-06-03 --json
{"bookings":[{"booking":"1","service":"SV-TUNE","status":"in-workshop","...":"..."},{"booking":"2","service":"SV-SAFE","status":"cancelled","...":"..."},{"booking":"3","service":"SV-FULL","status":"booked","...":"..."}],"day":"2099-06-03","schema_version":"riverside-bikes-v1","slots_left":1,"...":"..."}
```
exit: 0

### S-01
Staff edit an item's price and stock.
```console
$ riverside item set RB-PRT-001 --price 8.00 --stock 50 --json
{"price":"8.00","schema_version":"riverside-bikes-v1","sku":"RB-PRT-001","stock":50,"...":"..."}
```
exit: 0

### S-02
Refuse a price that is not dollars with two decimals.
```console
$ riverside item set RB-PRT-001 --price -1 --json
error: price must be dollars with two decimals...
```
exit: 1

### S-03
Set the staff passcode for the staff pages.
```console
$ riverside staff-passcode set 4321 --json
{"schema_version":"riverside-bikes-v1","staff_passcode":"set"}
```
exit: 0

### P-01
Start the pages; the server answers when this returns.
```console
$ riverside start --json
{"schema_version":"riverside-bikes-v1","status":"running","url":"http://localhost:{PORT}/","...":"..."}
```
exit: 0

### U-01
An item page offers the add-to-basket form.
```ui
GET http://localhost:{PORT}/item/RB-PRT-001
{"fields":[{"id":"qty","label":"Quantity","kind":"text","required":true}],"buttons":["Add to basket"]}
```

### U-02
The order page asks for a name and a phone number.
```ui
GET http://localhost:{PORT}/order
{"fields":[{"id":"name","label":"Name","kind":"text","required":true},{"id":"phone","label":"Phone","kind":"text","required":true}],"buttons":["Place order"]}
```

### U-03
The booking page offers the service menu, a day, contact details and the problem.
```ui
GET http://localhost:{PORT}/book
{"fields":[{"id":"service","label":"Service","kind":"choice","required":true,"options":["Safety check","Tune-up","Full service"]},{"id":"day","label":"Day","kind":"text","required":true},{"id":"name","label":"Name","kind":"text","required":true},{"id":"phone","label":"Phone","kind":"text","required":true},{"id":"problem","label":"Problem","kind":"textarea"}],"buttons":["Book"]}
```

### U-04
The staff pages ask for the passcode first.
```ui
GET http://localhost:{PORT}/staff
{"fields":[{"id":"passcode","label":"Staff passcode","kind":"text","required":true}],"buttons":["Sign in"]}
```

### P-02
Stop the server.
```console
$ riverside stop
```
exit: 0

### P-03
Stop again with no server running: still exit 0.
```console
$ riverside stop
```
exit: 0

### P-04
Data survives the stop.
```console
$ riverside item show RB-PRT-001 --json
{"category":"parts","name":"Inner tube 700c","price":"8.00","schema_version":"riverside-bikes-v1","sku":"RB-PRT-001","stock":50,"...":"..."}
```
exit: 0
