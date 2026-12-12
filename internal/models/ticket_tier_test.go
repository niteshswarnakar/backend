package models

import "testing"

func TestParseTicketTierName(t *testing.T) {
	valid := map[string]TicketTierName{
		"VIP":               Tier_VIP,
		"vip":               Tier_VIP,
		"FRONT_ROW":         Tier_FRONT_ROW,
		"front-row":         Tier_FRONT_ROW,
		"FR":                Tier_FRONT_ROW,
		"GA":                Tier_GA,
		"general admission": Tier_GA,
		"GENERAL_ADMISSION": Tier_GA,
	}

	for input, want := range valid {
		got, ok := ParseTicketTierName(input)
		if !ok {
			t.Errorf("ParseTicketTierName(%q) not found", input)
			continue
		}
		if got != want {
			t.Errorf("ParseTicketTierName(%q) = %q, want %q", input, got, want)
		}
	}

	invalid := []string{"", "platinum", "silver"}
	for _, input := range invalid {
		if got, ok := ParseTicketTierName(input); ok {
			t.Errorf("ParseTicketTierName(%q) = %q, want failure", input, got)
		}
	}
}

func TestGenerateEventSeats(t *testing.T) {
	seats := GenerateEventSeats("event-1", "tier-1", Tier_FRONT_ROW, 3)
	if len(seats) != 3 {
		t.Fatalf("expected 3 seats, got %d", len(seats))
	}

	wantLabels := []string{"FR-1", "FR-2", "FR-3"}
	for i, seat := range seats {
		if seat.SeatLabel != wantLabels[i] {
			t.Errorf("seat[%d] label = %q, want %q", i, seat.SeatLabel, wantLabels[i])
		}
		if seat.EventID != "event-1" || seat.TicketTierID != "tier-1" {
			t.Errorf("seat[%d] not linked to event/tier: %+v", i, seat)
		}
		if seat.Status != Seat_AVAILABLE {
			t.Errorf("seat[%d] status = %q, want AVAILABLE", i, seat.Status)
		}
		if seat.SeatNumber != i+1 {
			t.Errorf("seat[%d] number = %d, want %d", i, seat.SeatNumber, i+1)
		}
	}
}
