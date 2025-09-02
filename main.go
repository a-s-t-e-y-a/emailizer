package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/joho/godotenv"
	"github.com/xuri/excelize/v2"
)

// Structs for request/response handling
type SpreadsheetData struct {
	Name   string  `json:"name"`
	Sheets []Sheet `json:"sheets"`
}

type Sheet struct {
	Name string          `json:"name"`
	Data [][]interface{} `json:"data"`
}

type GeminiRequest struct {
	Contents []struct {
		Parts []struct {
			Text string `json:"text"`
		} `json:"parts"`
	} `json:"contents"`
	GenerationConfig struct {
		Temperature     float64 `json:"temperature"`
		MaxOutputTokens int     `json:"maxOutputTokens"`
	} `json:"generationConfig"`
}

type GeminiResponse struct {
	Candidates []struct {
		Content struct {
			Parts []struct {
				Text string `json:"text"`
			} `json:"parts"`
		} `json:"content"`
	} `json:"candidates"`
}

type EmailGenerationTask struct {
	RowIndex int
	RowData  map[string]string
	Result   chan EmailResult
}

type EmailResult struct {
	RowIndex int
	Email    string
	Error    error
}

type ProcessedFile struct {
	OriginalName string    `json:"original_name"`
	ProcessedAt  time.Time `json:"processed_at"`
	FilePath     string    `json:"file_path"`
	RowsCount    int       `json:"rows_count"`
	Status       string    `json:"status"`
	ProcessedData *ProcessedSpreadsheetData `json:"processed_data,omitempty"`
}

type ProcessedSpreadsheetData struct {
	Name   string           `json:"name"`
	Sheets []ProcessedSheet `json:"sheets"`
}

type ProcessedSheet struct {
	Name        string                `json:"name"`
	EmailsAdded []EmailGenerationResult `json:"emails_added"`
}

type EmailGenerationResult struct {
	RowIndex int    `json:"row_index"`
	Email    string `json:"email"`
	Success  bool   `json:"success"`
	Error    string `json:"error,omitempty"`
}

var (
	geminiAPIKey   string
	workers        int
	maxRetries     int
	processedFiles []ProcessedFile
	filesMutex     sync.RWMutex
)

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system environment variables")
	}

	geminiAPIKey = os.Getenv("GEMINI_API_KEY")
	if geminiAPIKey == "" {
		// Fallback to hardcoded key for testing
		geminiAPIKey = "AIzaSyBt2XFVe9JmbtPhkkqxGfuFxLkGKtGlaUU"
		log.Println("Using hardcoded Gemini API key")
	}

	workers, _ = strconv.Atoi(os.Getenv("WORKERS"))
	if workers == 0 {
		workers = 3  // Reduced from 10 to avoid rate limits
	}

	maxRetries, _ = strconv.Atoi(os.Getenv("MAX_RETRIES"))
	if maxRetries == 0 {
		maxRetries = 3
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// Create uploads directory
	if err := os.MkdirAll("uploads", 0755); err != nil {
		log.Fatal("Failed to create uploads directory:", err)
	}

	// Initialize Fiber app
	app := fiber.New(fiber.Config{
		BodyLimit:     50 * 1024 * 1024, // 50MB limit
		ReadTimeout:   time.Second * 30,
		WriteTimeout:  time.Second * 30,
		IdleTimeout:   time.Second * 30,
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			code := fiber.StatusInternalServerError
			if e, ok := err.(*fiber.Error); ok {
				code = e.Code
			}
			return c.Status(code).JSON(fiber.Map{
				"error":   err.Error(),
				"code":    code,
				"message": "An error occurred while processing your request",
			})
		},
	})

	// Middleware
	app.Use(logger.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowMethods: "GET,POST,HEAD,PUT,DELETE,PATCH,OPTIONS",
		AllowHeaders: "*",
	}))

	// Routes
	app.Get("/", handleHealth)
	app.Get("/health", handleHealth)
	app.Post("/upload-spreadsheet", handleSpreadsheetUpload)
	app.Get("/files", handleGetFiles)
	app.Get("/download/:filename", handleDownload)
	app.Get("/status/:filename", handleStatus)

	log.Printf("Server starting on port %s with %d workers", port, workers)
	log.Fatal(app.Listen(":" + port))
}

