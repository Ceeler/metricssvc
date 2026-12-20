package server

import (
	"database/sql"
	"embed"
	"io/fs"
	"net/http"

	"github.com/Ceeler/metricssvc/internal/handler"
	"github.com/Ceeler/metricssvc/internal/logger"
	"github.com/Ceeler/metricssvc/internal/service"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

//go:embed templates/*
var tmplFS embed.FS

func Run(address string, db *sql.DB, service *service.Metric) {
	log := logger.Get()
	router := gin.Default()
	router.Use(LoggerMidleware(log.With(zap.String("component", "logger-middleware"))))
	router.Use(GZIPMiddleware)

	setupMetricRouter(router, service)
	router.GET("/ping", handler.Ping(db))

	if err := router.Run(address); err != nil {
		log.Fatal("Error during server start", zap.Error(err))
	}
}

func setupMetricRouter(router *gin.Engine, service *service.Metric) {
	router.RedirectTrailingSlash = false
	sub, _ := fs.Sub(tmplFS, "templates")
	router.LoadHTMLFS(http.FS(sub), "*.tmpl")

	h := handler.NewMetrics(service)
	router.POST("/update/:metric/:name/:value", h.UpdateHandler)
	router.GET("/value/:metric/:name", h.GetHandler)
	router.GET("/", h.GetAllHandler)
	router.POST("/update", h.UpdateJSONHandler)
	router.POST("/update/", h.UpdateJSONHandler)
	router.POST("/value", h.GetJSONHandler)
	router.POST("/value/", h.GetJSONHandler)
}
