package main

import (
	"log"
	"os"

	"clean-arch/config"
	"clean-arch/database"
	"clean-arch/route"
)

func main() {
	config.LoadEnv()
	db := database.ConnectDB()
	app := config.NewApp(db)

	route.RegisterRoutes(app, db)

	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "3000"
	}

	log.Fatal(app.Listen(":" + port))
}
