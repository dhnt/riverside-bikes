package main

import (
	"embed"
	"fmt"
	"html"
	"net/http"
	"strconv"
	"strings"
	"sync"
)

//go:embed assets/app.js
var frontendFS embed.FS

var sessions = struct {
	sync.Mutex
	staff   map[string]bool
	baskets map[string]map[string]int
}{
	staff:   map[string]bool{},
	baskets: map[string]map[string]int{},
}

func esc(s string) string { return html.EscapeString(s) }

func page(title, body string) string {
	return fmt.Sprintf(`<!doctype html>
<html lang="en">
<head><meta charset="utf-8"><title>%s — Riverside Bikes</title></head>
<body>
%s
<script src="/app.js"></script>
</body>
</html>
`, esc(title), body)
}

func handleAppJS(w http.ResponseWriter, r *http.Request) {
	data, err := frontendFS.ReadFile("assets/app.js")
	if err != nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "application/javascript")
	_, _ = w.Write(data)
}

func handleHome(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	s := load()
	var b strings.Builder
	fmt.Fprintf(&b, "<h1>%s</h1>\n", esc(s.Shop.Name))
	fmt.Fprintf(&b, "<p>%s · %s</p>\n", esc(s.Shop.Address), esc(s.Shop.Phone))
	b.WriteString("<h2>Opening hours</h2>\n<ul>\n")
	for _, h := range s.Shop.Hours {
		if h.Closed {
			fmt.Fprintf(&b, "<li>%s: closed</li>\n", esc(h.Days))
		} else {
			fmt.Fprintf(&b, "<li>%s: %s–%s</li>\n", esc(h.Days), esc(h.Open), esc(h.Close))
		}
	}
	b.WriteString("</ul>\n<h2>Catalogue</h2>\n<ul>\n")
	for _, it := range s.Items {
		fmt.Fprintf(&b, "<li><a href=\"/item/%s\">%s</a> %s</li>\n",
			esc(it.SKU), esc(it.Name), esc(it.Price))
	}
	b.WriteString("</ul>\n<h2>Workshop services</h2>\n<ul>\n")
	for _, sv := range s.Services {
		fmt.Fprintf(&b, "<li>%s — %s</li>\n", esc(sv.Name), esc(sv.Price))
	}
	b.WriteString("</ul>\n")
	b.WriteString("<p><a href=\"/order\">Basket and order</a> · <a href=\"/book\">Book a service</a> · <a href=\"/staff\">Staff</a></p>\n")
	_, _ = fmt.Fprint(w, page("Shop", b.String()))
}

func handleItem(w http.ResponseWriter, r *http.Request) {
	sku := strings.TrimPrefix(r.URL.Path, "/item/")
	s := load()
	it := s.itemBySKU(sku)
	if it == nil {
		http.NotFound(w, r)
		return
	}
	if r.Method == http.MethodPost {
		if it.Category == "hire" {
			http.Error(w, "hire items are arranged in the shop", http.StatusBadRequest)
			return
		}
		if err := r.ParseForm(); err == nil {
			qty := 0
			if v, err := strconv.Atoi(r.FormValue("qty")); err == nil && v > 0 {
				qty = v
			}
			if qty > 0 {
				sess := sessionFor(w, r)
				sessions.Lock()
				if sessions.baskets[sess] == nil {
					sessions.baskets[sess] = map[string]int{}
				}
				sessions.baskets[sess][sku] += qty
				sessions.Unlock()
			}
		}
		http.Redirect(w, r, "/order", http.StatusSeeOther)
		return
	}
	var b strings.Builder
	fmt.Fprintf(&b, "<h1>%s</h1>\n<p>%s</p>\n", esc(it.Name), esc(it.Category))
	fmt.Fprintf(&b, "<p>Price: $%s</p>\n", esc(it.Price))
	if it.Stock > 0 {
		fmt.Fprintf(&b, "<p>%d in stock</p>\n", it.Stock)
	} else {
		b.WriteString("<p>Sold out</p>\n")
	}
	if it.Category != "hire" {
		b.WriteString("<form method=\"post\" action=\"/item/" + esc(it.SKU) + "\">\n" +
			"<label for=\"qty\">Quantity</label>\n" +
			"<input id=\"qty\" name=\"qty\" type=\"text\" required>\n" +
			"<button type=\"submit\">Add to basket</button>\n</form>\n")
	}
	_, _ = fmt.Fprint(w, page(it.Name, b.String()))
}