func handleHealth(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{
		"status":    "healthy",
		"timestamp": time.Now(),
		"version":   "1.0.0",
		"service":   "go-excel-cold-email-generator",
		"workers":   workers,
		"files_processed": func() int {
			filesMutex.RLock()
			defer filesMutex.RUnlock()
			return len(processedFiles)
		}(),
	})
}


func handleSpreadsheetUpload(c *fiber.Ctx) error {
	var data SpreadsheetData
	if err := c.BodyParser(&data); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error":   "Invalid JSON data",
			"details": err.Error(),
		})
	}

	// Validate input data
	if strings.TrimSpace(data.Name) == "" {
		return c.Status(400).JSON(fiber.Map{
			"error": "Spreadsheet name is required",
		})
	}

	if len(data.Sheets) == 0 {
		return c.Status(400).JSON(fiber.Map{
			"error": "No sheets found in the spreadsheet",
		})
	}

	// Validate sheets have data
	hasValidData := false
	for _, sheet := range data.Sheets {
		if len(sheet.Data) > 1 { // More than just headers
			hasValidData = true
			break
		}
	}

	if !hasValidData {
		return c.Status(400).JSON(fiber.Map{
			"error": "No data rows found in any sheet",
		})
	}

	log.Printf("Received spreadsheet '%s' with %d sheets for processing", data.Name, len(data.Sheets))

	// Process the spreadsheet synchronously to return results
	processedData, err := processSpreadsheetSync(data)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"error": "Failed to process spreadsheet",
			"details": err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"message":        "Spreadsheet processed successfully",
		"file_name":      data.Name,
		"sheets":         len(data.Sheets),
		"processed_data": processedData,
		"timestamp":      time.Now(),
		"success":        true,
	})
}

func processSpreadsheetSync(data SpreadsheetData) (*ProcessedSpreadsheetData, error) {
	log.Printf("Starting to process spreadsheet: %s with %d sheets", data.Name, len(data.Sheets))

	processedData := &ProcessedSpreadsheetData{
		Name:   data.Name,
		Sheets: make([]ProcessedSheet, 0),
	}

	for _, sheet := range data.Sheets {
		processedSheet := ProcessedSheet{
			Name:        sheet.Name,
			EmailsAdded: make([]EmailGenerationResult, 0),
		}

		if len(sheet.Data) == 0 {
			processedData.Sheets = append(processedData.Sheets, processedSheet)
			continue
		}

		// Get headers
		headers := make([]string, 0)
		if len(sheet.Data) > 0 {
			for _, cell := range sheet.Data[0] {
				if cell != nil {
					headers = append(headers, fmt.Sprintf("%v", cell))
				} else {
					headers = append(headers, "")
				}
			}
		}

		// Check if "Cold Email" column exists
		coldEmailColIndex := -1
		for i, header := range headers {
			if strings.ToLower(strings.TrimSpace(header)) == "cold email" {
				coldEmailColIndex = i
				break
			}
		}

		// Prepare tasks for email generation (limit to first 10 rows for testing)
		tasks := make([]EmailGenerationTask, 0)
		maxRowsToProcess := 10 // Limit to first 10 rows
		for rowIndex := 1; rowIndex < len(sheet.Data) && rowIndex <= maxRowsToProcess; rowIndex++ {
			row := sheet.Data[rowIndex]
			rowData := make(map[string]string)

			for colIndex, cell := range row {
				if colIndex < len(headers) && cell != nil {
					rowData[headers[colIndex]] = fmt.Sprintf("%v", cell)
				}
			}

			// Skip if row is empty or already has cold email
			if len(rowData) > 0 && (coldEmailColIndex == -1 || rowData["Cold Email"] == "") {
				tasks = append(tasks, EmailGenerationTask{
					RowIndex: rowIndex,
					RowData:  rowData,
					Result:   make(chan EmailResult, 1),
				})
			}
		}

		// Process emails with concurrency
		if len(tasks) > 0 {
			log.Printf("🧪 TEST MODE: Generating %d cold emails for sheet '%s' (first 10 rows only) using %d workers", len(tasks), sheet.Name, workers)
			processEmailsWithConcurrency(tasks)

			// Collect results
			for _, task := range tasks {
				select {
				case result := <-task.Result:
					emailResult := EmailGenerationResult{
						RowIndex: result.RowIndex,
						Success:  result.Error == nil,
					}
					
					if result.Error == nil {
						emailResult.Email = result.Email
						log.Printf("✅ Email generated for row %d (%d words)", result.RowIndex, len(strings.Fields(result.Email)))
					} else {
						emailResult.Error = result.Error.Error()
						log.Printf("❌ Error generating email for row %d: %v", result.RowIndex, result.Error)
					}
					
					processedSheet.EmailsAdded = append(processedSheet.EmailsAdded, emailResult)
				case <-time.After(5 * time.Minute):
					log.Printf("Timeout waiting for email generation result for row %d", task.RowIndex)
					processedSheet.EmailsAdded = append(processedSheet.EmailsAdded, EmailGenerationResult{
						RowIndex: task.RowIndex,
						Success:  false,
						Error:    "Timeout waiting for email generation",
					})
				}
			}
		}

		processedData.Sheets = append(processedData.Sheets, processedSheet)
	}

	log.Printf("Spreadsheet processing completed: %s", data.Name)
	return processedData, nil
}

