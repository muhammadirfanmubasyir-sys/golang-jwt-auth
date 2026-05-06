package initializers

import (
	"github.com/muhammadirfanmubasyir-sys/golang-jwt-auth/models"
)

func SyncDatabase() {
	DB.AutoMigrate(&models.User{})
}
