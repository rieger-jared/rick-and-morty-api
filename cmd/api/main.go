package main

// @title Rick and Morty Demo API
// @version 1.0
// @description Read-only demo REST API using Gin with embedded JSON data.
// @BasePath /
// @schemes http

import (
	docs "rick-and-morty-api/docs"
	characters "rick-and-morty-api/internal/characters"
	episodes "rick-and-morty-api/internal/episodes"
	locations "rick-and-morty-api/internal/locations"

	"github.com/gin-gonic/gin"
	swaggerfiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func main() {
	r := gin.Default()

	docs.SwaggerInfo.BasePath = "/api/v1"

	characters.Mount(r)
	locations.Mount(r)
	episodes.Mount(r)

	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerfiles.Handler))

	_ = r.Run(":3000")
}
