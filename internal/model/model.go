package model

type Role string
type CabinClass string
type BookingStatus string

const (
	RoleAdmin    Role = "admin"
	RoleCustomer Role = "customer"

	CabinEconomy  CabinClass = "economy"
	CabinBusiness CabinClass = "business"
	CabinFirst    CabinClass = "first"

	BookingConfirmed BookingStatus = "confirmed"
	BookingCancelled BookingStatus = "cancelled"
)

type User struct {
	ID           string `json:"id"`
	Username     string `json:"username"`
	PasswordSalt string `json:"passwordSalt"`
	PasswordHash string `json:"passwordHash"`
	Role         Role   `json:"role"`
}

type Flight struct {
	ID          string     `json:"id"`
	Origin      string     `json:"origin"`
	Destination string     `json:"destination"`
	Date        string     `json:"date"`
	Class       CabinClass `json:"class"`
	TotalSeats  int        `json:"totalSeats"`
	BookedSeats int        `json:"bookedSeats"`
	BaseFare    float64    `json:"baseFare"`
}

func (f Flight) AvailableSeats() int {
	return f.TotalSeats - f.BookedSeats
}

type Booking struct {
	ID         string        `json:"id"`
	UserID     string        `json:"userId"`
	FlightID   string        `json:"flightId"`
	SeatNumber string        `json:"seatNumber"`
	AmountPaid float64       `json:"amountPaid"`
	Status     BookingStatus `json:"status"`
	ReceiptID  string        `json:"receiptId"`
}

type Receipt struct {
	ID       string
	Amount   float64
	Approved bool
	Message  string
}
