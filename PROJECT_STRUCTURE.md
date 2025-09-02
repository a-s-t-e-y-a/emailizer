# Go Excel Cold Email Generator - Project Structure

## 📁 Project Files

```
go_excel_app/
│
├── 🔧 Configuration Files
│   ├── go.mod                 # Go module dependencies
│   ├── go.sum                 # Dependency checksums
│   ├── .env                   # Environment variables (create from .env.example)
│   ├── .env.example           # Environment template
│   └── Makefile               # Build and development commands
│
├── 🚀 Application Files
│   ├── main.go                # Main Go application with Fiber server
│   ├── test_client.go         # Test client for API testing
│   └── start.sh               # Startup script with validation
│
├── 🌐 Google Apps Script
│   ├── code.gs                # Google Sheets Apps Script integration
│   └── sidebar.html           # Google Sheets sidebar interface
│
├── 🐳 Deployment
│   ├── Dockerfile             # Docker container configuration
│   └── docker-compose.yml     # Docker Compose setup
│
├── 📚 Documentation
│   ├── README.md              # Main documentation
│   └── PROJECT_STRUCTURE.md   # This file
│
└── 📂 Runtime Directories
    └── uploads/               # Generated Excel files (created at runtime)
```

## 🔑 Key Components

### Backend Server (`main.go`)
- **Framework**: Go Fiber web framework
- **Concurrency**: Worker pool pattern with configurable workers
- **API**: RESTful endpoints for file processing
- **Email Generation**: Mistral AI integration
- **File Processing**: Excel creation with dynamic columns

### Google Apps Script Integration
- **`code.gs`**: Core functions for Google Sheets integration
- **`sidebar.html`**: User interface for Google Sheets

### Configuration
- **`.env`**: Runtime environment variables
- **`go.mod`**: Go module and dependency management
- **`Makefile`**: Development and build commands

## 🚦 API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/` | Health check |
| GET | `/health` | Detailed health status |
| POST | `/upload-spreadsheet` | Upload and process spreadsheet |
| GET | `/files` | List processed files |
| GET | `/download/:filename` | Download processed file |
| GET | `/status/:filename` | Check processing status |

## 🔄 Processing Flow

1. **Data Ingestion**: Google Sheets → Apps Script → Backend API
2. **Validation**: Check data structure and requirements
3. **Task Distribution**: Create worker pool for concurrent processing
4. **Email Generation**: Mistral AI generates personalized cold emails
5. **Excel Creation**: New Excel file with original data + cold emails
6. **File Storage**: Save processed file for download

## 🛠️ Development Commands

```bash
# Install dependencies
make deps

# Run development server
make run

# Build application
make build

# Test with sample data
make test

# Clean artifacts
make clean

# Start with validation
./start.sh
```

## 🐳 Docker Deployment

```bash
# Build and run with Docker Compose
docker-compose up --build

# Run in background
docker-compose up -d

# View logs
docker-compose logs -f

# Stop services
docker-compose down
```

## 📋 Environment Variables

| Variable | Description | Default | Required |
|----------|-------------|---------|----------|
| `MISTRAL_API_KEY` | Mistral AI API key | - | ✅ Yes |
| `PORT` | Server port | 8080 | ❌ No |
| `WORKERS` | Concurrent workers | 10 | ❌ No |
| `MAX_RETRIES` | API retry attempts | 3 | ❌ No |
| `DEBUG` | Enable debug logging | false | ❌ No |

## 🔒 Security Considerations

- API key stored in environment variables
- CORS configured for cross-origin requests
- Input validation for all endpoints
- File size limits (50MB)
- Timeout protection for long-running operations

## 📊 Performance Features

- **Concurrent Processing**: Multiple workers process emails simultaneously
- **Async Operations**: Non-blocking file processing
- **Retry Logic**: Automatic retry for failed API calls
- **Memory Management**: Efficient Excel file handling
- **Connection Pooling**: HTTP client reuse for API calls

## 🧪 Testing

The project includes:
- Test client (`test_client.go`) for API testing
- Sample data generation
- Health check endpoints
- Status monitoring

## 📈 Monitoring

- Health check endpoint with system status
- Processing status tracking
- File operation logging
- Error reporting and handling

## 🔄 Maintenance

- Log rotation (consider implementing)
- Periodic cleanup of old files
- API key rotation support
- Performance monitoring
- Error alerting (consider implementing)
