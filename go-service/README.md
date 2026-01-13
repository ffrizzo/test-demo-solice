# Go PDF Report Generation Microservice

A standalone Go microservice that generates PDF reports for students by consuming the Node.js backend API.

## Overview

This microservice provides a REST API endpoint to generate and download PDF reports for students. It fetches student data from the existing Node.js backend API and generates a professional PDF report.

## Features

- **GET `/api/v1/students/:id/report`** - Generates and downloads a PDF report for a specific student
- Fetches student data from the Node.js backend API (no direct database access)
- Professional PDF report generation with formatted student information
- Health check endpoint for service monitoring

## Requirements

- Go 1.21 or higher
- Node.js backend running on `http://localhost:5007` (or configured via environment variable)
- PostgreSQL database and Node.js backend must be running

## Installation

1. Navigate to the go-service directory:
```bash
cd go-service
```

2. Install dependencies:
```bash
go mod download
```

## Configuration

The service can be configured using environment variables:

- `PORT` - Port for the Go service to run on (default: `8080`)
- `BACKEND_API_URL` - URL of the Node.js backend API (default: `http://localhost:5007`)
- `JWT_ACCESS_TOKEN` - JWT access token for authenticating with the backend API (required)

Create a `.env` file or export environment variables:

```bash
export PORT=8080
export BACKEND_API_URL=http://localhost:5007
export JWT_ACCESS_TOKEN=your_jwt_access_token_here
```

**Note**: The `JWT_ACCESS_TOKEN` should be a valid JWT access token from the backend's authentication system. This token is used in the `Authorization: Bearer <token>` header when making requests to the backend API.

## Running the Service

1. Ensure the Node.js backend is running and accessible
2. Start the Go service:

```bash
go run main.go
```

Or build and run:

```bash
go build -o go-service
./go-service
```

The service will start on the configured port (default: 8080).

## API Endpoints

### Generate Student Report

**GET** `/api/v1/students/:id/report`

Generates a PDF report for the specified student and returns it as a downloadable file.

**Parameters:**
- `id` (path parameter) - The student ID

**Response:**
- Content-Type: `application/pdf`
- File download: `student-report-{id}.pdf`

**Example:**
```bash
curl -O http://localhost:8080/api/v1/students/1/report
```

### Health Check

**GET** `/health`

Returns the health status of the service.

**Response:**
```json
{
  "status": "ok",
  "service": "go-pdf-report-service"
}
```

## PDF Report Contents

The generated PDF report includes:

1. **Student Information**
   - Student ID
   - Name
   - Email
   - Phone
   - Gender
   - Date of Birth
   - System Access Status

2. **Academic Information**
   - Class
   - Section
   - Roll Number
   - Admission Date
   - Class Teacher

3. **Parent/Guardian Information**
   - Father's Name and Phone
   - Mother's Name and Phone
   - Guardian's Name, Phone, and Relation

4. **Address Information**
   - Current Address
   - Permanent Address

## Architecture

```
go-service/
├── main.go                 # Application entry point
├── go.mod                  # Go module dependencies
├── config/
│   └── config.go          # Configuration management
└── internal/
    ├── models/
    │   └── student.go     # Student data models
    ├── client/
    │   └── api.go         # HTTP client for Node.js API
    ├── handlers/
    │   └── report.go      # HTTP handlers
    └── pdf/
        └── generator.go   # PDF generation logic
```

## Error Handling

The service handles various error scenarios:

- Invalid student ID (400 Bad Request)
- Student not found (500 with error details)
- Backend API unavailable (500 with error details)
- PDF generation failures (500 with error details)

## Development

### Project Structure

- **models/** - Data structures matching the Node.js API response
- **client/** - HTTP client for consuming the Node.js backend API
- **handlers/** - HTTP request handlers
- **pdf/** - PDF generation logic using gofpdf library
- **config/** - Configuration and environment variable management

### Dependencies

- `github.com/gin-gonic/gin` - HTTP web framework
- `github.com/jung-kurt/gofpdf` - PDF generation library

## Notes

- The service does NOT connect directly to the database
- All student data is fetched from the Node.js backend API endpoint: `/api/v1/students/:id`
- The service should be run alongside the Node.js backend for full functionality
- Authentication to the Node.js API is currently not implemented - add authentication headers if the backend requires them
