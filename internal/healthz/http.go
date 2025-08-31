package healthz

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Mount registers the /healthz endpoint.
func Mount(r *gin.Engine) {
	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
}
