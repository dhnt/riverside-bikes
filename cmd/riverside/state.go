// Command riverside is the Riverside Bikes starter shop: a small bike
// shop's online shop (catalogue, basket, order, workshop booking, staff
// views) as one binary. Data lives in plain JSON files in the user's home
// directory and survives `riverside stop`.
package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
)

const schemaVersion = "riverside-bikes-v1"

type Hour struct {
	Days   string `json:"days"`
	Open   string `json:"open,omitempty"`
	Close  string `json:"close,omitempty"`
	Closed bool   `json:"closed,omitempty"`
}

type Shop struct {
	Name    string `json:"name"`
	Address string `json:"address"`
	Phone   string `json:"phone"`
	Hours   []Hour `json:"hours"`
}

type Workshop struct {
	SlotsPerDay int `json:"slots_per_day"`
}

type Service struct {
	Code  string `json:"code"`
	Name  string `json:"name"`
	Price string `json:"price"`
}

type Item struct {
	SKU      string `json:"sku"`
	Name     string `json:"name"`
	Category string `json:"category"`
	Price    string `json:"price"`
	Stock    int    `json:"stock"`
}

type OrderLine struct {
	SKU   string `json:"sku"`
	Qty   int    `json:"qty"`
	Price string `json:"price"`
}

type Order struct {
	Order  string      `json:"order"`
	Name   string      `json:"name"`
	Phone  string      `json:"phone"`
	Status string      `json:"status"`
	Total  string      `json:"total"`
	Items  []OrderLine `json:"items"`
}

type Booking struct {
	Booking string `json:"booking"`
	Service string `json:"service"`
	Day     string `json:"day"`
	Name    string `json:"name"`
	Phone   string `json:"phone"`
	Problem string `json:"problem"`
	Status  string `json:"status"`
}

// State is the whole shop kept in one plain JSON file in the user's home.
type State struct {
	SchemaVersion string    `json:"schema_version"`
	Shop          Shop      `json:"shop"`
	Workshop      Workshop  `json:"workshop"`
	Services      []Service `json:"services"`
	Items         []Item    `json:"items"`
	Orders        []Order   `json:"orders"`
	Bookings      []Booking `json:"bookings"`

	StaffPasscode string `json:"staff_passcode,omitempty"`
	NextOrder     int    `json:"next_order"`
	NextBooking   int    `json:"next_booking"`
}

var stateMu sync.Mutex

func newState() *State {
	return &State{SchemaVersion: schemaVersion, NextOrder: 1, NextBooking: 1}
}

func stateDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		home = "."
	}
	return filepath.Join(home, ".riverside")
}

func statePath() string { return filepath.Join(stateDir(), "state.json") }

// load returns the shop state. A fresh home yields an empty shop.
func load() *State {
	stateMu.Lock()
	defer stateMu.Unlock()
	return loadLocked()
}

func loadLocked() *State {
	data, err := os.ReadFile(statePath())
	if err != nil {
		return newState()
	}
	var s State
	if json.Unmarshal(data, &s) != nil {
		return newState()
	}
	if s.NextOrder < 1 {
		s.NextOrder = 1
	}
	if s.NextBooking < 1 {
		s.NextBooking = 1
	}
	return &s
}

// save persists the shop state atomically.
func (s *State) save() error {
	stateMu.Lock()
	defer stateMu.Unlock()
	if err := os.MkdirAll(stateDir(), 0o755); err != nil {
		return err
	}
	data, err := json.Marshal(s)
	if err != nil {
		return err
	}
	tmp := statePath() + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, statePath())
}

// mutate loads the state, applies fn, and saves it back.
func mutate(fn func(s *State) error) error {
	if err := os.MkdirAll(stateDir(), 0o755); err != nil {
		return err
	}
	stateMu.Lock()
	s := loadLocked()
	err := fn(s)
	if err != nil {
		stateMu.Unlock()
		return err
	}
	if err := s.persistLocked(); err != nil {
		stateMu.Unlock()
		return err
	}
	stateMu.Unlock()
	return nil
}

func (s *State) persistLocked() error {
	if err := os.MkdirAll(stateDir(), 0o755); err != nil {
		return err
	}
	data, err := json.Marshal(s)
	if err != nil {
		return err
	}
	tmp := statePath() + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, statePath())
}

func (s *State) itemBySKU(sku string) *Item {
	for i := range s.Items {
		if s.Items[i].SKU == sku {
			return &s.Items[i]
		}
	}
	return nil
}

func (s *State) serviceByCode(code string) *Service {
	for i := range s.Services {
		if s.Services[i].Code == code {
			return &s.Services[i]
		}
	}
	return nil
}

func (s *State) orderByID(id string) *Order {
	for i := range s.Orders {
		if s.Orders[i].Order == id {
			return &s.Orders[i]
		}
	}
	return nil
}

func (s *State) bookingByID(id string) *Booking {
	for i := range s.Bookings {
		if s.Bookings[i].Booking == id {
			return &s.Bookings[i]
		}
	}
	return nil
}

// priceCents converts "7.50" to 750. It returns an error for anything
// that is not dollars with two decimals.
func priceCents(p string) (int, error) {
	parts := strings.Split(p, ".")
	if len(parts) != 2 || len(parts[1]) != 2 || parts[0] == "" {
		return 0, fmt.Errorf("bad price %q", p)
	}
	dollars, err := strconv.Atoi(parts[0])
	if err != nil || dollars < 0 {
		return 0, fmt.Errorf("bad price %q", p)
	}
	cents, err := strconv.Atoi(parts[1])
	if err != nil {
		return 0, fmt.Errorf("bad price %q", p)
	}
	return dollars*100 + cents, nil
}

func formatCents(c int) string {
	return fmt.Sprintf("%d.%02d", c/100, c%100)
}

func randomToken() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "session"
	}
	return hex.EncodeToString(b)
}

func orderAllowed(from, to string) bool {
	switch from {
	case "placed":
		return to == "ready" || to == "cancelled"
	case "ready":
		return to == "collected" || to == "cancelled"
	}
	return false
}

func bookingAllowed(from, to string) bool {
	switch from {
	case "booked":
		return to == "in-workshop" || to == "cancelled"
	case "in-workshop":
		return to == "done"
	}
	return false
}
