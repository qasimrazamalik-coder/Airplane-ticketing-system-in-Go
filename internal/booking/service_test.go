package booking_test

import (
	"errors"
	"testing"

	"github.com/qasimrazamalik-coder/airplane-ticketing-system-go/internal/flight"
	"github.com/qasimrazamalik-coder/airplane-ticketing-system-go/internal/model"
	"github.com/qasimrazamalik-coder/airplane-ticketing-system-go/internal/testutil"
)

func TestBookAndCancel(t *testing.T) {
	svc := testutil.NewServices(t)
	user, _ := svc.Auth.Register("alice", "secret1", model.RoleCustomer)
	_, _ = svc.Flights.Add(testutil.SampleFlight("F1", 2))

	b, err := svc.Bookings.Book(user.ID, "F1")
	if err != nil {
		t.Fatal(err)
	}
	if b.SeatNumber != "1A" {
		t.Fatalf("expected seat 1A, got %s", b.SeatNumber)
	}
	found, _, _ := svc.Flights.Find("F1")
	if found.AvailableSeats() != 1 {
		t.Fatalf("expected 1 available seat")
	}
	if err := svc.Bookings.Cancel(b.ID, user.ID); err != nil {
		t.Fatal(err)
	}
	found, _, _ = svc.Flights.Find("F1")
	if found.AvailableSeats() != 2 {
		t.Fatalf("expected restored seat")
	}
}

func TestSoldOut(t *testing.T) {
	svc := testutil.NewServices(t)
	user, _ := svc.Auth.Register("alice", "secret1", model.RoleCustomer)
	_, _ = svc.Flights.Add(testutil.SampleFlight("F1", 1))
	_, _ = svc.Bookings.Book(user.ID, "F1")
	if _, err := svc.Bookings.Book(user.ID, "F1"); !errors.Is(err, flight.ErrSoldOut) {
		t.Fatalf("expected sold out, got %v", err)
	}
}
