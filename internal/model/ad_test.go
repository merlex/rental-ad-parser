package model

import (
	"fmt"
	"testing"
)

func TestAdFields(t *testing.T) {
	ad := Ad{
		Link:    "http://example.com",
		Title:   "Test Title",
		Address: "Test Address",
		Price:   1000,
		Square:  50,
		Floor:   3,
		Updated: "2024-06-01",
	}
	if ad.Link != "http://example.com" || ad.Title != "Test Title" || ad.Price != 1000 {
		t.Errorf("Ad fields not set correctly: %+v", ad)
	}
}

func TestAdStringFormat(t *testing.T) {
	ad := Ad{
		Link:    "http://example.com",
		Title:   "Test Title",
		Address: "Test Address",
		Price:   1000,
		Square:  50,
		Floor:   3,
		Updated: "2024-06-01",
	}
	s := fmt.Sprintf("%s,%d,%d,%d,%s,%s,%s", ad.Title, ad.Square, ad.Price, ad.Floor, ad.Address, ad.Updated, ad.Link)
	if s == "" {
		t.Error("String format failed")
	}
}
