package main

import (
	"errors"
	"fmt"

	"github.com/qasimrazamalik-coder/airplane-ticketing-system-go/internal/auth"
	"github.com/qasimrazamalik-coder/airplane-ticketing-system-go/internal/booking"
	"github.com/qasimrazamalik-coder/airplane-ticketing-system-go/internal/flight"
	"github.com/qasimrazamalik-coder/airplane-ticketing-system-go/internal/logx"
	"github.com/qasimrazamalik-coder/airplane-ticketing-system-go/internal/model"
	"github.com/qasimrazamalik-coder/airplane-ticketing-system-go/internal/store"
	"github.com/qasimrazamalik-coder/airplane-ticketing-system-go/internal/ui"
)

func main() {
	logger := logx.New("airplane-ticketing.log")
	st := store.New("data")
	authSvc := auth.New(st, logger)
	flightSvc := flight.New(st, logger)
	bookingSvc := booking.New(st, logger, flightSvc)

	if _, err := authSvc.Register("admin", "admin123", model.RoleAdmin); err != nil && !errors.Is(err, auth.ErrDuplicateUser) {
		fmt.Println("startup error:", err)
		return
	}
	ui.New(authSvc, flightSvc, bookingSvc).Run()
}
