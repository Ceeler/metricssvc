package handler

import (
	"database/sql"
	"net/http"

	"github.com/Ceeler/metricssvc/internal/logger"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func Ping(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		if db == nil {
			c.String(http.StatusInternalServerError, "Database not enabled")
			return
		}
		log := logger.Get()
		if err := db.PingContext(c.Request.Context()); err != nil {
			log.Error("Error connecting to database", zap.Error(err))
			c.Status(http.StatusInternalServerError)
		} else {
			c.Status(http.StatusOK)
		}
	}
}
