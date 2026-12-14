package eureka

import (
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"
)

const maxApplicationsResponseBytes = 8 << 20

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
		return nil, errors.New("invalid Eureka request URL")
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			return nil, context.DeadlineExceeded
		}
		return nil, errors.New("Eureka request failed")
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected Eureka status %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxApplicationsResponseBytes+1))
	if err != nil {
		return nil, errors.New("failed to read Eureka response")
	}
	if len(body) > maxApplicationsResponseBytes {
		return nil, fmt.Errorf("read body: response exceeds %d bytes", maxApplicationsResponseBytes)
	}

	var apps Applications
	if err := xml.Unmarshal(body, &apps); err != nil {
		return nil, errors.New("invalid Eureka XML response")
	}

	return &apps, nil
}
