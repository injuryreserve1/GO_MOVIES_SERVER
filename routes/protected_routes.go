package routes

import (
	"github.com/gin-gonic/gin"
	controller "github.com/injuryreserve1/GO_MOVIES_SERVER/controllers"
	"github.com/injuryreserve1/GO_MOVIES_SERVER/middleware"
)

func SetupProtectedRoutes(router *gin.Engine) {
	router.Use(middleware.AuthMiddleware())

	router.GET("/movie/:imdb_id", controller.GetMovie())
	router.POST("/addmovie", controller.AddMovie())

	router.GET("/recommendedmovies", controller.GetRecommendedMovies())
	router.PATCH("/updatereview/:imdb_id", controller.AdminReviewUpdate())
}