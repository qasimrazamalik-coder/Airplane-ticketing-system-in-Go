package pricing_test

import (
	"testing"

	"github.com/qasimrazamalik-coder/airplane-ticketing-system-go/internal/model"
	"github.com/qasimrazamalik-coder/airplane-ticketing-system-go/internal/pricing"
	"github.com/qasimrazamalik-coder/airplane-ticketing-system-go/internal/testutil"
)

func TestCabinAndDemandPricing(t *testing.T) {
	calc := pricing.Calculator{}
	economy := testutil.SampleFlight("E", 100)
	business := economy
	business.Class = model.CabinBusiness
	business.BookedSeats = 80
	if calc.Calculate(economy) <= economy.BaseFare {
		t.Fatalf("expected fees and tax above base fare")
	}
	if calc.Calculate(business) <= calc.Calculate(economy) {
		t.Fatalf("expected business demand price to be higher")
	}
}
