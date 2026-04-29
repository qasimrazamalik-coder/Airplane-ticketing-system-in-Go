package testutil

import (
	"path/filepath"
	"testing"

	"github.com/qasimrazamalik-coder/airplane-ticketing-system-go/internal/auth"
	"github.com/qasimrazamalik-coder/airplane-ticketing-system-go/internal/booking"
	"github.com/qasimrazamalik-coder/airplane-ticketing-system-go/internal/flight"
	"github.com/qasimrazamalik-coder/airplane-ticketing-system-go/internal/logx"
	"github.com/qasimrazamalik-coder/airplane-ticketing-system-go/internal/model"
	"github.com/qasimrazamalik-coder/airplane-ticketing-system-go/internal/store"
)

type Services struct {
	Auth     *auth.Service
	Flights  *flight.Service
	Bookings *booking.Service
}

func NewServices(t *testing.T) Services {
	t.Helper()
	dir := t.TempDir()
	st := store.New(dir)
	logger := logx.New(filepath.Join(dir, "test.log"))
	flights := flight.New(st, logger)
	return Services{
		Auth:     auth.New(st, logger),
		Flights:  flights,
		Bookings: booking.New(st, logger, flights),
	}
}

func SampleFlight(id string, seats int) model.Flight {
	return model.Flight{
		ID:          id,
		Origin:      "LHE",
		Destination: "DXB",
		Date:        "2026-05-01",
		Class:       model.CabinEconomy,
		TotalSeats:  seats,
		BaseFare:    200,
	}
}
