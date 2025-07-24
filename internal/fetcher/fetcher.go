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

// Fetcher инкапсулирует http.Client с настройками
type Fetcher struct {
	client    *http.Client
	userAgent string
}

// NewFetcher создает новый Fetcher с таймаутом и user-agent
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

// FetchURL выполняет GET-запрос с контекстом и возвращает io.Reader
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
