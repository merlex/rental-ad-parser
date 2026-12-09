package storage

import (
	"encoding/csv"
	"os"
	"strconv"

	"github.com/merlex/rental-ad-parser/internal/model"
)

// WriteAdsToCSV writes a slice of ads to a CSV file.
//
// Parameters:
//   - filename: The name of the CSV file to create.
//   - ads: A slice of model.Ad to write to the file.
//
// Returns:
//   - An error if the file cannot be created or written to.
func WriteAdsToCSV(filename string, ads []model.Ad) error {
	f, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer f.Close()
	w := csv.NewWriter(f)
	defer w.Flush()

	head := []string{"Title", "Square", "Price", "Floor", "Address", "Updated", "Link"}
	if err := w.Write(head); err != nil {
		return err
	}
	for _, a := range ads {
		record := []string{
			a.Title,
			strconv.Itoa(a.Square),
			strconv.Itoa(a.Price),
			strconv.Itoa(a.Floor),
			a.Address,
			a.Updated,
			a.Link,
		}
		if err := w.Write(record); err != nil {
			return err
		}
	}
	return nil
}
