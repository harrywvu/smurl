package main

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type Server struct {
	store LinkStore
}

func (s *Server) shortenURL(c *gin.Context) {

	var req URL

	err := c.ShouldBindJSON(&req)

	if err != nil {
		respondError(c, 400, "invalid_json", "invalid request")
		return
	}

	trimmed, err := validateURL(req.OriginalURL)
	if err != nil {
		respondError(c, 400, "invalid_url", err.Error())
		return
	}

	created := time.Now().UTC().Format(time.RFC3339)

	for {
		code, err := newCode()

		if err != nil {
			respondError(c, 500, "internal_error", "could not generate code")
			return
		}

		createdOK, err :=  s.store.Create(c.Request.Context(), code, trimmed)

		if err != nil {
			respondError(c, 500, "internal_error", "could not save link")
			return
		}

		if !createdOK {
			continue
		}

		shortURL := "http://localhost:8080/" + code

		c.JSON(201, gin.H{
			"code":         code,
			"short_url":    shortURL,
			"original_url": trimmed,
			"created_at":   created,
		})
		return
	}
}

func (s *Server) redirect(c *gin.Context) {
	code := c.Param("code")

	url, ok, err := s.store.Resolve(c.Request.Context(), code)

	if err != nil {
		respondError(c, 500, "internal_error", "could not look up link")
		return
	}

	if !ok {
		respondError(c, 404, "not_found", "short_url not found")
		return
	}

	c.Redirect(http.StatusFound, url)
}
