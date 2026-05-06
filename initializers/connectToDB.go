package initializers

import (
	"fmt"
	"os"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectToDB() {
	println("Connected to DB")
	port := os.Getenv("PORT")
	dsn := os.Getenv("DB")
	fmt.Println("DSN=" + dsn)
	fmt.Println("PORT=" + port)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})

	if err != nil {
		panic("Failed to connect to database")
	}

	DB = db
}
