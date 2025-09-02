# Go Excel Cold Email Generator

A Go backend service using Fiber framework that receives Excel files from Google Sheets Apps Script and generates personalized cold emails using the Google Gemini AI API with concurrent processing.

## 🚀 Quick Start

1. **Clone and setup**:
```bash
git clone <repository-url>
cd go_excel_app
```

2. **Configure environment**:
```bash
cp .env.example .env
# Edit .env and add your GEMINI_API_KEY
```

3. **Run the application**:
```bash
./start.sh
```

Or manually:
```bash
make deps
make run
```

4. **Test the API**:
```bash
# In another terminal
make test
```

## 🔧 Requirements

- Go 1.21 or higher
- Google Gemini AI API key ([Get one here](https://makersuite.google.com/app/apikey))
- Port 8080 available (configurable)

## Configuration

- `MISTRAL_API_KEY`: Your Mistral AI API key (required)
- `PORT`: Server port (default: 8080)
- `WORKERS`: Number of concurrent workers for email generation (default: 10)
- `MAX_RETRIES`: Maximum retry attempts for failed API calls (default: 3)

## API Endpoints

### POST /upload-spreadsheet
Receives spreadsheet data from Google Apps Script and starts processing.

**Request Body:**
```json
{
  "name": "Spreadsheet Name",
  "sheets": [
    {
      "name": "Sheet1",
      "data": [
        ["First Name", "Last Name", "Title", "Company"],
        ["John", "Doe", "CEO", "Example Corp"]
      ]
    }
  ]
}
```

**Response:**
```json
{
  "message": "Spreadsheet received and processing started",
  "file_name": "Spreadsheet Name",
  "sheets": 1,
  "processing": true
}
```

### GET /files
Returns list of all processed files with their status.

**Response:**
```json
{
  "files": [
    {
      "original_name": "Spreadsheet Name",
      "processed_at": "2024-01-15T10:30:00Z",
      "file_path": "uploads/Spreadsheet_Name_20240115_103000.xlsx",
      "rows_count": 100,
      "status": "completed"
    }
  ],
  "count": 1
}
```

### GET /download/:filename
Downloads the processed Excel file with generated cold emails.

### GET /status/:filename
Returns the processing status of a specific file.

## How It Works

1. **Receive Data**: Google Apps Script sends spreadsheet data to `/upload-spreadsheet`
2. **Parse Structure**: The system analyzes the column structure of each sheet
3. **Concurrent Processing**: Creates worker goroutines to generate emails in parallel
4. **Email Generation**: Uses Mistral AI to generate personalized cold emails (120-160 words)
5. **Excel Creation**: Creates a new Excel file with the original data plus cold emails
6. **File Storage**: Saves the processed file for download

## Concurrency Architecture

The application uses a worker pool pattern:

- **Task Queue**: Channel that distributes email generation tasks
- **Worker Goroutines**: Process tasks concurrently using the configured number of workers
- **Result Collection**: Channels collect results and handle errors gracefully
- **Synchronization**: Wait groups ensure all tasks complete before file generation

## Email Generation

Each cold email is generated with:
- **Personalization**: Uses available column data (name, title, company, etc.)
- **Length Control**: Ensures emails are between 120-160 words
- **Professional Tone**: Business-appropriate language and structure
- **Call-to-Action**: Includes clear next steps
- **Retry Logic**: Handles API failures with exponential backoff

## Google Apps Script Integration

The included `code.gs` file provides functions to:
- Send spreadsheet data to the backend
- Check processing status
- Retrieve available files
- Provide a user-friendly sidebar interface

## Error Handling

- **API Failures**: Automatic retries with exponential backoff
- **Invalid Data**: Graceful handling of missing or malformed data
- **File Operations**: Proper error handling for file I/O operations
- **Timeout Protection**: Prevents hanging on long-running operations

## File Structure

```
go_excel_app/
├── main.go           # Main application file
├── go.mod           # Go module dependencies
├── .env             # Environment configuration
├── code.gs          # Google Apps Script code
├── sidebar.html     # Google Sheets sidebar interface
├── uploads/         # Generated Excel files storage
└── README.md        # This file
```

## Development

To contribute or modify:

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Test thoroughly
5. Submit a pull request

## License

This project is licensed under the MIT License.
