package archive

import (
	"context"
	"io"
	"net/http"
	"time"
)

var client = &http.Client{Timeout: 60 * time.Second}

// Response is the fetched archive body and the validators it answered with.
type Response struct {
	Body         []byte
	ETag         string
	LastModified string
	NotModified  bool
}

// Fetch reads url, sending the conditional headers when set.
func Fetch(ctx context.Context, url, etag, lastModified string) (*Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	if etag != "" {
		req.Header.Set("If-None-Match", etag)
	}
	if lastModified != "" {
		req.Header.Set("If-Modified-Since", lastModified)
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	out := &Response{
		ETag:         resp.Header.Get("ETag"),
		LastModified: resp.Header.Get("Last-Modified"),
	}
	if resp.StatusCode == http.StatusNotModified {
		out.NotModified = true
		return out, nil
	}
	if resp.StatusCode != http.StatusOK {
		return nil, &StatusError{URL: url, Status: resp.Status}
	}
	out.Body, err = io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	return out, nil
}

// StatusError reports a fetch that answered a status other than 200 or 304.
type StatusError struct {
	URL    string
	Status string
}

// Error renders the URL and its status.
func (e *StatusError) Error() string {
	return "fetch " + e.URL + ": " + e.Status
}
