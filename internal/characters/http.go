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

// list godoc
// @Summary List characters
// @Description Read-only list of characters with pagination and filtering
// @Tags Characters
// @Produce json
// @Param offset query int false "Offset" default(0)
// @Param limit query int false "Page size" minimum(1) maximum(100) default(20)
// @Param name query string false "Exact name match"
// @Param status query string false "Status filter"
// @Success 200 {array} data.Character
// @Header 200 {string} Link "RFC 8288 pagination links"
// @Header 200 {string} ETag "Weak ETag for response variant"
// @Header 200 {string} Cache-Control "Cache policy"
// @Router /api/v1/characters [get]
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

// get godoc
// @Summary Get character
// @Description Get character by ID. Optional enrichment for location name.
// @Tags Characters
// @Produce json
// @Param id path int true "Character ID"
// @Param include query string false "Optional enrichment" Enums(location)
// @Success 200 {object} data.Character
// @Header 200 {string} ETag "Weak ETag for entity"
// @Header 200 {string} Cache-Control "Cache policy"
// @Failure 404 {object} httpx.Problem
// @Router /api/v1/characters/{id} [get]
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
