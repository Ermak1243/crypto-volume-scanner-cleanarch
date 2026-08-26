package service

import (
	"context"
	"net/http"
	"time"
)

// HTTPRequest provides a wrapper for executing HTTP requests with a timeout
type HTTPRequest struct {
	client http.Client
}

// NewHTTPRequest creates a new HTTPRequest instance with the specified timeout
func NewHTTPRequest(requestTimeout time.Duration) *HTTPRequest {
	return &HTTPRequest{
		client: http.Client{Timeout: requestTimeout},
	}
}

// Get executes a GET request to the specified URL and returns the response
func (hr *HTTPRequest) Get(ctx context.Context, url string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	return hr.client.Do(req)
}
