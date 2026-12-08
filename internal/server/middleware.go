package server

import (
	"bytes"
	"compress/gzip"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type gzipWriter struct {
	gin.ResponseWriter
	context *gin.Context
	buffer  bytes.Buffer
}

func LoggerMidleware(log *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		t := time.Now()

		c.Next()

		latency := time.Since(t)
		log.Info("Receive request",
			zap.String("Method", c.Request.Method),
			zap.String("URI", c.Request.URL.String()),
			zap.Duration("time", latency))

		status := c.Writer.Status()
		bodySize := c.Writer.Size()
		log.Info("Request processed",
			zap.String("Method", c.Request.Method),
			zap.String("URI", c.Request.URL.String()),
			zap.Int("Status", status),
			zap.Int("Body", bodySize))
	}
}

func GZIPMiddleware(c *gin.Context) {
	if c.Request.Header.Get("Content-Encoding") == "gzip" {
		gr, err := gzip.NewReader(c.Request.Body)
		defer gr.Close()

		if err != nil {
			c.String(http.StatusBadRequest, "Couldn't decode gzip content: %s", err.Error())
			c.Abort()
			return
		}
		c.Request.Body = gr
	}

	var gw *gzipWriter
	if strings.Contains(c.Request.Header.Get("Accept-Encoding"), "gzip") {
		gw = &gzipWriter{
			c.Writer,
			c,
			*bytes.NewBuffer(nil),
		}
		c.Writer = gw
	}

	c.Next()

	if gw != nil {
		if isGZIPAllowed(c) {
			c.Header("Content-Encoding", "gzip")
			wr := gzip.NewWriter(gw.ResponseWriter)
			if _, err := wr.Write(gw.buffer.Bytes()); err != nil {
				c.Error(err)
			}
			if err := wr.Close(); err != nil {
				_ = c.Error(err)
			}
		} else {
			_, err := gw.ResponseWriter.Write(gw.buffer.Bytes())
			if err != nil {
				c.Error(err)
			}
		}
	}
}

func (gw *gzipWriter) Write(data []byte) (int, error) {
	return gw.buffer.Write(data)
}

func isGZIPAllowed(c *gin.Context) bool {
	return c.Writer.Status() < 300 &&
		(strings.Contains(c.Writer.Header().Get("Content-Type"), gin.MIMEJSON) ||
			strings.Contains(c.Writer.Header().Get("Content-Type"), gin.MIMEHTML))
}