// Keep the old async function for backward compatibility if needed
func processSpreadsheet(data SpreadsheetData) {
	log.Printf("Starting to process spreadsheet: %s with %d sheets", data.Name, len(data.Sheets))

	timestamp := time.Now().Format("20060102_150405")
	filename := fmt.Sprintf("%s_%s.xlsx", strings.ReplaceAll(data.Name, " ", "_"), timestamp)
	filePath := filepath.Join("uploads", filename)

	// Update processed files status
	processedFile := ProcessedFile{
		OriginalName: data.Name,
		ProcessedAt:  time.Now(),
		FilePath:     filePath,
		Status:       "processing",
	}

	filesMutex.Lock()
	processedFiles = append(processedFiles, processedFile)
	fileIndex := len(processedFiles) - 1
	filesMutex.Unlock()

	// Create Excel file
	f := excelize.NewFile()
	defer f.Close()

	totalRows := 0

	for sheetIndex, sheet := range data.Sheets {
		var sheetName string
		if sheetIndex == 0 {
			sheetName = "Sheet1"
			f.SetSheetName("Sheet1", sheet.Name)
		} else {
			sheetName = sheet.Name
			f.NewSheet(sheetName)
		}

		if len(sheet.Data) == 0 {
			continue
		}

		// Get headers
		headers := make([]string, 0)
		if len(sheet.Data) > 0 {
			for _, cell := range sheet.Data[0] {
				if cell != nil {
					headers = append(headers, fmt.Sprintf("%v", cell))
				} else {
					headers = append(headers, "")
				}
			}
		}

		// Add "Cold Email" column if it doesn't exist
		coldEmailColIndex := -1
		for i, header := range headers {
			if strings.ToLower(strings.TrimSpace(header)) == "cold email" {
				coldEmailColIndex = i
				break
			}
		}

		if coldEmailColIndex == -1 {
			headers = append(headers, "Cold Email")
			coldEmailColIndex = len(headers) - 1
		}

		// Write headers
		for colIndex, header := range headers {
			cellName, _ := excelize.CoordinatesToCellName(colIndex+1, 1)
			f.SetCellValue(sheetName, cellName, header)
		}

		// Prepare tasks for email generation (limit to first 10 rows for testing)
		tasks := make([]EmailGenerationTask, 0)
		maxRowsToProcess := 10 // Limit to first 10 rows
		for rowIndex := 1; rowIndex < len(sheet.Data) && rowIndex <= maxRowsToProcess; rowIndex++ {
			row := sheet.Data[rowIndex]
			rowData := make(map[string]string)

			for colIndex, cell := range row {
				if colIndex < len(headers) && cell != nil {
					rowData[headers[colIndex]] = fmt.Sprintf("%v", cell)
				}
			}

			// Skip if row is empty or already has cold email
			if len(rowData) > 0 && rowData["Cold Email"] == "" {
				tasks = append(tasks, EmailGenerationTask{
					RowIndex: rowIndex,
					RowData:  rowData,
					Result:   make(chan EmailResult, 1),
				})
			}
		}

		totalRows += len(sheet.Data) - 1 // Exclude header row

		// Process emails with concurrency
		if len(tasks) > 0 {
			log.Printf("🧪 TEST MODE: Generating %d cold emails for sheet '%s' (first 10 rows only) using %d workers", len(tasks), sheet.Name, workers)
			processEmailsWithConcurrency(tasks)

			// Collect results and write to Excel
			for _, task := range tasks {
				select {
				case result := <-task.Result:
					if result.Error == nil {
						// Write original row data
						row := sheet.Data[result.RowIndex]
						for colIndex, cell := range row {
							if colIndex < len(headers)-1 { // Exclude cold email column
								cellName, _ := excelize.CoordinatesToCellName(colIndex+1, result.RowIndex+1)
								f.SetCellValue(sheetName, cellName, cell)
							}
						}

						// Write cold email
						cellName, _ := excelize.CoordinatesToCellName(coldEmailColIndex+1, result.RowIndex+1)
						f.SetCellValue(sheetName, cellName, result.Email)
					} else {
						log.Printf("Error generating email for row %d: %v", result.RowIndex, result.Error)
						// Write original row data even if email generation failed
						row := sheet.Data[result.RowIndex]
						for colIndex, cell := range row {
							if colIndex < len(headers)-1 {
								cellName, _ := excelize.CoordinatesToCellName(colIndex+1, result.RowIndex+1)
								f.SetCellValue(sheetName, cellName, cell)
							}
						}
						// Write error message in cold email column
						cellName, _ := excelize.CoordinatesToCellName(coldEmailColIndex+1, result.RowIndex+1)
						f.SetCellValue(sheetName, cellName, "Error generating email")
					}
				case <-time.After(5 * time.Minute):
					log.Printf("Timeout waiting for email generation result for row %d", task.RowIndex)
				}
			}
		} else {
			// No new emails to generate, just copy existing data (first 10 rows)
			maxRowsToProcess := 10
			for rowIndex, row := range sheet.Data[1:] {
				if rowIndex+1 > maxRowsToProcess {
					break
				}
				for colIndex, cell := range row {
					if colIndex < len(headers) {
						cellName, _ := excelize.CoordinatesToCellName(colIndex+1, rowIndex+2)
						f.SetCellValue(sheetName, cellName, cell)
					}
				}
			}
		}
	}

	// Save the file
	if err := f.SaveAs(filePath); err != nil {
		log.Printf("Error saving file: %v", err)
		filesMutex.Lock()
		processedFiles[fileIndex].Status = "error"
		filesMutex.Unlock()
		return
	}

	// Update file status
	filesMutex.Lock()
	processedFiles[fileIndex].Status = "completed"
	processedFiles[fileIndex].RowsCount = totalRows
	filesMutex.Unlock()

	log.Printf("Spreadsheet processing completed: %s", filename)
}

