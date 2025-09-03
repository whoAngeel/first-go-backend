package app

import (
	"hotelsvc/internal/health"

	"github.com/gin-gonic/gin"
)

func NewServer() *gin.Engine {
	r := gin.Default()
	health.RegisterRoutes(r)
	return r
}