func sessionFor(w http.ResponseWriter, r *http.Request) string {
	if c, err := r.Cookie("riverside_sess"); err == nil && c.Value != "" {
		return c.Value
	}
	sess := randomToken()
	http.SetCookie(w, &http.Cookie{Name: "riverside_sess", Value: sess, Path: "/"})
	return sess
}

func basketFor(r *http.Request) map[string]int {
	c, err := r.Cookie("riverside_sess")
	if err != nil {
		return map[string]int{}
	}
	sessions.Lock()
	defer sessions.Unlock()
	out := map[string]int{}
	for k, v := range sessions.baskets[c.Value] {
		out[k] = v
	}
	return out
}

func handleOrder(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		_ = r.ParseForm()
		name := r.FormValue("name")
		phone := r.FormValue("phone")
		basket := basketFor(r)
		if len(basket) == 0 {
			http.Error(w, "basket is empty", http.StatusBadRequest)
			return
		}
		s := load()
		total := 0
		lines := []OrderLine{}
		for sku, qty := range basket {
			it := s.itemBySKU(sku)
			if it == nil {
				http.Error(w, "unknown item "+sku, http.StatusBadRequest)
				return
			}
			if it.Category == "hire" {
				http.Error(w, sku+" is hired in the shop", http.StatusBadRequest)
				return
			}
			if qty > it.Stock {
				http.Error(w, "not enough stock for "+sku, http.StatusBadRequest)
				return
			}
			cents, err := priceCents(it.Price)
			if err != nil {
				http.Error(w, "bad price for "+sku, http.StatusBadRequest)
				return
			}
			total += cents * qty
			lines = append(lines, OrderLine{SKU: sku, Qty: qty, Price: it.Price})
		}
		var placed Order
		err := mutate(func(st *State) error {
			// Re-check against fresh stock.
			for _, line := range lines {
				it := st.itemBySKU(line.SKU)
				if it == nil || line.Qty > it.Stock {
					return fmt.Errorf("not enough stock for %s", line.SKU)
				}
				it.Stock -= line.Qty
			}
			id := strconv.Itoa(st.NextOrder)
			st.NextOrder++
			placed = Order{Order: id, Name: name, Phone: phone,
				Status: "placed", Total: formatCents(total), Items: lines}
			st.Orders = append(st.Orders, placed)
			return nil
		})
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if c, err := r.Cookie("riverside_sess"); err == nil {
			sessions.Lock()
			delete(sessions.baskets, c.Value)
			sessions.Unlock()
		}
		body := fmt.Sprintf("<h1>Order placed</h1>\n<p>Order %s — total $%s. Please pay in the shop or on collection.</p>\n",
			esc(placed.Order), esc(placed.Total))
		_, _ = fmt.Fprint(w, page("Order placed", body))
		return
	}
	basket := basketFor(r)
	s := load()
	var b strings.Builder
	b.WriteString("<h1>Basket and order</h1>\n")
	if len(basket) == 0 {
		b.WriteString("<p>Your basket is empty.</p>\n")
	} else {
		b.WriteString("<h2>Basket</h2>\n<ul>\n")
		for sku, qty := range basket {
			name := sku
			if it := s.itemBySKU(sku); it != nil {
				name = it.Name
			}
			fmt.Fprintf(&b, "<li>%s × %d</li>\n", esc(name), qty)
		}
		b.WriteString("</ul>\n")
	}
	b.WriteString("<form method=\"post\" action=\"/order\">\n" +
		"<label for=\"name\">Name</label>\n" +
		"<input id=\"name\" name=\"name\" type=\"text\" required>\n" +
		"<label for=\"phone\">Phone</label>\n" +
		"<input id=\"phone\" name=\"phone\" type=\"text\" required>\n" +
		"<button type=\"submit\">Place order</button>\n</form>\n")
	_, _ = fmt.Fprint(w, page("Order", b.String()))
}

