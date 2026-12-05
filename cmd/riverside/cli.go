package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// printJSON writes one JSON object on one line.
func printJSON(v map[string]any) {
	v["schema_version"] = schemaVersion
	data, _ := json.Marshal(v)
	fmt.Println(string(data))
}

func fail(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "error: "+format+"\n", args...)
	os.Exit(1)
}

// parseFlags splits args into flags and positionals. Both
// "--flag value" and "--flag=value" are accepted; flags listed in multi
// may repeat and collect every value (e.g. --item).
func parseFlags(args []string, multi map[string]bool, known map[string]bool) (map[string][]string, []string) {
	vals := map[string][]string{}
	var pos []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if !strings.HasPrefix(a, "--") || len(a) == 2 {
			pos = append(pos, a)
			continue
		}
		name := a[2:]
		value := ""
		hasEq := false
		if eq := strings.IndexByte(name, '='); eq >= 0 {
			value = name[eq+1:]
			name = name[:eq]
			hasEq = true
		}
		if known != nil && !known[name] {
			fail("unknown flag --%s", name)
		}
		if name == "json" && !hasEq {
			vals["json"] = append(vals["json"], "true")
			continue
		}
		if !hasEq {
			if i+1 >= len(args) {
				fail("flag --%s needs a value", name)
			}
			i++
			value = args[i]
		}
		vals[name] = append(vals[name], value)
		_ = multi
	}
	return vals, pos
}

func one(flags map[string][]string, name string) (string, bool) {
	v, ok := flags[name]
	if !ok || len(v) == 0 {
		return "", false
	}
	return v[0], true
}

func mustOne(flags map[string][]string, name string) string {
	v, ok := one(flags, name)
	if !ok {
		fail("missing --%s", name)
	}
	return v
}

func unknownOK() map[string]bool { return nil }

func main() {
	if len(os.Args) < 2 {
		fail("no command; try: shop, hours, catalogue, item, services, order, booking, bookings, orders, load, staff-passcode, start, stop")
	}
	verb := os.Args[1]
	args := os.Args[2:]
	switch verb {
	case "--json":
		// e.g. `riverside --json shop` is not used; ignore stray.
		main()
	case "serve":
		serveForever()
	case "load":
		cmdLoad(args)
	case "shop":
		cmdShop(args)
	case "hours":
		cmdHours(args)
	case "catalogue":
		cmdCatalogue(args)
	case "item":
		cmdItem(args)
	case "services":
		cmdServices(args)
	case "order":
		cmdOrder(args)
	case "orders":
		cmdOrders(args)
	case "booking":
		cmdBooking(args)
	case "bookings":
		cmdBookings(args)
	case "staff-passcode":
		cmdStaffPasscode(args)
	case "start":
		cmdStart(args)
	case "stop":
		cmdStop(args)
	default:
		fail("unknown command %s", verb)
	}
}

func cmdLoad(args []string) {
	flags, pos := parseFlags(args, nil, nil)
	_ = flags
	if len(pos) < 1 {
		fail("load needs a file")
	}
	data, err := os.ReadFile(pos[0])
	if err != nil {
		fail("cannot read %s", pos[0])
	}
	var incoming struct {
		Shop     Shop      `json:"shop"`
		Workshop Workshop  `json:"workshop"`
		Services []Service `json:"services"`
		Items    []Item    `json:"items"`
	}
	if json.Unmarshal(data, &incoming) != nil {
		fail("bad shop file %s", pos[0])
	}
	s := load()
	s.Shop = incoming.Shop
	s.Workshop = incoming.Workshop
	s.Services = incoming.Services
	s.Items = incoming.Items
	if s.Services == nil {
		s.Services = []Service{}
	}
	if s.Items == nil {
		s.Items = []Item{}
	}
	if s.Orders == nil {
		s.Orders = []Order{}
	}
	if s.Bookings == nil {
		s.Bookings = []Booking{}
	}
	if err := s.save(); err != nil {
		fail("cannot save shop data: %v", err)
	}
	printJSON(map[string]any{"items": len(s.Items), "services": len(s.Services)})
}

func cmdShop(args []string) {
	parseFlags(args, nil, nil)
	s := load()
	hours := s.Shop.Hours
	if hours == nil {
		hours = []Hour{}
	}
	printJSON(map[string]any{
		"name":    s.Shop.Name,
		"address": s.Shop.Address,
		"phone":   s.Shop.Phone,
		"hours":   hours,
	})
}

// cmdHours handles `hours set DAY --open HH:MM --close HH:MM`: it sets one
// day's opening hours and changes nothing else.
func cmdHours(args []string) {
	if len(args) < 1 || args[0] != "set" {
		fail("hours needs a subcommand: set")
	}
	flags, pos := parseFlags(args[1:], nil, map[string]bool{"open": true, "close": true, "json": true})
	if len(pos) != 1 {
		fail("hours set needs one day (Mon to Sun)")
	}
	open := mustOne(flags, "open")
	close := mustOne(flags, "close")
	var entry Hour
	err := mutate(func(s *State) error {
		hours, err := setDayHours(s.Shop.Hours, pos[0], open, close)
		if err != nil {
			return err
		}
		s.Shop.Hours = hours
		entry = Hour{Days: pos[0], Open: open, Close: close}
		return nil
	})
	if err != nil {
		fail("%v", err)
	}
	printJSON(map[string]any{"day": entry.Days, "open": entry.Open, "close": entry.Close})
}

