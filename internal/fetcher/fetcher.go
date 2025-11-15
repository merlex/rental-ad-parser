package fetcher

import (
	"bytes"
	"context"
	"io"
	"log"
	"net/http"
	"net/http/cookiejar"
	"time"
)

// Fetcher encapsulates an http.Client with custom settings.
// It is used to fetch web pages.
type Fetcher struct {
	client    *http.Client
	userAgent string
}

// NewFetcher creates a new Fetcher with a specified timeout and user-agent.
//
// Parameters:
//   - timeout: The timeout for HTTP requests.
//   - userAgent: The User-Agent string to use for requests.
//
// Returns:
//   - A pointer to the newly created Fetcher.
func NewFetcher(timeout time.Duration, userAgent string) *Fetcher {
	jar, err := cookiejar.New(nil)
	if err != nil {
		log.Fatalf("Got error while creating cookie jar %s", err.Error())
	}
	return &Fetcher{
		client: &http.Client{
			Timeout: timeout,
			Jar:     jar,
		},
		userAgent: userAgent,
	}
}

// FetchURL performs a GET request with a context and returns the response body as an io.Reader.
//
// Parameters:
//   - ctx: The context for the request.
//   - url: The URL to fetch.
//
// Returns:
//   - An io.Reader for the response body.
//   - An error if the request fails or the status code is not 200.
func (f *Fetcher) FetchURL(ctx context.Context, url string) (io.Reader, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Add("accept", "text/html,application/xhtml+xml,application/xml;q=0.9,image/avif,image/webp,image/apng,*/*;q=0.8,application/signed-exchange;v=b3;q=0.9")
	req.Header.Add("user-agent", f.userAgent)
	req.Header.Add("accept-language", "ru-RU,ru;q=0.9")

	res, err := f.client.Do(req)
	if err != nil {
		return nil, err
	}
	if res.StatusCode != 200 {
		return nil, err
	}
	html, err := io.ReadAll(res.Body)
	res.Body.Close()
	if err != nil {
		return nil, err
	}
	return bytes.NewReader(html), nil
}
