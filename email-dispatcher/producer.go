package main

import (
	"encoding/csv"
	"os"
	// "fmt"
)

func loadRecipient(filePath string, ch chan Recipient) error {
	defer close(ch) // Ensure the channel is closed after loading recipients, this signals to the workers that there are no more recipients to process.
	
	f, err := os.Open(filePath)

	if err != nil {
		return err
	} 
	defer f.Close()

	r := csv.NewReader(f)
	records, err := r.ReadAll()
	if err != nil {
		return err
	}

	for _, record := range records[1:] { // Skip header row
		
		ch <- Recipient{
			Name: record[0],
			Email: record[1],
		}
	}
	return nil
}
