package parser

import (
	"bytes"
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
)

type Ad struct {
	link    string
	title   string
	address string
	price   int
	square  int
	floor   int
	updated string
}
type AdBox struct {
	Items []Ad
}

func (box *AdBox) AddItem(item Ad) []Ad {
	box.Items = append(box.Items, item)
	return box.Items
}
func (box *AdBox) Len() int {
	return len(box.Items)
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

func ScrapeUrl(url string) io.Reader {
	log.Println(url)
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		log.Fatal(err)
	}

	//Set headers
	req.Header.Add("accept", "text/html,application/xhtml+xml,application/xml;q=0.9,image/avif,image/webp,image/apng,*/*;q=0.8,application/signed-exchange;v=b3;q=0.9")
	req.Header.Add("user-agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/108.0.0.0 Safari/537.36")
	req.Header.Add("accept-language", "ru-RU,ru;q=0.9")

	// Request the HTML page.
	res, err := client.Do(req)
	if err != nil {
		log.Fatal(err)
	}
	defer res.Body.Close()

	if res.StatusCode != 200 {
		log.Fatalf("status code error: %d %s", res.StatusCode, res.Status)
	}

	// Load the HTML document
	html, err := io.ReadAll(res.Body)
	if err != nil {
		log.Fatal(err)
	}
	return bytes.NewReader(html)
}

func parseUrl(url string) *goquery.Document {
	//Request the HTML page
	doc, err := goquery.NewDocumentFromReader(ScrapeUrl(url))
	if err != nil {
		log.Fatal(err)
	}
	return doc
}

func ParseAvitoUrl(url string) ([]Ad, error) {
	items := []Ad{}
	doc := parseUrl(url)

	// Find the review items
	doc.Find(".latest_articles_block.listing-section .latest_article_each").Each(func(i int, s *goquery.Selection) {
		// For each item found, get the title
		link, _ := s.Find(".DesktopArticleLayout .latest_desc > div > a").Attr("href")
		title := s.Find(".DesktopArticleLayout .latest_desc > div > a .latest_title").Text()
		price := s.Find(".DesktopArticleLayout .latest_right .price-spot.dalla .latest_price").Text()
		price = strings.ReplaceAll(price, " ", "")
		intVar, _ := strconv.Atoi(strings.TrimSpace(price))
		square, _ := strconv.Atoi(strings.TrimSpace(price))
		floor, _ := strconv.Atoi(strings.TrimSpace(price))
		a := Ad{strings.TrimSpace(link), strings.TrimSpace(title), "", intVar, square, floor, ""}
		items = append(items, a)
	})
	return items, nil
}

func ParseSsGeUrl(url string) ([]Ad, error) {
	items := []Ad{}
	doc := parseUrl(url)

	// Find the review items
	doc.Find(".latest_articles_block.listing-section .latest_article_each").Each(func(i int, s *goquery.Selection) {
		// For each item found, get the title
		link, _ := s.Find(".DesktopArticleLayout .latest_desc > div > a").Attr("href")
		title := s.Find(".DesktopArticleLayout .latest_desc > div > a .latest_title .TiTleSpanList").Text()
		price := s.Find(".DesktopArticleLayout .latest_right .price-spot.dalla .latest_price").Nodes[0].FirstChild.Data
		price = strings.ReplaceAll(price, " ", "")
		intVar, _ := strconv.Atoi(strings.TrimSpace(price))
		square := s.Find(".DesktopArticleLayout .latest_desc .latest_flat_km").Text()
		squareInt := 0
		squareArr := strings.Fields(strings.TrimSpace(square))
		if len(squareArr) > 0 {
			squareFloat, _ := strconv.ParseFloat(squareArr[0], 32)
			squareInt = int(squareFloat)
		}
		floor := s.Find(".DesktopArticleLayout .latest_desc .latest_stair_count").Text()
		floorInt := 0
		floorArr := strings.Fields(strings.TrimSpace(floor))
		if len(floorArr) > 0 {
			floorInt, _ = strconv.Atoi(floorArr[0])
		}
		address := strings.TrimSpace(s.Find(".DesktopArticleLayout .latest_desc .StreeTaddressList").Text())
		updated := strings.TrimSpace(s.Find(".DesktopArticleLayout .latest_desc .listing_bottom_info .add_time").Text())

		a := Ad{
			"https://ss.ge" + strings.TrimSpace(link),
			strings.TrimSpace(title),
			address,
			intVar,
			squareInt,
			floorInt,
			updated,
		}
		items = append(items, a)
	})
	return items, nil
}

func ParseMyhomeGeUrl(url string) ([]Ad, error) {
	items := []Ad{}
	doc := parseUrl(url)
	// Find the review items

	doc.Find(".statement-row-search .statement-card").Each(func(i int, s *goquery.Selection) {
		// For each item found, get the title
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
			floorInt, _ = strconv.Atoi(strings.TrimSpace(floorArr[1]))
		}

		if priceInt > 0 && squareInt > 0 && floorInt > 0 {
			a := Ad{
				strings.TrimSpace(link),
				strings.TrimSpace(title),
				strings.TrimSpace(address),
				priceInt,
				squareInt,
				floorInt,
				updated,
			}
			items = append(items, a)
		}
	})

	return items, nil
}

func writeAd(a Ad, f *os.File) {
	_, err := f.WriteString(fmt.Sprintf("\"%s\",\"%d\",\"%d\",\"%d\",\"%s\",\"%s\",\"%s\"\n", a.title, a.square, a.price, a.floor, a.address, a.updated, a.link))
	if err != nil {
		log.Fatal(err)
	}
	err = f.Sync()
	if err != nil {
		log.Fatal(err)
	}
}

func PrepareParse(urls []string) {
	var wg sync.WaitGroup
	ch := make(chan Ad, 10)

	if len(urls) > 0 {
		url := urls[0]
		for i := 1; i < 21; i++ {
			wg.Add(1)
			go func(j int) {
				defer wg.Done()
				urlWithPage := fmt.Sprintf("%s&Page=%d", url, j)
				time.Sleep(2 * time.Second)
				items, err := ParseMyhomeGeUrl(urlWithPage)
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
				items, err := ParseSsGeUrl(urls[1])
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
		// wait for all channels ready to close
		wg.Wait()
		// close channel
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
