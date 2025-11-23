package main

import (
	"avito_project/internal/db"
	"avito_project/internal/routes"
	"github.com/gin-gonic/gin"
)

func main() {
	database := db.InitDB()
	r := gin.Default()
	routes.SetupRoutes(r, database)
	r.Run(":8080")
}
