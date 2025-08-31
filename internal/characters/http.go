package characters

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"rick-and-morty-api/internal/data"
	"rick-and-morty-api/internal/platform/etag"
	"rick-and-morty-api/internal/platform/httpx"
)

func Mount(r *gin.Engine) {
	g := r.Group("/api/v1/characters")
	g.GET("", list)
	g.GET("/:id", get)
}

func list(c *gin.Context) {
	offset := httpx.ParseInt(c.Query("offset"), 0)
	limit := httpx.Clamp(httpx.ParseInt(c.Query("limit"), 20), 1, 100)
	name := c.Query("name")
	status := c.Query("status")

	items, total := data.ListCharacters(offset, limit, name, status)
	httpx.SetPageLinks(c.Writer, "/api/v1/characters", offset, limit, total, c.Request.URL.Query())
	c.Header("ETag", etag.WeakFromIDs(items, func(ch data.Character) int64 { return ch.ID }))
	c.Header("Cache-Control", "public, max-age=60")
	c.JSON(http.StatusOK, items)
}

func get(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	includeLoc := c.Query("include") == "location"

	ch, ok := data.GetCharacter(id)
	if !ok {
		httpx.WriteProblem(c.Writer, http.StatusNotFound, "not-found", "Character not found")
		return
	}

	et := etag.WeakFromInt64s(ch.ID)
	if inm := c.GetHeader("If-None-Match"); inm != "" && inm == et {
		c.Status(http.StatusNotModified)
		return
	}

	var locationName *string
	if includeLoc && ch.LocationID != nil {
		if loc, ok := data.GetLocation(*ch.LocationID); ok {
			locationName = &loc.Name
		}
	}

	out := struct {
		data.Character
		LocationName *string `json:"locationName,omitempty"`
	}{ch, locationName}

	c.Header("ETag", et)
	c.Header("Cache-Control", "public, max-age=60")
	c.JSON(http.StatusOK, out)
}
