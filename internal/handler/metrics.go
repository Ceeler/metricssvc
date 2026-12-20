package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"github.com/Ceeler/metricssvc/internal/logger"
	"github.com/Ceeler/metricssvc/internal/model"
	"github.com/Ceeler/metricssvc/internal/service"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type Metrics struct {
	service *service.Metric
}

func NewMetrics(svc *service.Metric) Metrics {
	return Metrics{
		service: svc,
	}
}

type modelDTO struct {
	Name  string
	Value string
}

func (h Metrics) GetAllHandler(c *gin.Context) {
	all, err := h.service.GetAllMetrics(c.Request.Context())
	if handleError(c, err) {
		return
	}
	dtos := make([]modelDTO, 0, len(all))
	for _, m := range all {
		switch t := model.MetricType(m.MType); t {
		case model.Counter:
			dtos = append(dtos, modelDTO{Name: string(m.ID), Value: fmt.Sprint(*m.Delta)})
		case model.Gauge:
			dtos = append(dtos, modelDTO{Name: string(m.ID), Value: fmt.Sprint(*m.Value)})
		}
	}
	c.HTML(http.StatusOK, "index.tmpl", gin.H{
		"Metrics": dtos,
	})
}

func (h Metrics) GetHandler(c *gin.Context) {
	metricType := model.MetricType(c.Param("metric"))
	name := c.Param("name")
	metric, err := h.service.GetMetric(c.Request.Context(), metricType, name)
	if handleError(c, err) {
		return
	}
	if metric == nil {
		c.String(http.StatusNotFound, "Metric not found")
		return
	}

	var value string
	switch metricType {
	case model.Counter:
		value = fmt.Sprint(*metric.Delta)
	case model.Gauge:
		value = fmt.Sprint(*metric.Value)
	}
	c.String(http.StatusOK, "%s", value)
}

func (h Metrics) UpdateHandler(c *gin.Context) {
	metricType := c.Param("metric")
	name := c.Param("name")
	valueStr := c.Param("value")

	if name == "" {
		c.String(http.StatusNotFound, "404 page not found")
		return
	}

	if valueStr == "" {
		c.String(http.StatusBadRequest, "Value not presented")
		return
	}

	switch t := model.MetricType(metricType); t {
	case model.Counter:
		value, err := strconv.ParseInt(valueStr, 10, 64)
		if err != nil {
			c.String(http.StatusBadRequest, "Invalid counter value")
			return
		}
		handleError(c, h.service.UpdateCounter(c.Request.Context(), name, value))
	case model.Gauge:
		value, err := strconv.ParseFloat(valueStr, 64)
		if err != nil {
			c.String(http.StatusBadRequest, "Invalid gauge value")
			return
		}
		handleError(c, h.service.UpdateGauge(c.Request.Context(), name, value))
	default:
		c.String(http.StatusBadRequest, "Metric type not supported")
	}
}

func (h Metrics) UpdateJSONHandler(c *gin.Context) {
	if c.ContentType() != gin.MIMEJSON {
		c.String(http.StatusUnsupportedMediaType, "Accepting json type")
		return
	}
	var dto model.MetricsDto

	if err := json.NewDecoder(c.Request.Body).Decode(&dto); err != nil {
		c.String(http.StatusBadRequest, "error decoding json body")
		return
	}

	switch t := model.MetricType(dto.MType); t {
	case model.Counter:
		if dto.Delta == nil {
			c.String(http.StatusBadRequest, "Delta null for Counter")
			return
		}
		handleError(c, h.service.UpdateCounter(c.Request.Context(), dto.ID, *dto.Delta))
	case model.Gauge:
		if dto.Value == nil {
			c.String(http.StatusBadRequest, "Value null for Gauge")
			return
		}
		handleError(c, h.service.UpdateGauge(c.Request.Context(), dto.ID, *dto.Value))
	default:
		c.String(http.StatusBadRequest, "Metric type not supported")
	}
}

func (h Metrics) GetJSONHandler(c *gin.Context) {
	if c.ContentType() != gin.MIMEJSON {
		c.String(http.StatusUnsupportedMediaType, "Accepting json type")
		return
	}

	var dto model.MetricsDto

	if err := json.NewDecoder(c.Request.Body).Decode(&dto); err != nil {
		c.String(http.StatusBadRequest, "error decoding json body")
		return
	}

	metricType := model.MetricType(dto.MType)

	if !metricType.IsValid() {
		c.String(http.StatusBadRequest, "Metric type not supported")
		return
	}

	if len(dto.ID) == 0 {
		c.String(http.StatusBadRequest, "ID is not provided")
		return
	}

	value, err := h.service.GetMetric(c.Request.Context(), metricType, dto.ID)
	if handleError(c, err) {
		return
	}

	if value == nil {
		c.String(http.StatusNotFound, "404 not found")
		return
	}

	j, err := json.Marshal(model.MetricsDto{
		ID:    value.ID,
		MType: value.MType,
		Value: value.Value,
		Delta: value.Delta,
	})

	if handleError(c, err) {
		return
	}
	c.Header("Content-Type", gin.MIMEJSON)
	if _, err := c.Writer.Write(j); err != nil {
		logger.Get().Error("Error with writing JSON content", zap.Error(err))
		c.String(http.StatusInternalServerError, "Server error")
	}
}

func handleError(c *gin.Context, err error) bool {
	if err != nil {
		logger.Get().Error("Internal error with response", zap.Error(err))
		c.String(http.StatusInternalServerError, "Server error")
		return true
	}
	return false
}
