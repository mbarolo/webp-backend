package routes

import (
	"testing"

	"github.com/gin-gonic/gin"
)

func TestInitRoutesDoesNotRegisterDatabaseBackedUserRoutes(t *testing.T) {
	router := gin.New()
	InitRoutes(router)

	for _, route := range router.Routes() {
		if route.Path == "/api/v1/users/profile" {
			t.Fatal("database-backed user route should not be registered")
		}
	}
}
