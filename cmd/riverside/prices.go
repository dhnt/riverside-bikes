package main

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"strings"
)

// priceRow is one row of a distributor's price sheet.
type priceRow struct {
	line  int
	sku   string
	price string
}

// readPriceSheet reads a CSV price sheet with the header sku,name,price
// (columns in any order; extra columns ignored). Every price must be
// dollars with two decimals; any bad row refuses the whole sheet.
func readPriceSheet(path string) ([]priceRow, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("cannot read price sheet %s: %v", path, err)
	}
	defer f.Close()
	r := csv.NewReader(f)
	r.FieldsPerRecord = -1
	r.TrimLeadingSpace = true
	header, err := r.Read()
	if err != nil {
		return nil, fmt.Errorf("cannot read price sheet %s: no header", path)
	}
	col := map[string]int{}
	for i, h := range header {
		h = strings.ToLower(strings.TrimSpace(strings.TrimPrefix(h, "\ufeff")))
		col[h] = i
	}
	for _, need := range []string{"sku", "name", "price"} {
		if _, ok := col[need]; !ok {
			return nil, fmt.Errorf("cannot read price sheet %s: header must be sku,name,price", path)
		}
	}
	var rows []priceRow
	seen := map[string]int{}
	line := 1
	for {
		rec, err := r.Read()
		if err == io.EOF {
			break
		}
		line++
		if err != nil {
			return nil, fmt.Errorf("cannot read price sheet %s: %v", path, err)
		}
		if len(rec) == 1 && strings.TrimSpace(rec[0]) == "" {
			continue // blank line
		}
		get := func(name string) string {
			i := col[name]
			if i >= len(rec) {
				return ""
			}
			return strings.TrimSpace(rec[i])
		}
		row := priceRow{line: line, sku: get("sku"), price: get("price")}
		if row.sku == "" {
			return nil, fmt.Errorf("price sheet line %d: missing sku", line)
		}
		if _, err := priceCents(row.price); err != nil {
			return nil, fmt.Errorf("price sheet line %d (%s): price must be dollars with two decimals", line, row.sku)
		}
		if prev, dup := seen[row.sku]; dup {
			return nil, fmt.Errorf("price sheet line %d: %s already listed on line %d", line, row.sku, prev)
		}
		seen[row.sku] = line
		rows = append(rows, row)
	}
	return rows, nil
}

func cmdPrices(args []string) {
	if len(args) < 1 || args[0] != "import" {
		fail("prices needs a subcommand: import FILE [--preview]")
	}
	known := map[string]bool{"json": true, "preview": true}
	// --preview is a switch: normalise it so parseFlags does not take a value.
	preview := false
	var rest []string
	for _, a := range args[1:] {
		if a == "--preview" {
			preview = true
			continue
		}
		rest = append(rest, a)
	}
	_, pos := parseFlags(rest, nil, known)
	if len(pos) != 1 {
		fail("prices import needs one price sheet FILE")
	}
	rows, err := readPriceSheet(pos[0])
	if err != nil {
		fail("%s", err.Error())
	}

	var out map[string]any
	apply := func(s *State) error {
		changes := []map[string]any{}
		skipped := []string{}
		applied := 0
		for _, row := range rows {
			it := s.itemBySKU(row.sku)
			if it == nil {
				skipped = append(skipped, row.sku)
				continue
			}
			applied++
			if it.Price != row.price {
				changes = append(changes, map[string]any{"sku": it.SKU, "name": it.Name, "old_price": it.Price, "new_price": row.price})
			}
			if !preview {
				it.Price = row.price
			}
		}
		out = map[string]any{
			"changed":       len(changes),
			"changes":       changes,
			"skipped":       skipped,
			"names_changed": false,
			"note":          "only sku and price are applied; item names are kept",
			"preview":       preview,
		}
		if !preview {
			out["applied"] = applied
		}
		return nil
	}
	if preview {
		apply(load())
	} else if err := mutate(apply); err != nil {
		fail("cannot save: %v", err)
	}
	printJSON(out)
}
