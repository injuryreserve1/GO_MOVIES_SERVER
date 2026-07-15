package main

import (
	"fmt"

	"github.com/gin-gonic/gin"
	"github.com/injuryreserve1/fullstackMovies/Server/MoviesServer/routes"
)

func main() {
	router := gin.Default()

	router.GET("/hello", func(c *gin.Context) {
		c.String(200, "hello world")
	})

	routes.SetupUnprotectedRoutes(router)
	routes.SetupProtectedRoutes(router)
	
	if err := router.Run(":8080"); err != nil {
		fmt.Printf("failed to start server: %v\n", err)
	}
}