func processEmailsWithConcurrency(tasks []EmailGenerationTask) {
	taskQueue := make(chan EmailGenerationTask, len(tasks))
	var wg sync.WaitGroup

	// Start workers
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			for task := range taskQueue {
				log.Printf("Worker %d processing row %d", workerID, task.RowIndex)
				email, err := generateColdEmail(task.RowData)
				task.Result <- EmailResult{
					RowIndex: task.RowIndex,
					Email:    email,
					Error:    err,
				}
			}
		}(i)
	}

	// Send tasks to workers
	for _, task := range tasks {
		taskQueue <- task
	}
	close(taskQueue)

	// Wait for all workers to finish
	wg.Wait()
}

func generateColdEmail(rowData map[string]string) (string, error) {
	// Create a descriptive prompt for the cold email
	prompt := createEmailPrompt(rowData)

	request := GeminiRequest{
		Contents: []struct {
			Parts []struct {
				Text string `json:"text"`
			} `json:"parts"`
		}{
			{
				Parts: []struct {
					Text string `json:"text"`
				}{
					{Text: prompt},
				},
			},
		},
		GenerationConfig: struct {
			Temperature     float64 `json:"temperature"`
			MaxOutputTokens int     `json:"maxOutputTokens"`
		}{
			Temperature:     0.8,
			MaxOutputTokens: 250,
		},
	}

	for attempt := 0; attempt < maxRetries; attempt++ {
		email, err := callGeminiAPI(request)
		if err == nil && email != "" {
			// Return the email without word count validation
			log.Printf("✅ Email generated successfully (%d words)", len(strings.Fields(email)))
			return email, nil
		} 
		
		if err != nil {
			log.Printf("Attempt %d failed: %v", attempt+1, err)
		} else {
			log.Printf("Attempt %d failed: empty response", attempt+1)
		}

		if attempt < maxRetries-1 {
			// Exponential backoff with jitter for rate limits
			backoffTime := time.Duration(attempt+1) * time.Second
			if err != nil && (strings.Contains(err.Error(), "quota") || strings.Contains(err.Error(), "429")) {
				backoffTime = time.Duration(5*(attempt+1)) * time.Second // Longer wait for rate limits
			}
			log.Printf("Retrying in %v...", backoffTime)
			time.Sleep(backoffTime)
		}
	}

	return "", fmt.Errorf("failed to generate email after %d attempts", maxRetries)
}

