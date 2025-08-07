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
	html := `
	<div class="latest_articles_block">
		<div class="listing-container">
			<div class="top-grid-lard">
				<div>
					<a href="/ad/2">
						<div>
							<div>
								<h2 class="listing-detailed-item-title">Аренда 3-комнатная Квартира. Батуми</h2>
								<div><span class="listing-detailed-item-price">400 $</span></div>
								<h5 class="listing-detailed-item-address"><span class="icon-location_on-fill"></span>Поселок Тамар</h5>
								<p class="listing-detailed-item-desc"></p>
								<div>
									<div><span class="icon-crop_free"></span>65 m²</div>
									<div><span class="icon-bed"></span>2</div>
									<div><span class="icon-stairs"></span>2/4</div>
								</div>
							</div>
						</div>
					</a>
				</div>
			</div>
		</div>
	</div>`
	parser := &SsGeParser{}
	mock := &mockFetcher{html: html}
	ads, err := parser.Parse(context.Background(), mock, "url")
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if len(ads) != 1 {
		t.Errorf("unexpected parse result: %+v", ads)
	}
}
