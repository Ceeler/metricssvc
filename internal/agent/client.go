package agent

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"github.com/Ceeler/metricssvc/internal/logger"
	"github.com/Ceeler/metricssvc/internal/model"
	"go.uber.org/zap"
)

type MetricSender interface {
	SendMetric(metric model.MetricType, name, value string) error
	SendMetricJSON(metric model.MetricType, name string, delta *int64, value *float64) error
}

type HTTPSender struct {
	Client *http.Client
	URL    *url.URL
}

var _ MetricSender = HTTPSender{}

func NewDefaultSender(host string) (*HTTPSender, error) {
	url, err := url.Parse(host)

	if err != nil {
		return nil, err
	}

	client := &http.Client{}
	client.Timeout = time.Duration(5) * time.Second

	return &HTTPSender{
		Client: client,
		URL:    url,
	}, nil
}

// Deprecated use SendMetricJson instead
func (hs HTTPSender) SendMetric(metric model.MetricType, name, value string) error {
	log := logger.Get()
	log.Info("Send metric", zap.String("type", string(metric)),
		zap.String("name", name),
		zap.String("value", value))

	metricURL := hs.URL.JoinPath("update", string(metric), name, value).String()
	resp, err := hs.Client.Post(metricURL, "text/plain", nil)

	if err != nil {
		return err
	}

	defer resp.Body.Close()

	_, _ = io.Copy(io.Discard, resp.Body)

	if resp.StatusCode >= 300 {
		return fmt.Errorf("server return not success status: %d", resp.StatusCode)
	}

	return nil
}

func (hs HTTPSender) SendMetricJSON(metric model.MetricType, name string, delta *int64, value *float64) error {
	metricURL := hs.URL.JoinPath("update").String()
	dto := model.MetricsDto{
		ID:    name,
		MType: string(metric),
		Value: value,
		Delta: delta,
	}
	var body bytes.Buffer
	gw := gzip.NewWriter(&body)

	if err := json.NewEncoder(gw).Encode(dto); err != nil {
		return err
	}

	if err := gw.Close(); err != nil {
		return err
	}

	req, err := http.NewRequest(http.MethodPost, metricURL, &body)
	if err != nil {
		return err
	}

	req.Header.Add("Content-Type", "application/json")
	req.Header.Add("Content-Encoding", "gzip")
	resp, err := hs.Client.Do(req)

	if err != nil {
		return err
	}

	defer resp.Body.Close()

	_, _ = io.Copy(io.Discard, resp.Body)

	if resp.StatusCode >= 300 {
		return fmt.Errorf("server return not success status: %d", resp.StatusCode)
	}

	return nil
}