func cmdCatalogue(args []string) {
	flags, _ := parseFlags(args, nil, nil)
	category, ok := one(flags, "category")
	if !ok {
		fail("missing --category")
	}
	s := load()
	items := []Item{}
	for _, it := range s.Items {
		if it.Category == category {
			items = append(items, it)
		}
	}
	printJSON(map[string]any{"items": items})
}

func cmdItem(args []string) {
	if len(args) < 1 {
		fail("item needs a subcommand: show, set")
	}
	switch args[0] {
	case "show":
		flags, pos := parseFlags(args[1:], nil, nil)
		_ = flags
		if len(pos) < 1 {
			fail("item show needs a sku")
		}
		s := load()
		it := s.itemBySKU(pos[0])
		if it == nil {
			fail("unknown item %s", pos[0])
		}
		printJSON(map[string]any{
			"sku": it.SKU, "name": it.Name, "category": it.Category,
			"price": it.Price, "stock": it.Stock,
		})
	case "set":
		flags, pos := parseFlags(args[1:], nil, nil)
		if len(pos) < 1 {
			fail("item set needs a sku")
		}
		s := load()
		it := s.itemBySKU(pos[0])
		if it == nil {
			fail("unknown item %s", pos[0])
		}
		if price, ok := one(flags, "price"); ok {
			if _, err := priceCents(price); err != nil {
				fail("price must be dollars with two decimals")
			}
			it.Price = price
		}
		if stock, ok := one(flags, "stock"); ok {
			n, err := strconv.Atoi(stock)
			if err != nil || n < 0 {
				fail("stock must be a whole number")
			}
			it.Stock = n
		}
		if err := s.save(); err != nil {
			fail("cannot save: %v", err)
		}
		printJSON(map[string]any{"sku": it.SKU, "price": it.Price, "stock": it.Stock})
	default:
		fail("item needs a subcommand: show, set")
	}
}

func cmdServices(args []string) {
	parseFlags(args, nil, nil)
	s := load()
	services := s.Services
	if services == nil {
		services = []Service{}
	}
	printJSON(map[string]any{"services": services})
}

func cmdOrders(args []string) {
	parseFlags(args, nil, nil)
	s := load()
	orders := []map[string]any{}
	for _, o := range s.Orders {
		orders = append(orders, map[string]any{
			"order": o.Order, "status": o.Status, "total": o.Total,
		})
	}
	printJSON(map[string]any{"orders": orders})
}

func cmdOrder(args []string) {
	if len(args) < 1 {
		fail("order needs a subcommand: place, show, status")
	}
	switch args[0] {
	case "place":
		flags, _ := parseFlags(args[1:], map[string]bool{"item": true}, nil)
		name := mustOne(flags, "name")
		phone := mustOne(flags, "phone")
		raw := flags["item"]
		if len(raw) == 0 {
			fail("order place needs at least one --item SKU=QTY")
		}
		type line struct {
			sku string
			qty int
		}
		var lines []line
		qtyBySKU := map[string]int{}
		var order []string
		for _, r := range raw {
			parts := strings.SplitN(r, "=", 2)
			if len(parts) != 2 || parts[0] == "" {
				fail("bad --item %s (want SKU=QTY)", r)
			}
			q, err := strconv.Atoi(parts[1])
			if err != nil || q <= 0 {
				fail("bad quantity in --item %s", r)
			}
			if _, seen := qtyBySKU[parts[0]]; !seen {
				order = append(order, parts[0])
			}
			qtyBySKU[parts[0]] += q
		}
		for _, sku := range order {
			lines = append(lines, line{sku, qtyBySKU[sku]})
		}
		var placed Order
		err := mutate(func(s *State) error {
			total := 0
			orderLines := make([]OrderLine, 0, len(lines))
			for _, l := range lines {
				it := s.itemBySKU(l.sku)
				if it == nil {
					return fmt.Errorf("unknown item %s", l.sku)
				}
				if it.Category == "hire" {
					return fmt.Errorf("%s is hired in the shop", l.sku)
				}
				if l.qty > it.Stock {
					return fmt.Errorf("not enough stock for %s", l.sku)
				}
				cents, err := priceCents(it.Price)
				if err != nil {
					return fmt.Errorf("bad price for %s", l.sku)
				}
				total += cents * l.qty
				orderLines = append(orderLines, OrderLine{SKU: l.sku, Qty: l.qty, Price: it.Price})
			}
			for _, l := range lines {
				s.itemBySKU(l.sku).Stock -= l.qty
			}
			id := strconv.Itoa(s.NextOrder)
			s.NextOrder++
			placed = Order{
				Order: id, Name: name, Phone: phone,
				Status: "placed", Total: formatCents(total), Items: orderLines,
			}
			s.Orders = append(s.Orders, placed)
			return nil
		})
		if err != nil {
			fail("%s", err.Error())
		}
		printJSON(map[string]any{
			"order": placed.Order, "status": placed.Status, "total": placed.Total,
		})
	case "show":
		_, pos := parseFlags(args[1:], nil, nil)
		if len(pos) < 1 {
			fail("order show needs an order number")
		}
		s := load()
		o := s.orderByID(pos[0])
		if o == nil {
			fail("unknown order %s", pos[0])
		}
		printJSON(map[string]any{
			"order": o.Order, "name": o.Name, "phone": o.Phone,
			"status": o.Status, "total": o.Total, "items": o.Items,
		})
	case "status":
		_, pos := parseFlags(args[1:], nil, nil)
		if len(pos) < 2 {
			fail("order status needs an order number and a status")
		}
		var result Order
		err := mutate(func(s *State) error {
			o := s.orderByID(pos[0])
			if o == nil {
				return fmt.Errorf("unknown order %s", pos[0])
			}
			if !orderAllowed(o.Status, pos[1]) {
				return fmt.Errorf("order %s cannot go from %s to %s", o.Order, o.Status, pos[1])
			}
			if pos[1] == "cancelled" {
				for _, line := range o.Items {
					if it := s.itemBySKU(line.SKU); it != nil {
						it.Stock += line.Qty
					}
				}
			}
			o.Status = pos[1]
			result = *o
			return nil
		})
		if err != nil {
			fail("%s", err.Error())
		}
		printJSON(map[string]any{"order": result.Order, "status": result.Status})
	default:
		fail("order needs a subcommand: place, show, status")
	}
}

