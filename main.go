package main

import (
	"fmt"
	"konsultasi-psikiater/config"
	"konsultasi-psikiater/routes"
	"os"
)

func main() {
	config.ConnectDatabase()
	r := routes.SetupRouter()

	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "8080"
	}

	fmt.Println("Server aktif di: http://localhost:" + port)
	r.Run(":" + port)
}
