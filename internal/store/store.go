package store

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/qasimrazamalik-coder/airplane-ticketing-system-go/internal/model"
)

type Store struct {
	dir string
}

func New(dir string) *Store {
	return &Store{dir: dir}
}

func (s *Store) LoadUsers() ([]model.User, error) {
	return loadJSONLines[model.User](s.path("users.jsonl"))
}

func (s *Store) SaveUsers(users []model.User) error {
	return saveJSONLines(s.path("users.jsonl"), users)
}

func (s *Store) LoadFlights() ([]model.Flight, error) {
	return loadJSONLines[model.Flight](s.path("flights.jsonl"))
}

func (s *Store) SaveFlights(flights []model.Flight) error {
	return saveJSONLines(s.path("flights.jsonl"), flights)
}

func (s *Store) LoadBookings() ([]model.Booking, error) {
	return loadJSONLines[model.Booking](s.path("bookings.jsonl"))
}

func (s *Store) SaveBookings(bookings []model.Booking) error {
	return saveJSONLines(s.path("bookings.jsonl"), bookings)
}

func (s *Store) path(name string) string {
	return filepath.Join(s.dir, name)
}

func loadJSONLines[T any](path string) ([]T, error) {
	file, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", path, err)
	}
	defer file.Close()

	var out []T
	scanner := bufio.NewScanner(file)
	line := 0
	for scanner.Scan() {
		line++
		text := scanner.Bytes()
		if len(text) == 0 {
			continue
		}
		var value T
		if err := json.Unmarshal(text, &value); err != nil {
			return nil, fmt.Errorf("%s:%d malformed json: %w", path, line, err)
		}
		out = append(out, value)
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	return out, nil
}

func saveJSONLines[T any](path string, values []T) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	file, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("create %s: %w", path, err)
	}
	defer file.Close()

	writer := bufio.NewWriter(file)
	for _, value := range values {
		data, err := json.Marshal(value)
		if err != nil {
			return err
		}
		if _, err := writer.Write(append(data, '\n')); err != nil {
			return err
		}
	}
	return writer.Flush()
}
