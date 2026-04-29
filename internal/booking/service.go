package booking

import (
	"errors"
	"fmt"
	"time"

	"github.com/qasimrazamalik-coder/airplane-ticketing-system-go/internal/flight"
	"github.com/qasimrazamalik-coder/airplane-ticketing-system-go/internal/logx"
	"github.com/qasimrazamalik-coder/airplane-ticketing-system-go/internal/model"
	"github.com/qasimrazamalik-coder/airplane-ticketing-system-go/internal/payment"
	"github.com/qasimrazamalik-coder/airplane-ticketing-system-go/internal/pricing"
	"github.com/qasimrazamalik-coder/airplane-ticketing-system-go/internal/store"
)

var (
	ErrBookingNotFound = errors.New("booking not found")
	ErrCancelled       = errors.New("booking is already cancelled")
)

type Service struct {
	store    *store.Store
	logger   *logx.Logger
	flights  *flight.Service
	pricing  pricing.Calculator
	payment  payment.Engine
	loaded   bool
	bookings []model.Booking
}

func New(st *store.Store, logger *logx.Logger, flights *flight.Service) *Service {
	return &Service{store: st, logger: logger, flights: flights}
}

func (s *Service) Book(userID, flightID string) (model.Booking, error) {
	if err := s.ensureLoaded(); err != nil {
		return model.Booking{}, err
	}
	f, ok, err := s.flights.Find(flightID)
	if err != nil {
		return model.Booking{}, err
	}
	if !ok {
		return model.Booking{}, flight.ErrFlightNotFound
	}
	if f.AvailableSeats() <= 0 {
		return model.Booking{}, flight.ErrSoldOut
	}
	amount := s.pricing.Calculate(f)
	receipt := s.payment.Charge(userID, amount)
	if !receipt.Approved {
		return model.Booking{}, errors.New(receipt.Message)
	}
	if err := s.flights.ReserveSeat(flightID); err != nil {
		return model.Booking{}, err
	}
	updated, _, _ := s.flights.Find(flightID)
	booking := model.Booking{
		ID:         fmt.Sprintf("BKG-%d", time.Now().UnixNano()),
		UserID:     userID,
		FlightID:   flightID,
		SeatNumber: nextSeat(updated.BookedSeats),
		AmountPaid: receipt.Amount,
		Status:     model.BookingConfirmed,
		ReceiptID:  receipt.ID,
	}
	s.bookings = append(s.bookings, booking)
	s.logger.Info("booked ticket " + booking.ID)
	return booking, s.persist()
}

func (s *Service) Cancel(bookingID, userID string) error {
	if err := s.ensureLoaded(); err != nil {
		return err
	}
	for i := range s.bookings {
		b := &s.bookings[i]
		if b.ID == bookingID && b.UserID == userID {
			if b.Status == model.BookingCancelled {
				return ErrCancelled
			}
			b.Status = model.BookingCancelled
			if err := s.flights.ReleaseSeat(b.FlightID); err != nil {
				return err
			}
			s.logger.Info("cancelled booking " + bookingID)
			return s.persist()
		}
	}
	return ErrBookingNotFound
}

func (s *Service) Modify(bookingID, userID, newFlightID string) (model.Booking, error) {
	if err := s.ensureLoaded(); err != nil {
		return model.Booking{}, err
	}
	for i := range s.bookings {
		b := &s.bookings[i]
		if b.ID == bookingID && b.UserID == userID {
			if b.Status == model.BookingCancelled {
				return model.Booking{}, ErrCancelled
			}
			f, ok, err := s.flights.Find(newFlightID)
			if err != nil {
				return model.Booking{}, err
			}
			if !ok {
				return model.Booking{}, flight.ErrFlightNotFound
			}
			if f.AvailableSeats() <= 0 {
				return model.Booking{}, flight.ErrSoldOut
			}
			_ = s.flights.ReleaseSeat(b.FlightID)
			if err := s.flights.ReserveSeat(newFlightID); err != nil {
				return model.Booking{}, err
			}
			updated, _, _ := s.flights.Find(newFlightID)
			b.FlightID = newFlightID
			b.SeatNumber = nextSeat(updated.BookedSeats)
			b.AmountPaid = s.pricing.Calculate(updated)
			b.ReceiptID = s.payment.Charge(userID, b.AmountPaid).ID
			return *b, s.persist()
		}
	}
	return model.Booking{}, ErrBookingNotFound
}

func (s *Service) History(userID string) ([]model.Booking, error) {
	if err := s.ensureLoaded(); err != nil {
		return nil, err
	}
	var out []model.Booking
	for _, b := range s.bookings {
		if b.UserID == userID {
			out = append(out, b)
		}
	}
	return out, nil
}

func (s *Service) ensureLoaded() error {
	if s.loaded {
		return nil
	}
	bookings, err := s.store.LoadBookings()
	if err != nil {
		return err
	}
	s.bookings = bookings
	s.loaded = true
	return nil
}

func (s *Service) persist() error {
	return s.store.SaveBookings(s.bookings)
}

func nextSeat(booked int) string {
	row := 'A' + rune((booked-1)%6)
	return fmt.Sprintf("%d%c", ((booked-1)/6)+1, row)
}
