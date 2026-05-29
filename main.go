package main

import (
	"my-api/routes"
	"os"
	"github.com/gin-gonic/gin"
	
)

func main(){

	r := gin.Default()

	r.SetTrustedProxies(nil)

	routes.SetupRoutes(r)

	port := os.Getenv("PORT")
	if(port == ""){
		port = "8080"
	}

	r.Run(":" + port)
}