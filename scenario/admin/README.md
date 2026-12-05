# The admin's files (fake data)

Everything in this folder is invented for the Riverside Bikes scenario. No
real shop, distributor, person, address or price is meant.

- `request.txt`: the email the shop's admin received from its distributor.
- `new-season-prices.csv`: the price sheet the email refers to. Columns
  `sku,name,price`; prices in dollars with two decimals. One stock code is
  one the shop does not carry; the import skips it and lists it.

In the run, the admin's agent reads these from its clone and points the
contractor at the sheet by its path. In a real shop the sheet would stay on
the admin's own machine and the contractor would be given only its columns.
