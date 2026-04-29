package flight_test

import (
	"testing"

	"github.com/qasimrazamalik-coder/airplane-ticketing-system-go/internal/model"
	"github.com/qasimrazamalik-coder/airplane-ticketing-system-go/internal/testutil"
)

func TestSearchByRouteDateClass(t *testing.T) {
	svc := testutil.NewServices(t)
	_, _ = svc.Flights.Add(testutil.SampleFlight("F1", 20))
	other := testutil.SampleFlight("F2", 20)
	other.Destination = "JFK"
	other.Class = model.CabinBusiness
	_, _ = svc.Flights.Add(other)

	class := model.CabinEconomy
	matches, err := svc.Flights.Search("LHE", "DXB", "2026-05-01", &class)
	if err != nil {
		t.Fatal(err)
	}
	if len(matches) != 1 || matches[0].ID != "F1" {
		t.Fatalf("unexpected matches: %+v", matches)
	}
}

func TestNoSearchMatches(t *testing.T) {
	svc := testutil.NewServices(t)
	_, _ = svc.Flights.Add(testutil.SampleFlight("F1", 20))
	class := model.CabinEconomy
	matches, err := svc.Flights.Search("KHI", "DXB", "2026-05-01", &class)
	if err != nil {
		t.Fatal(err)
	}
	if len(matches) != 0 {
		t.Fatalf("expected no matches")
	}
}
