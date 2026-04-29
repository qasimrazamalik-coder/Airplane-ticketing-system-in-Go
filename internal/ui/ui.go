package ui

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/qasimrazamalik-coder/airplane-ticketing-system-go/internal/auth"
	"github.com/qasimrazamalik-coder/airplane-ticketing-system-go/internal/booking"
	"github.com/qasimrazamalik-coder/airplane-ticketing-system-go/internal/flight"
	"github.com/qasimrazamalik-coder/airplane-ticketing-system-go/internal/model"
)

type UI struct {
	auth     *auth.Service
	flights  *flight.Service
	bookings *booking.Service
	in       *bufio.Reader
}

func New(authSvc *auth.Service, flightSvc *flight.Service, bookingSvc *booking.Service) *UI {
	return &UI{auth: authSvc, flights: flightSvc, bookings: bookingSvc, in: bufio.NewReader(os.Stdin)}
}

func (u *UI) Run() {
	for {
		fmt.Println("\nAirplane Ticketing System")
		fmt.Println("1. Login")
		fmt.Println("2. Register")
		fmt.Println("3. Exit")
		switch u.readInt("Choice: ") {
		case 1:
			user, err := u.auth.Login(u.readText("Username: "), u.readText("Password: "))
			u.handleSession(user, err)
		case 2:
			user, err := u.auth.Register(u.readText("Username: "), u.readText("Password: "), model.RoleCustomer)
			u.handleSession(user, err)
		case 3:
			return
		}
	}
}

func (u *UI) handleSession(user model.User, err error) {
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	if user.Role == model.RoleAdmin {
		u.adminMenu()
		return
	}
	u.userMenu(user)
}

func (u *UI) adminMenu() {
	for {
		fmt.Println("\nAdmin\n1. Add flight\n2. List flights\n3. Remove flight\n4. Reports\n5. Logout")
		switch u.readInt("Choice: ") {
		case 1:
			u.addFlight()
		case 2:
			u.listFlights()
		case 3:
			if err := u.flights.Remove(u.readText("Flight ID: ")); err != nil {
				fmt.Println("Error:", err)
			}
		case 4:
			flights, _ := u.flights.All()
			fmt.Println("Total flights:", len(flights))
		case 5:
			return
		}
	}
}

func (u *UI) userMenu(user model.User) {
	for {
		fmt.Println("\nUser\n1. Search flights\n2. Book ticket\n3. Cancel booking\n4. Modify booking\n5. History\n6. Logout")
		switch u.readInt("Choice: ") {
		case 1:
			u.searchFlights()
		case 2:
			b, err := u.bookings.Book(user.ID, u.readText("Flight ID: "))
			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Printf("Booked %s seat %s receipt %s amount $%.2f\n", b.ID, b.SeatNumber, b.ReceiptID, b.AmountPaid)
			}
		case 3:
			if err := u.bookings.Cancel(u.readText("Booking ID: "), user.ID); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Booking cancelled.")
			}
		case 4:
			b, err := u.bookings.Modify(u.readText("Booking ID: "), user.ID, u.readText("New flight ID: "))
			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Updated booking:", b.ID, b.SeatNumber)
			}
		case 5:
			u.history(user)
		case 6:
			return
		}
	}
}

func (u *UI) addFlight() {
	f := model.Flight{
		Origin:      u.readText("Origin: "),
		Destination: u.readText("Destination: "),
		Date:        u.readText("Date YYYY-MM-DD: "),
		Class:       u.readClass(),
		TotalSeats:  u.readInt("Total seats: "),
		BaseFare:    u.readFloat("Base fare: "),
	}
	saved, err := u.flights.Add(f)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Println("Added:", saved.ID)
}

func (u *UI) listFlights() {
	flights, err := u.flights.All()
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	if len(flights) == 0 {
		fmt.Println("No flights available.")
		return
	}
	for _, f := range flights {
		printFlight(f)
	}
}

func (u *UI) searchFlights() {
	origin := wildcard(u.readText("Origin or *: "))
	destination := wildcard(u.readText("Destination or *: "))
	date := wildcard(u.readText("Date or *: "))
	class := u.readClass()
	results, err := u.flights.Search(origin, destination, date, &class)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	if len(results) == 0 {
		fmt.Println("No matching flights found.")
		return
	}
	for _, f := range results {
		printFlight(f)
	}
}

func (u *UI) history(user model.User) {
	items, err := u.bookings.History(user.ID)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	if len(items) == 0 {
		fmt.Println("No bookings yet.")
		return
	}
	for _, b := range items {
		fmt.Printf("%s | flight %s | seat %s | $%.2f | %s\n", b.ID, b.FlightID, b.SeatNumber, b.AmountPaid, b.Status)
	}
}

func (u *UI) readText(prompt string) string {
	fmt.Print(prompt)
	text, _ := u.in.ReadString('\n')
	return strings.TrimSpace(text)
}

func (u *UI) readInt(prompt string) int {
	for {
		text := u.readText(prompt)
		value, err := strconv.Atoi(text)
		if err == nil {
			return value
		}
		fmt.Println("Invalid number.")
	}
}

func (u *UI) readFloat(prompt string) float64 {
	for {
		text := u.readText(prompt)
		value, err := strconv.ParseFloat(text, 64)
		if err == nil {
			return value
		}
		fmt.Println("Invalid amount.")
	}
}

func (u *UI) readClass() model.CabinClass {
	switch u.readInt("Class 1=Economy 2=Business 3=First: ") {
	case 2:
		return model.CabinBusiness
	case 3:
		return model.CabinFirst
	default:
		return model.CabinEconomy
	}
}

func printFlight(f model.Flight) {
	fmt.Printf("%s | %s -> %s | %s | %s | seats %d/%d | base $%.2f\n",
		f.ID, f.Origin, f.Destination, f.Date, f.Class, f.AvailableSeats(), f.TotalSeats, f.BaseFare)
}

func wildcard(value string) string {
	if value == "*" {
		return ""
	}
	return value
}
