package services

import (
	"errors"
	"net/http/httptest"
	"testing"

	"github.com/mbarolo/webp_backend/forms"
	"github.com/mbarolo/webp_backend/models"
)

func TestDatabaseBackedServicesReturnDisabledError(t *testing.T) {
	tests := []struct {
		name string
		call func() error
	}{
		{
			name: "GetAllUsers",
			call: func() error {
				_, err := GetAllUsers()
				return err
			},
		},
		{
			name: "GetUserById",
			call: func() error {
				_, err := GetUserById(1)
				return err
			},
		},
		{
			name: "GetUserByEmail",
			call: func() error {
				_, err := GetUserByEmail("user@example.com")
				return err
			},
		},
		{
			name: "CreateUser",
			call: func() error {
				_, err := CreateUser(&models.User{})
				return err
			},
		},
		{
			name: "UpdateUser",
			call: func() error {
				_, err := UpdateUser(1, &forms.UserForm{})
				return err
			},
		},
		{
			name: "DeleteUser",
			call: func() error {
				return DeleteUser(1)
			},
		},
		{
			name: "GetCurrentUser",
			call: func() error {
				_, err := GetCurrentUser(httptest.NewRequest("GET", "/", nil))
				return err
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if err := test.call(); !errors.Is(err, ErrDatabaseDisabled) {
				t.Fatalf("expected ErrDatabaseDisabled, got %v", err)
			}
		})
	}
}
