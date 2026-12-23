package services

import (
	"net/http"

	"github.com/mbarolo/webp_backend/models"
)

func GetCurrentUser(_ *http.Request) (*models.User, error) {
	return nil, ErrDatabaseDisabled
}