func handleBook(w http.ResponseWriter, r *http.Request) {
	s := load()
	if r.Method == http.MethodPost {
		_ = r.ParseForm()
		service := r.FormValue("service")
		day := r.FormValue("day")
		name := r.FormValue("name")
		phone := r.FormValue("phone")
		problem := r.FormValue("problem")
		var created Booking
		err := mutate(func(st *State) error {
			if st.serviceByCode(service) == nil {
				return fmt.Errorf("unknown service %s", service)
			}
			if err := checkBookingDay(st.Shop.Hours, day); err != nil {
				return err
			}
			held := 0
			for _, bk := range st.Bookings {
				if bk.Day == day && bk.Status != "cancelled" {
					held++
				}
			}
			if held >= st.Workshop.SlotsPerDay {
				return fmt.Errorf("no workshop slot left on %s", day)
			}
			id := strconv.Itoa(st.NextBooking)
			st.NextBooking++
			created = Booking{Booking: id, Service: service, Day: day,
				Name: name, Phone: phone, Problem: problem, Status: "booked"}
			st.Bookings = append(st.Bookings, created)
			return nil
		})
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		body := fmt.Sprintf("<h1>Booking confirmed</h1>\n<p>Booking %s on %s.</p>\n",
			esc(created.Booking), esc(created.Day))
		_, _ = fmt.Fprint(w, page("Booked", body))
		return
	}
	var b strings.Builder
	b.WriteString("<h1>Book a workshop service</h1>\n<form method=\"post\" action=\"/book\">\n")
	b.WriteString("<label for=\"service\">Service</label>\n<select id=\"service\" name=\"service\" required>\n")
	for i := range s.Services {
		fmt.Fprintf(&b, "<option value=\"%s\">%s</option>\n", esc(s.Services[i].Code), esc(s.Services[i].Name))
	}
	b.WriteString("</select>\n")
	b.WriteString("<label for=\"day\">Day</label>\n<input id=\"day\" name=\"day\" type=\"text\" required>\n")
	b.WriteString("<label for=\"name\">Name</label>\n<input id=\"name\" name=\"name\" type=\"text\" required>\n")
	b.WriteString("<label for=\"phone\">Phone</label>\n<input id=\"phone\" name=\"phone\" type=\"text\" required>\n")
	b.WriteString("<label for=\"problem\">Problem</label>\n<textarea id=\"problem\" name=\"problem\"></textarea>\n")
	b.WriteString("<button type=\"submit\">Book</button>\n</form>\n")
	_, _ = fmt.Fprint(w, page("Book", b.String()))
}

func staffLoggedIn(r *http.Request) bool {
	c, err := r.Cookie("riverside_staff")
	if err != nil {
		return false
	}
	sessions.Lock()
	defer sessions.Unlock()
	return sessions.staff[c.Value]
}

