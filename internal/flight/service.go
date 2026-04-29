package flight

import (
	"errors"
	"fmt"
	"time"

	"github.com/qasimrazamalik-coder/airplane-ticketing-system-go/internal/logx"
	"github.com/qasimrazamalik-coder/airplane-ticketing-system-go/internal/model"
	"github.com/qasimrazamalik-coder/airplane-ticketing-system-go/internal/store"
)

var (
	ErrFlightNotFound = errors.New("flight not found")
	ErrSoldOut        = errors.New("flight is sold out")
	ErrInvalidFlight  = errors.New("invalid flight data")
)

type Service struct {
	store   *store.Store
	logger  *logx.Logger
	loaded  bool
	flights []model.Flight
}

func New(st *store.Store, logger *logx.Logger) *Service {
	return &Service{store: st, logger: logger}
}

func (s *Service) Add(f model.Flight) (model.Flight, error) {
	if err := s.ensureLoaded(); err != nil {
		return model.Flight{}, err
	}
	if f.Origin == "" || f.Destination == "" || f.Origin == f.Destination || f.Date == "" || f.TotalSeats <= 0 || f.BaseFare <= 0 {
		return model.Flight{}, ErrInvalidFlight
	}
	if f.ID == "" {
		f.ID = fmt.Sprintf("FLT-%d", time.Now().UnixNano())
	}
	s.flights = append(s.flights, f)
	s.logger.Info("added flight " + f.ID)
	return f, s.persist()
}

func (s *Service) Remove(id string) error {
	if err := s.ensureLoaded(); err != nil {
		return err
	}
	for i, f := range s.flights {
		if f.ID == id {
			s.flights = append(s.flights[:i], s.flights[i+1:]...)
			s.logger.Info("removed flight " + id)
			return s.persist()
		}
	}
	return ErrFlightNotFound
}

func (s *Service) Update(f model.Flight) error {
	if err := s.ensureLoaded(); err != nil {
		return err
	}
	for i := range s.flights {
		if s.flights[i].ID == f.ID {
			if f.TotalSeats < f.BookedSeats {
				return ErrInvalidFlight
			}
			s.flights[i] = f
			return s.persist()
		}
	}
	return ErrFlightNotFound
}

func (s *Service) Find(id string) (model.Flight, bool, error) {
	if err := s.ensureLoaded(); err != nil {
		return model.Flight{}, false, err
	}
	for _, f := range s.flights {
		if f.ID == id {
			return f, true, nil
		}
	}
	return model.Flight{}, false, nil
}

func (s *Service) All() ([]model.Flight, error) {
	if err := s.ensureLoaded(); err != nil {
		return nil, err
	}
	return append([]model.Flight(nil), s.flights...), nil
}

func (s *Service) Search(origin, destination, date string, class *model.CabinClass) ([]model.Flight, error) {
	if err := s.ensureLoaded(); err != nil {
		return nil, err
	}
	var matches []model.Flight
	for _, f := range s.flights {
		if (origin == "" || f.Origin == origin) &&
			(destination == "" || f.Destination == destination) &&
			(date == "" || f.Date == date) &&
			(class == nil || f.Class == *class) {
			matches = append(matches, f)
		}
	}
	return matches, nil
}

func (s *Service) ReserveSeat(id string) error {
	if err := s.ensureLoaded(); err != nil {
		return err
	}
	for i := range s.flights {
		if s.flights[i].ID == id {
			if s.flights[i].AvailableSeats() <= 0 {
				return ErrSoldOut
			}
			s.flights[i].BookedSeats++
			return s.persist()
		}
	}
	return ErrFlightNotFound
}

func (s *Service) ReleaseSeat(id string) error {
	if err := s.ensureLoaded(); err != nil {
		return err
	}
	for i := range s.flights {
		if s.flights[i].ID == id && s.flights[i].BookedSeats > 0 {
			s.flights[i].BookedSeats--
			return s.persist()
		}
	}
	return nil
}

func (s *Service) ensureLoaded() error {
	if s.loaded {
		return nil
	}
	flights, err := s.store.LoadFlights()
	if err != nil {
		return err
	}
	s.flights = flights
	s.loaded = true
	return nil
}

func (s *Service) persist() error {
	return s.store.SaveFlights(s.flights)
}
