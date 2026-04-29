package pricing

import "github.com/qasimrazamalik-coder/airplane-ticketing-system-go/internal/model"

type Calculator struct{}

func (Calculator) Calculate(f model.Flight) float64 {
	cabin := 1.0
	switch f.Class {
	case model.CabinBusiness:
		cabin = 1.65
	case model.CabinFirst:
		cabin = 2.4
	}
	occupancy := 0.0
	if f.TotalSeats > 0 {
		occupancy = float64(f.BookedSeats) / float64(f.TotalSeats)
	}
	demand := 1.0 + min(0.45, occupancy*0.5)
	subtotal := f.BaseFare*cabin*demand + 15.0
	return subtotal + subtotal*0.075
}
