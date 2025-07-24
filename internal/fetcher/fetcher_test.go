package fetcher

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestFetcher_FetchURL(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("<html><body>ok</body></html>"))
	}))
	defer ts.Close()

	f := NewFetcher(2*time.Second, "TestAgent")
	ctx := context.Background()
	reader, err := f.FetchURL(ctx, ts.URL)
	if err != nil {
		t.Fatalf("FetchURL failed: %v", err)
	}
	b, err := io.ReadAll(reader)
	if err != nil {
		t.Fatalf("ReadAll failed: %v", err)
	}
	if !strings.Contains(string(b), "ok") {
		t.Errorf("unexpected body: %s", string(b))
	}
}
