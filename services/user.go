package services

import (
	"github.com/mbarolo/webp_backend/forms"
	"github.com/mbarolo/webp_backend/models"
)

func GetAllUsers() ([]*models.User, error) {
	return nil, ErrDatabaseDisabled
}

func GetUserById(_ int64) (*models.User, error) {
	return nil, ErrDatabaseDisabled
}

func GetUserByEmail(_ string) (*models.User, error) {
	return nil, ErrDatabaseDisabled
}

func CreateUser(_ *models.User) (*models.User, error) {
	return nil, ErrDatabaseDisabled
}

func UpdateUser(_ int64, _ *forms.UserForm) (*models.User, error) {
	return nil, ErrDatabaseDisabled
}

func DeleteUser(_ int64) error {
	return ErrDatabaseDisabled
}