func cmdBooking(args []string) {
	if len(args) < 1 {
		fail("booking needs a subcommand: add, status")
	}
	switch args[0] {
	case "add":
		flags, _ := parseFlags(args[1:], nil, nil)
		service := mustOne(flags, "service")
		day := mustOne(flags, "day")
		name := mustOne(flags, "name")
		phone := mustOne(flags, "phone")
		problem, _ := one(flags, "problem")
		var created Booking
		err := mutate(func(s *State) error {
			if s.serviceByCode(service) == nil {
				return fmt.Errorf("unknown service %s", service)
			}
			if err := checkBookingDay(s.Shop.Hours, day); err != nil {
				return err
			}
			held := 0
			for _, b := range s.Bookings {
				if b.Day == day && b.Status != "cancelled" {
					held++
				}
			}
			if held >= s.Workshop.SlotsPerDay {
				return fmt.Errorf("no workshop slot left on %s", day)
			}
			id := strconv.Itoa(s.NextBooking)
			s.NextBooking++
			created = Booking{
				Booking: id, Service: service, Day: day, Name: name,
				Phone: phone, Problem: problem, Status: "booked",
			}
			s.Bookings = append(s.Bookings, created)
			return nil
		})
		if err != nil {
			fail("%s", err.Error())
		}
		printJSON(map[string]any{
			"booking": created.Booking, "service": created.Service,
			"day": created.Day, "status": created.Status,
		})
	case "status":
		_, pos := parseFlags(args[1:], nil, nil)
		if len(pos) < 2 {
			fail("booking status needs a booking number and a status")
		}
		var result Booking
		err := mutate(func(s *State) error {
			b := s.bookingByID(pos[0])
			if b == nil {
				return fmt.Errorf("unknown booking %s", pos[0])
			}
			if !bookingAllowed(b.Status, pos[1]) {
				return fmt.Errorf("booking %s cannot go from %s to %s", b.Booking, b.Status, pos[1])
			}
			b.Status = pos[1]
			result = *b
			return nil
		})
		if err != nil {
			fail("%s", err.Error())
		}
		printJSON(map[string]any{"booking": result.Booking, "status": result.Status})
	default:
		fail("booking needs a subcommand: add, status")
	}
}

func cmdBookings(args []string) {
	flags, _ := parseFlags(args, nil, nil)
	day := mustOne(flags, "day")
	s := load()
	bookings := []map[string]any{}
	held := 0
	for _, b := range s.Bookings {
		if b.Day != day {
			continue
		}
		bookings = append(bookings, map[string]any{
			"booking": b.Booking, "service": b.Service, "status": b.Status,
		})
		if b.Status != "cancelled" {
			held++
		}
	}
	slotsLeft := s.Workshop.SlotsPerDay - held
	if slotsLeft < 0 {
		slotsLeft = 0
	}
	printJSON(map[string]any{
		"day": day, "bookings": bookings, "slots_left": slotsLeft,
	})
}

func cmdStaffPasscode(args []string) {
	if len(args) < 1 || args[0] != "set" {
		fail("staff-passcode needs: set CODE")
	}
	if len(args) < 2 {
		fail("staff-passcode set needs a code")
	}
	code := args[1]
	if code == "" {
		fail("staff-passcode set needs a code")
	}
	if err := mutate(func(s *State) error {
		s.StaffPasscode = code
		return nil
	}); err != nil {
		fail("%s", err.Error())
	}
	// Closed object: exactly these keys.
	fmt.Println(`{"schema_version":"` + schemaVersion + `","staff_passcode":"set"}`)
}
