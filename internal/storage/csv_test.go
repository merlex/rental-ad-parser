package storage

import (
	"encoding/csv"
	"os"
	"testing"

	"github.com/merlex/rental-ad-parser/internal/model"
)

func TestWriteAdsToCSV(t *testing.T) {
	ads := []model.Ad{
		{Title: "T1", Square: 10, Price: 100, Floor: 2, Address: "A1", Updated: "U1", Link: "L1"},
		{Title: "T2", Square: 20, Price: 200, Floor: 3, Address: "A2", Updated: "U2", Link: "L2"},
	}
	f, err := os.CreateTemp("", "ads_test_*.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(f.Name())
	f.Close()

	err = WriteAdsToCSV(f.Name(), ads)
	if err != nil {
		t.Fatalf("WriteAdsToCSV failed: %v", err)
	}
	file, err := os.Open(f.Name())
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	r := csv.NewReader(file)
	records, err := r.ReadAll()
	if err != nil {
		t.Fatalf("csv read failed: %v", err)
	}
	if len(records) != 3 { // header + 2 ads
		t.Errorf("unexpected records count: %d", len(records))
	}
}
