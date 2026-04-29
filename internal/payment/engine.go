package payment

import (
	"fmt"
	"time"

	"github.com/qasimrazamalik-coder/airplane-ticketing-system-go/internal/model"
)

type Engine struct{}

func (Engine) Charge(userID string, amount float64) model.Receipt {
	if userID == "" || amount <= 0 {
		return model.Receipt{Amount: amount, Approved: false, Message: "payment rejected"}
	}
	return model.Receipt{
		ID:       fmt.Sprintf("RCPT-%d", time.Now().UnixNano()),
		Amount:   amount,
		Approved: true,
		Message:  "payment approved",
	}
}
