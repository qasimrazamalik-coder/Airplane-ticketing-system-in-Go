package auth_test

import (
	"errors"
	"testing"

	"github.com/qasimrazamalik-coder/airplane-ticketing-system-go/internal/auth"
	"github.com/qasimrazamalik-coder/airplane-ticketing-system-go/internal/model"
	"github.com/qasimrazamalik-coder/airplane-ticketing-system-go/internal/testutil"
)

func TestRegisterAndLogin(t *testing.T) {
	svc := testutil.NewServices(t)
	user, err := svc.Auth.Register("alice", "secret1", model.RoleCustomer)
	if err != nil {
		t.Fatal(err)
	}
	if user.PasswordHash == "" || user.PasswordHash == "secret1" {
		t.Fatalf("password was not hashed")
	}
	loggedIn, err := svc.Auth.Login("alice", "secret1")
	if err != nil {
		t.Fatal(err)
	}
	if loggedIn.ID != user.ID {
		t.Fatalf("expected %s, got %s", user.ID, loggedIn.ID)
	}
}

func TestDuplicateAndInvalidLogin(t *testing.T) {
	svc := testutil.NewServices(t)
	_, _ = svc.Auth.Register("alice", "secret1", model.RoleCustomer)
	if _, err := svc.Auth.Register("alice", "secret1", model.RoleCustomer); !errors.Is(err, auth.ErrDuplicateUser) {
		t.Fatalf("expected duplicate user, got %v", err)
	}
	if _, err := svc.Auth.Login("alice", "wrong"); !errors.Is(err, auth.ErrInvalidLogin) {
		t.Fatalf("expected invalid login, got %v", err)
	}
}
