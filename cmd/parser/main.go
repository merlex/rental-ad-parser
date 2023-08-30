package main

import (
	"fmt"
	"log"

	"github.com/merlex/rental-ad-parser/internal/parser"
)

func main() {
	// Hello world, the web server
	/*helloHandler := func(w http.ResponseWriter, req *http.Request) {
		io.WriteString(w, "Hello, world!\n")
	}

	http.HandleFunc("/hello", helloHandler)
	log.Fatal(http.ListenAndServe(":8000", nil))*/
	log.Println("Starting requests")

	//html := parser.ScrapeUrl("https://m.avito.ru/api/9/items?key=af0deccbgcgidddjgnvljitntccdduijhdinfgjgfjir&lastStamp=1610905380&locationId=641780&categoryId=14&page=1&display=list&limit=1")
	//fmt.Printf("%s", html)

	urls := [2]string{
		"https://www.myhome.ge/ru/s/Сдается-в-аренду-квартира-Батуми?Keyword=Батуми&AdTypeID=3&PrTypeID=1&mapC=41.6509502,41.6360085&districts=776481390.776472116.776471185.777654897.776734274.776998491.776460995.776458944.776463102.776465448&cities=8742159&GID=8742159&FCurrencyID=1&FPriceTo=1000&BedRoomNums=2",
		"https://ss.ge/ru/%D0%BD%D0%B5%D0%B4%D0%B2%D0%B8%D0%B6%D0%B8%D0%BC%D0%BE%D1%81%D1%82%D1%8C/l/%D0%9A%D0%B2%D0%B0%D1%80%D1%82%D0%B8%D1%80%D0%B0/%D0%90%D1%80%D0%B5%D0%BD%D0%B4%D0%B0?MunicipalityId=96&CityIdList=96&PrcSource=2&CommercialRealEstateType=&PriceType=false&CurrencyId=2&PriceTo=1000&Context.Request.Query%5BQuery%5D=&BedroomsFrom=2&FloorsFrom=5&AdditionalInformation=Natural+gas&IsPetFriendly=true&",
	}
	parser.PrepareParse(urls[:])

	fmt.Println("End parsing")
}
