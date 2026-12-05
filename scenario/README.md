# The Riverside Bikes scenario

**The shop.** Riverside Bikes is a small independent bike shop by a river
path: it sells bikes, parts and accessories, hires bikes by the day, and
repairs and tunes bikes in its workshop. It wants a simple online shop of its
own, not a marketplace listing.

**Who.** Roles, not people; one person or one tool may hold several.

| Seat | Who in the shop | In the run |
|---|---|---|
| O, owner | runs the business, hosts the app, the only approver | approves the build and the shaped change; decides what is served |
| A, admin | runs the shop day to day: stock, prices, orders, bookings | asks for the change in plain words; loads the price sheet; checks the live page |
| C, contractor | an outside developer with the shaping scope | builds the app from the specs, then shapes it; never approves |

**What the starter does.**

In the starter:

1. Shop details: address, phone, opening hours.
2. A catalogue of bikes, parts and accessories, each with a stock code, a
   price and the number in stock; bikes for hire shown with a day rate.
3. A service menu with prices (for example a safety check, a tune-up, a full
   service).
4. A basket and an order: the customer adds items, gives a name and a phone
   number, and places the order; it is paid in the shop or on collection.
   Placing an order reserves the stock and gives an order number.
5. A repair or tune-up booking: a service from the menu, a day, a name, a
   phone number and the bike's problem in a line; a day has a fixed number
   of workshop slots.
6. Staff views behind one staff passcode set at install: orders with a
   status (placed, ready, collected, cancelled), bookings with a status
   (booked, in the workshop, done, cancelled), and editing of stock and
   prices one item at a time.

Not in the starter: taking payment online; customer accounts; delivery;
booking a hire bike online (hire is arranged in the shop); discounts and
vouchers; email or text notifications; more than one shop. Each is a
later shaping pass, and taking payment online is the first a fuller version
adds.

**The run, in two acts.** Every step between seats is a message over
`bashy chat` in the circle's store or the owner's approval on the owner's
line; nobody types a task to an agent: each seat's director, an agent holding that seat's steward seat, starts it.

Act 1, the build. The owner asks the contractor to build Riverside Bikes from
`spec/` at the series' pinned commit. The contractor's agent builds it in a
work copy through the spec's dag; the judge passes; the owner approves;
the app is served on the owner's line. Measured: the time to the first
working app.

Act 2, the change. The admin has an email from the shop's distributor with
the new-season price sheet (`admin/`, fake data). About two dozen
prices change, too many to edit one by one before the weekend.

1. The admin's agent reads the email and the sheet in its clone and asks the
   contractor, in chat, for a price import in the staff view, naming the
   sheet by its path in the repository. **The headline clock starts with
   this message.**
2. The contractor's agent shapes the change in a work copy: the staff view
   takes a price sheet, shows what would change (old price, new price, and
   stock codes it does not know, which are skipped and listed), and applies
   it when confirmed. It adds contract assertions for the import and
   verifies; the candidate waits on the owner's line.
3. The owner reviews and approves; the served app follows the owner's line.
4. The admin loads the sheet through the staff view and confirms.
5. **The clock stops** when the public catalogue page shows the new prices.

The one visible change: a price import in the staff view, and new prices on
the catalogue.

**The admin's files** (`admin/`, all fake, with a README saying so):
`request.txt`, the distributor's email; `new-season-prices.csv`, columns
`sku,name,price`, prices in dollars with two decimals, the rows matching the
seed catalogue in `spec/examples/`, plus one stock code the shop does not carry (the
import skips and lists it). The contractor may read the whole sheet; a real
shop's sheet would stay on the admin's machine and the contractor would get
only its columns.

**Lanes.** This scenario runs two ways: with three real vendor agents (results under `results/` and `runs/`), and as a deterministic test in bashy with genie on a controlled model in every seat. Nothing in either names this shop, so another starter is another spec folder.
