package main

import (
	// "fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

type URL struct {
	OriginalURL string `json:"original_url"`
}

func newRouter() *gin.Engine {
	r := gin.Default()

	srv := &Server{store: NewStore()}

	r.POST("/api/v1/urls", srv.shortenURL)
	r.GET("/:code", srv.redirect)

	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	return r
}

func main() {
	newRouter().Run()
}
