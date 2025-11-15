package parser

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/cookiejar"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/PuerkitoBio/goquery"
	"github.com/merlex/rental-ad-parser/internal/model"
)

// FetcherInterface defines the interface for a web page fetcher.
type FetcherInterface interface {
	FetchURL(ctx context.Context, url string) (io.Reader, error)
}

// AdParser describes the interface for an ad parser.
type AdParser interface {
	Parse(ctx context.Context, fetcher FetcherInterface, url string) ([]model.Ad, error)
}

// MyHomeParser implements AdParser for the myhome.ge website.
type MyHomeParser struct{}

// Parse scrapes rental ads from a myhome.ge URL.
//
// Parameters:
//   - ctx: The context for the request.
//   - f: The FetcherInterface to use for fetching the URL.
//   - url: The URL of the page to parse.
//
// Returns:
//   - A slice of model.Ad containing the parsed ads.
//   - An error if fetching or parsing fails.
func (p *MyHomeParser) Parse(ctx context.Context, f FetcherInterface, url string) ([]model.Ad, error) {
	items := []model.Ad{}
	reader, err := f.FetchURL(ctx, url)
	if err != nil {
		return nil, err
	}
	doc, err := goquery.NewDocumentFromReader(reader)
	if err != nil {
		return nil, err
	}

	doc.Find(".statement-card").Each(func(i int, s *goquery.Selection) {
		link, _ := s.Find(".card-container").Attr("href")
		title := s.Find(".card-container .card-body .card-title").Text()
		address := s.Find(".card-container .card-body .card-text .address").Text()
		updated := s.Find(".card-container .card-body .card-text .statement-date").Text()
		price := s.Find(".card-container .card-body .card-text .item-price-usd").Text()
		price = strings.ReplaceAll(price, " ", "")
		priceInt, _ := strconv.Atoi(strings.TrimSpace(price))

		square := s.Find(".card-container .card-body .card-text .item-size").Text()
		squareInt := 0
		squareArr := strings.Fields(square)
		if len(squareArr) > 0 {
			squareFloat, _ := strconv.ParseFloat(squareArr[0], 32)
			squareInt = int(squareFloat)
		}

		floor := s.Find(".card-container .card-body .card-text .options div.stairs-hover").Text()
		floorArr := strings.Fields(floor)
		floorInt := 0
		if len(floorArr) > 0 {
			if len(floorArr) > 1 {
				floorInt, _ = strconv.Atoi(strings.TrimSpace(floorArr[1]))
			} else {
				floorInt, _ = strconv.Atoi(strings.TrimSpace(floorArr[0]))
			}
		}

		if priceInt > 0 && squareInt > 0 && floorInt > 0 {
			a := model.Ad{
				Link:    strings.TrimSpace(link),
				Title:   strings.TrimSpace(title),
				Address: strings.TrimSpace(address),
				Price:   priceInt,
				Square:  squareInt,
				Floor:   floorInt,
				Updated: updated,
			}
			items = append(items, a)
		}
	})

	return items, nil
}

// SsGeParser implements AdParser for the ss.ge website.
type SsGeParser struct{}

// Parse scrapes rental ads from a ss.ge URL.
//
// Parameters:
//   - ctx: The context for the request.
//   - f: The FetcherInterface to use for fetching the URL.
//   - url: The URL of the page to parse.
//
// Returns:
//   - A slice of model.Ad containing the parsed ads.
//   - An error if fetching or parsing fails.
func (p *SsGeParser) Parse(ctx context.Context, f FetcherInterface, url string) ([]model.Ad, error) {
	items := []model.Ad{}
	reader, err := f.FetchURL(ctx, url)
	if err != nil {
		return nil, err
	}
	doc, err := goquery.NewDocumentFromReader(reader)
	if err != nil {
		return nil, err
	}

	doc.Find(".listing-container .top-grid-lard div > a").Each(func(i int, s *goquery.Selection) {
		link, _ := s.Attr("href")
		title := s.Find("div > div .listing-detailed-item-title").Text()

		price := s.Find("div > div .listing-detailed-item-price").Text()
		price = strings.ReplaceAll(price, " ", "")
		intVar := 0
		if len(price) > 0 {
			f, _ := strconv.ParseFloat(price[:len(price)-1], 64)
			intVar = int(f)
		}
		square := s.Find("div > div > div > div:nth-child(1)").Text()
		squareInt := 0
		squareArr := strings.Fields(strings.TrimSpace(square))
		if len(squareArr) > 0 {
			squareFloat, _ := strconv.ParseFloat(squareArr[0], 32)
			squareInt = int(squareFloat)
		}
		floor := s.Find("div > div > div > div:nth-child(2)").Text()
		floorInt := 0
		floorArr := strings.Fields(strings.TrimSpace(floor))
		if len(floorArr) > 0 {
			floorInt, _ = strconv.Atoi(floorArr[0])
		}
		address := strings.TrimSpace(s.Find("div > div .listing-detailed-item-address").Text())
		updated := strings.TrimSpace(s.Find("div > div .create-date").Text())

		a := model.Ad{
			Link:    "https://ss.ge" + strings.TrimSpace(link),
			Title:   strings.TrimSpace(title),
			Address: address,
			Price:   intVar,
			Square:  squareInt,
			Floor:   floorInt,
			Updated: updated,
		}
		items = append(items, a)
	})
	return items, nil
}

