package main

import (
	"github.com/gin-gonic/gin"
	characters "rick-and-morty-api/internal/characters"
	episodes "rick-and-morty-api/internal/episodes"
	locations "rick-and-morty-api/internal/locations"
)

func main() {
	r := gin.Default()

	characters.Mount(r)
	locations.Mount(r)
	episodes.Mount(r)

	_ = r.Run(":3000")
}
