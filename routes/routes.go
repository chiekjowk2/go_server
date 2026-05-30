package routes

import (
	"github.com/gin-gonic/gin"
	"my-api/handlers"
)

func SetupRoutes(r *gin.Engine) {
	api := r.Group("/api/v1")
	{
		api.GET("/users",     handlers.GetUsers)    
		api.GET("/users/:id", handlers.GetUserByID) 
		api.POST("/users",	handlers.CreateUser)
		api.DELETE("/users/:id", handlers.DeleteUser)
		api.PUT("/users/:id", handlers.UpdateUser)
	}
}