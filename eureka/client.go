package eureka

import (
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const (
	maxApplicationsResponseBytes = 8 << 20
	errorBodyPreviewBytes        = 512
)

type Client struct {
	baseURL    string
	httpClient *http.Client
}

func NewClient(baseURL string, timeout time.Duration) *Client {
	return &Client{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: timeout,
		},
	}
}

func (c *Client) FetchApplications() (*Applications, error) {
	url := c.baseURL + "/apps"
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("GET %s: %w", url, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, errorBodyPreviewBytes))
		return nil, fmt.Errorf("GET %s: unexpected status %d, body preview: %q", url, resp.StatusCode, sanitizePreview(body))
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxApplicationsResponseBytes+1))
	if err != nil {
		return nil, fmt.Errorf("read body: %w", err)
	}
	if len(body) > maxApplicationsResponseBytes {
		return nil, fmt.Errorf("read body: response exceeds %d bytes", maxApplicationsResponseBytes)
	}

	var apps Applications
	if err := xml.Unmarshal(body, &apps); err != nil {
		return nil, fmt.Errorf("unmarshal xml: %w", err)
	}

	return &apps, nil
}

func sanitizePreview(body []byte) string {
	preview := strings.ReplaceAll(string(body), "\n", " ")
	preview = strings.ReplaceAll(preview, "\r", " ")
	return strings.TrimSpace(preview)
}
