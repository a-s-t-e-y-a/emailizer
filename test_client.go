package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

func main() {
	// Test data that simulates Google Sheets data
	testData := SpreadsheetData{
		Name: "Test Spreadsheet",
		Sheets: []Sheet{
			{
				Name: "Contacts",
				Data: [][]interface{}{
					// Headers
					{"First Name", "Last Name", "Title", "Company", "Industry", "LinkedIn"},
					// Sample rows
					{"John", "Doe", "CEO", "TechCorp Inc", "Technology", "linkedin.com/in/johndoe"},
					{"Jane", "Smith", "Marketing Director", "Growth Ltd", "Marketing", "linkedin.com/in/janesmith"},
					{"Bob", "Johnson", "CTO", "StartupXYZ", "Software", "linkedin.com/in/bobjohnson"},
				},
			},
		},
	}

	// Convert to JSON
	jsonData, err := json.Marshal(testData)
	if err != nil {
		fmt.Printf("Error marshaling test data: %v\n", err)
		return
	}

	// Send to backend
	resp, err := http.Post("http://localhost:8080/upload-spreadsheet", "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		fmt.Printf("Error sending request: %v\n", err)
		return
	}
	defer resp.Body.Close()

	fmt.Printf("Response Status: %s\n", resp.Status)

	var response map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		fmt.Printf("Error decoding response: %v\n", err)
		return
	}

	fmt.Printf("Response: %+v\n", response)

	// Wait a bit and check files
	time.Sleep(5 * time.Second)

	filesResp, err := http.Get("http://localhost:8080/files")
	if err != nil {
		fmt.Printf("Error getting files: %v\n", err)
		return
	}
	defer filesResp.Body.Close()

	var filesResponse map[string]interface{}
	if err := json.NewDecoder(filesResp.Body).Decode(&filesResponse); err != nil {
		fmt.Printf("Error decoding files response: %v\n", err)
		return
	}

	fmt.Printf("Files Response: %+v\n", filesResponse)
}