// AvitoParser implements AdParser for the avito website.
type AvitoParser struct{}

// Parse scrapes rental ads from an avito URL.
//
// Parameters:
//   - ctx: The context for the request.
//   - f: The FetcherInterface to use for fetching the URL.
//   - url: The URL of the page to parse.
//
// Returns:
//   - A slice of model.Ad containing the parsed ads.
//   - An error if fetching or parsing fails.
func (p *AvitoParser) Parse(ctx context.Context, f FetcherInterface, url string) ([]model.Ad, error) {
	items := []model.Ad{}
	reader, err := f.FetchURL(ctx, url)
	if err != nil {
		return nil, err
	}
	doc, err := goquery.NewDocumentFromReader(reader)
	if err != nil {
		return nil, err
	}

	doc.Find(".latest_articles_block.listing-section .latest_article_each").Each(func(i int, s *goquery.Selection) {
		link, _ := s.Find(".DesktopArticleLayout .latest_desc > div > a").Attr("href")
		title := s.Find(".DesktopArticleLayout .latest_desc > div > a .latest_title").Text()
		price := s.Find(".DesktopArticleLayout .latest_right .price-spot.dalla .latest_price").Text()
		price = strings.ReplaceAll(price, " ", "")
		intVar, _ := strconv.Atoi(strings.TrimSpace(price))
		square, _ := strconv.Atoi(strings.TrimSpace(price))
		floor, _ := strconv.Atoi(strings.TrimSpace(price))
		a := model.Ad{
			Link:    strings.TrimSpace(link),
			Title:   strings.TrimSpace(title),
			Address: "",
			Price:   intVar,
			Square:  square,
			Floor:   floor,
			Updated: "",
		}
		items = append(items, a)
	})
	return items, nil
}

var client http.Client

func init() {
	jar, err := cookiejar.New(nil)
	if err != nil {
		log.Fatalf("Got error while creating cookie jar %s", err.Error())
	}
	client = http.Client{
		Timeout: time.Duration(60) * time.Second,
		Jar:     jar,
	}
}

// ScrapeUrl fetches a URL and returns its content as an io.Reader.
//
// Parameters:
//   - url: The URL to scrape.
//
// Returns:
//   - An io.Reader for the response body.
func ScrapeUrl(url string) io.Reader {
	log.Println(url)
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		log.Fatal(err)
	}

	req.Header.Add("accept", "text/html,application/xhtml+xml,application/xml;q=0.9,image/avif,image/webp,image/apng,*/*;q=0.8,application/signed-exchange;v=b3;q=0.9")
	req.Header.Add("user-agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/108.0.0.0 Safari/537.36")
	req.Header.Add("accept-language", "ru-RU,ru;q=0.9")

	res, err := client.Do(req)
	if err != nil {
		log.Fatal(err)
	}
	defer res.Body.Close()

	if res.StatusCode != 200 {
		log.Fatalf("status code error: %d %s", res.StatusCode, res.Status)
	}

	html, err := io.ReadAll(res.Body)
	if err != nil {
		log.Fatal(err)
	}
	return bytes.NewReader(html)
}

// PrepareParse prepares and initiates the parsing process for a list of URLs.
//
// Parameters:
//   - urls: A slice of URLs to parse.
func PrepareParse(urls []string) {
	var wg sync.WaitGroup
	ch := make(chan model.Ad, 10)

	myHomeParser := &MyHomeParser{}
	ssGeParser := &SsGeParser{}

	if len(urls) > 0 {
		url := urls[0]
		for i := 1; i < 21; i++ {
			wg.Add(1)
			go func(j int) {
				defer wg.Done()
				urlWithPage := fmt.Sprintf("%s&Page=%d", url, j)
				time.Sleep(2 * time.Second)
				items, err := myHomeParser.Parse(context.Background(), nil, urlWithPage)
				if err != nil {
					log.Fatal(err)
					return
				}
				for _, item := range items {
					ch <- item
				}
			}(i)
		}
		if len(urls) > 1 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				items, err := ssGeParser.Parse(context.Background(), nil, urls[1])
				if err != nil {
					log.Fatal(err)
					return
				}
				for _, item := range items {
					ch <- item
				}
			}()
		}
	}

	go func() {
		wg.Wait()
		close(ch)
	}()

	f, err := os.Create("apartments.csv")
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	j, err := f.WriteString("\"Title\",\"Square\",\"Price\",\"Floor\",\"Address\",\"Updated\",\"Link\"\n")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("wrote %d bytes\n", j)
	err = f.Sync()
	if err != nil {
		log.Fatal(err)
	}

	index := 0
	for item := range ch {
		index++
		fmt.Printf("write item %d!\n", index)
		writeAd(item, f)
	}
}

// writeAd writes a single ad to a CSV file.
// This is a temporary function and will be moved to the storage package.
//
// Parameters:
//   - a: The ad to write.
//   - f: The file to write to.
func writeAd(a model.Ad, f *os.File) {
	_, err := f.WriteString(fmt.Sprintf("\"%s\",\"%d\",\"%d\",\"%d\",\"%s\",\"%s\",\"%s\"\n", a.Title, a.Square, a.Price, a.Floor, a.Address, a.Updated, a.Link))
	if err != nil {
		log.Fatal(err)
	}
	err = f.Sync()
	if err != nil {
		log.Fatal(err)
	}
}
