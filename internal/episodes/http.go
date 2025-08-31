package episodes

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"rick-and-morty-api/internal/data"
	"rick-and-morty-api/internal/platform/etag"
	"rick-and-morty-api/internal/platform/httpx"
)

func Mount(r *gin.Engine) {
    g := r.Group("/api/v1/episodes")
    g.GET("", list)
    g.GET("/:id", get)
}

// list godoc
// @Summary List episodes
// @Description Read-only list of episodes with pagination and filtering
// @Tags Episodes
// @Produce json
// @Param offset query int false "Offset" default(0)
// @Param limit query int false "Page size" minimum(1) maximum(100) default(20)
// @Param name query string false "Exact name match"
// @Success 200 {array} data.Episode
// @Header 200 {string} Link "RFC 8288 pagination links"
// @Header 200 {string} ETag "Weak ETag for response variant"
// @Header 200 {string} Cache-Control "Cache policy"
// @Router /api/v1/episodes [get]
func list(c *gin.Context) {
    offset := httpx.ParseInt(c.Query("offset"), 0)
    limit := httpx.Clamp(httpx.ParseInt(c.Query("limit"), 20), 1, 100)
    name := c.Query("name")

	items, total := data.ListEpisodes(offset, limit, name)
	httpx.SetPageLinks(c.Writer, "/api/v1/episodes", offset, limit, total, c.Request.URL.Query())
	c.Header("ETag", etag.WeakFromIDs(items, func(e data.Episode) int64 { return e.ID }))
	c.Header("Cache-Control", "public, max-age=60")
	c.JSON(http.StatusOK, items)
}

// get godoc
// @Summary Get episode
// @Description Get episode by ID.
// @Tags Episodes
// @Produce json
// @Param id path int true "Episode ID"
// @Success 200 {object} data.Episode
// @Header 200 {string} ETag "Weak ETag for entity"
// @Header 200 {string} Cache-Control "Cache policy"
// @Failure 404 {object} httpx.Problem
// @Router /api/v1/episodes/{id} [get]
func get(c *gin.Context) {
    id, _ := strconv.ParseInt(c.Param("id"), 10, 64)

	ep, ok := data.GetEpisode(id)
	if !ok {
		httpx.WriteProblem(c.Writer, http.StatusNotFound, "not-found", "Episode not found")
		return
	}

	et := etag.WeakFromInt64s(ep.ID)
	if inm := c.GetHeader("If-None-Match"); inm != "" && inm == et {
		c.Status(http.StatusNotModified)
		return
	}

	c.Header("ETag", et)
	c.Header("Cache-Control", "public, max-age=60")
    c.JSON(http.StatusOK, ep)
}
