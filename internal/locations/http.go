package locations

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"rick-and-morty-api/internal/data"
	"rick-and-morty-api/internal/platform/etag"
	"rick-and-morty-api/internal/platform/httpx"
)

func Mount(r *gin.Engine) {
	g := r.Group("/api/v1/locations")
	g.GET("", list)
	g.GET("/:id", get)
}

func list(c *gin.Context) {
	offset := httpx.ParseInt(c.Query("offset"), 0)
	limit := httpx.Clamp(httpx.ParseInt(c.Query("limit"), 20), 1, 100)
	name := c.Query("name")

	items, total := data.ListLocations(offset, limit, name)
	httpx.SetPageLinks(c.Writer, "/api/v1/locations", offset, limit, total, c.Request.URL.Query())
	c.Header("ETag", etag.WeakFromIDs(items, func(l data.Location) int64 { return l.ID }))
	c.Header("Cache-Control", "public, max-age=60")
	c.JSON(http.StatusOK, items)
}

func get(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)

	loc, ok := data.GetLocation(id)
	if !ok {
		httpx.WriteProblem(c.Writer, http.StatusNotFound, "not-found", "Location not found")
		return
	}

	et := etag.WeakFromInt64s(loc.ID)
	if inm := c.GetHeader("If-None-Match"); inm != "" && inm == et {
		c.Status(http.StatusNotModified)
		return
	}

	c.Header("ETag", et)
	c.Header("Cache-Control", "public, max-age=60")
	c.JSON(http.StatusOK, loc)
}