func handleStaff(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		_ = r.ParseForm()
		s := load()
		if v := r.FormValue("passcode"); v != "" {
			if s.StaffPasscode != "" && v == s.StaffPasscode {
				tok := randomToken()
				sessions.Lock()
				sessions.staff[tok] = true
				sessions.Unlock()
				http.SetCookie(w, &http.Cookie{Name: "riverside_staff", Value: tok, Path: "/staff"})
				http.Redirect(w, r, "/staff", http.StatusSeeOther)
				return
			}
		}
		// Staff actions (authenticated).
		if staffLoggedIn(r) {
			if err := staffAction(r, s); err == nil {
				http.Redirect(w, r, "/staff", http.StatusSeeOther)
				return
			} else {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
		}
		http.Error(w, "wrong staff passcode", http.StatusUnauthorized)
		return
	}
	if !staffLoggedIn(r) {
		body := "<h1>Staff sign in</h1>\n<form method=\"post\" action=\"/staff\">\n" +
			"<label for=\"passcode\">Staff passcode</label>\n" +
			"<input id=\"passcode\" name=\"passcode\" type=\"text\" required>\n" +
			"<button type=\"submit\">Sign in</button>\n</form>\n"
		_, _ = fmt.Fprint(w, page("Staff sign in", body))
		return
	}
	s := load()
	var b strings.Builder
	b.WriteString("<h1>Staff</h1>\n")
	b.WriteString("<h2>Orders</h2>\n<ul>\n")
	for _, o := range s.Orders {
		fmt.Fprintf(&b, "<li>Order %s — %s — %s — $%s</li>\n",
			esc(o.Order), esc(o.Status), esc(o.Name), esc(o.Total))
	}
	b.WriteString("</ul>\n")
	b.WriteString("<h2>Bookings</h2>\n<ul>\n")
	for _, bk := range s.Bookings {
		fmt.Fprintf(&b, "<li>Booking %s — %s — %s — %s</li>\n",
			esc(bk.Booking), esc(bk.Day), esc(bk.Service), esc(bk.Status))
	}
	b.WriteString("</ul>\n")
	b.WriteString("<h2>Items</h2>\n<ul>\n")
	for _, it := range s.Items {
		fmt.Fprintf(&b, "<li>%s — %s — $%s — %d in stock</li>\n",
			esc(it.SKU), esc(it.Name), esc(it.Price), it.Stock)
	}
	b.WriteString("</ul>\n")
	_, _ = fmt.Fprint(w, page("Staff", b.String()))
}

func staffAction(r *http.Request, s *State) error {
	if status := r.FormValue("order_status"); status != "" {
		id := r.FormValue("order_id")
		return mutate(func(st *State) error {
			o := st.orderByID(id)
			if o == nil {
				return fmt.Errorf("unknown order %s", id)
			}
			if !orderAllowed(o.Status, status) {
				return fmt.Errorf("order %s cannot go from %s to %s", id, o.Status, status)
			}
			if status == "cancelled" {
				for _, line := range o.Items {
					if it := st.itemBySKU(line.SKU); it != nil {
						it.Stock += line.Qty
					}
				}
			}
			o.Status = status
			return nil
		})
	}
	if status := r.FormValue("booking_status"); status != "" {
		id := r.FormValue("booking_id")
		return mutate(func(st *State) error {
			bk := st.bookingByID(id)
			if bk == nil {
				return fmt.Errorf("unknown booking %s", id)
			}
			if !bookingAllowed(bk.Status, status) {
				return fmt.Errorf("booking %s cannot go from %s to %s", id, bk.Status, status)
			}
			bk.Status = status
			return nil
		})
	}
	if sku := r.FormValue("item_sku"); sku != "" {
		return mutate(func(st *State) error {
			it := st.itemBySKU(sku)
			if it == nil {
				return fmt.Errorf("unknown item %s", sku)
			}
			if price := r.FormValue("item_price"); price != "" {
				if _, err := priceCents(price); err != nil {
					return fmt.Errorf("price must be dollars with two decimals")
				}
				it.Price = price
			}
			if stock := r.FormValue("item_stock"); stock != "" {
				n, err := strconv.Atoi(stock)
				if err != nil || n < 0 {
					return fmt.Errorf("stock must be a whole number")
				}
				it.Stock = n
			}
			return nil
		})
	}
	return fmt.Errorf("unknown staff action")
}