func createEmailPrompt(rowData map[string]string) string {
	var person strings.Builder
	person.WriteString("Generate a professional cold outreach email for the following person:\n\n")

	// Extract key information in a structured way
	name := ""
	title := ""
	company := ""
	industry := ""
	
	for key, value := range rowData {
		cleanKey := strings.ToLower(strings.TrimSpace(key))
		if value != "" && cleanKey != "cold email" {
			person.WriteString(fmt.Sprintf("%s: %s\n", key, value))
			
			// Extract key fields for personalization
			switch {
			case strings.Contains(cleanKey, "first") || strings.Contains(cleanKey, "name"):
				if name == "" {
					name = value
				}
			case strings.Contains(cleanKey, "title") || strings.Contains(cleanKey, "position"):
				title = value
			case strings.Contains(cleanKey, "company") || strings.Contains(cleanKey, "organization"):
				company = value
			case strings.Contains(cleanKey, "industry"):
				industry = value
			}
		}
	}

	person.WriteString(fmt.Sprintf(`
Requirements for the cold email:
- Address the person by name (%s) if available
- Reference their role (%s) and company (%s) if available
- Reference their industry (%s) if relevant
- Write in a professional but warm and conversational tone
- Include specific value proposition relevant to their role/industry
- Add 2-3 sentences about mutual benefits or opportunities
- Include a clear call-to-action (meeting, call, or discussion)
- Add a brief closing with next steps
- No placeholder text like [Your Name] or [Company]
- Make it personalized and ready to send
- Structure: warm greeting, brief introduction, detailed value proposition, specific benefits, clear call-to-action, professional closing
- Write a comprehensive but concise email

Write ONLY the complete email body:`, name, title, company, industry))

	return person.String()
}

func callGeminiAPI(request GeminiRequest) (string, error) {
	jsonData, err := json.Marshal(request)
	if err != nil {
		return "", fmt.Errorf("error marshaling request: %v", err)
	}

	// Gemini API endpoint
	url := fmt.Sprintf("https://generativelanguage.googleapis.com/v1beta/models/gemini-1.5-flash-latest:generateContent?key=%s", geminiAPIKey)

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return "", fmt.Errorf("error creating request: %v", err)
	}

	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("error making request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("API request failed with status %d: %s", resp.StatusCode, string(body))
	}

	var geminiResp GeminiResponse
	if err := json.NewDecoder(resp.Body).Decode(&geminiResp); err != nil {
		return "", fmt.Errorf("error decoding response: %v", err)
	}

	// Better validation to prevent nil pointer dereference
	if len(geminiResp.Candidates) == 0 {
		return "", fmt.Errorf("no candidates in Gemini response")
	}
	
	if len(geminiResp.Candidates[0].Content.Parts) == 0 {
		return "", fmt.Errorf("no parts in Gemini response content")
	}

	text := geminiResp.Candidates[0].Content.Parts[0].Text
	if text == "" {
		return "", fmt.Errorf("empty text in Gemini response")
	}

	return strings.TrimSpace(text), nil
}

func handleGetFiles(c *fiber.Ctx) error {
	filesMutex.RLock()
	defer filesMutex.RUnlock()

	return c.JSON(fiber.Map{
		"files": processedFiles,
		"count": len(processedFiles),
	})
}

func handleDownload(c *fiber.Ctx) error {
	filename := c.Params("filename")
	filePath := filepath.Join("uploads", filename)

	// Check if file exists
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return c.Status(404).JSON(fiber.Map{
			"error": "File not found",
		})
	}

	return c.Download(filePath)
}

func handleStatus(c *fiber.Ctx) error {
	filename := c.Params("filename")

	filesMutex.RLock()
	defer filesMutex.RUnlock()

	for _, file := range processedFiles {
		if strings.Contains(file.FilePath, filename) {
			return c.JSON(file)
		}
	}

	return c.Status(404).JSON(fiber.Map{
		"error": "File not found",
	})
}
