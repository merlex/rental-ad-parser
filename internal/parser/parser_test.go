package parser

import (
	"context"
	"io"
	"strings"
	"testing"
)

type mockFetcher struct {
	html string
}

func (m *mockFetcher) FetchURL(ctx context.Context, url string) (io.Reader, error) {
	return strings.NewReader(m.html), nil
}

func TestMyHomeParser_Parse(t *testing.T) {
	html := `<div class="statement-row-search"><div class="statement-card"><div class="card-container" href="/ad/1"><div class="card-body"><div class="card-title">TestTitle</div><div class="card-text"><div class="address">TestAddr</div><div class="statement-date">2024-06-01</div><div class="item-price-usd">1000</div><div class="item-size">50</div><div class="options"><div class="stairs-hover">3</div></div></div></div></div></div>`
	parser := &MyHomeParser{}
	mock := &mockFetcher{html: html}
	ads, err := parser.Parse(context.Background(), mock, "url")
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if len(ads) != 1 || ads[0].Title != "TestTitle" {
		t.Errorf("unexpected parse result: %+v", ads)
	}
}

func TestSsGeParser_Parse(t *testing.T) {
	html := `<div class="latest_articles_block listing-section"><div class="latest_article_each"><div class="DesktopArticleLayout"><div class="latest_desc"><div><a href="/ad/2"><span class="latest_title"><span class="TiTleSpanList">TestTitle2</span></span></a></div><div class="StreeTaddressList">Addr2</div><div class="listing_bottom_info"><span class="add_time">2024-06-02</span></div><div class="latest_flat_km">60</div><div class="latest_stair_count">4</div></div><div class="latest_right"><span class="price-spot dalla"><span class="latest_price">2000</span></span></div></div></div></div>`
	parser := &SsGeParser{}
	mock := &mockFetcher{html: html}
	ads, err := parser.Parse(context.Background(), mock, "url")
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if len(ads) != 1 || ads[0].Title != "TestTitle2" {
		t.Errorf("unexpected parse result: %+v", ads)
	}
}
