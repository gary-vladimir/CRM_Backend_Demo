# CRM Backend API

A simple Customer Relationship Management (CRM) backend API built with Go. This application provides a RESTful API for managing customer data with full CRUD operations.

## Key Features

- **RESTful API**: Complete CRUD operations for customer management
- **JSON Responses**: All API endpoints return JSON data
- **Web Interface**: Interactive HTML interface for testing API endpoints
- **Error Handling**: Proper HTTP status codes and error messages
- **Data Validation**: Input validation and error responses

## API Endpoints

| Method | Endpoint          | Description                        |
| ------ | ----------------- | ---------------------------------- |
| GET    | `/customers`      | Retrieve all customers             |
| GET    | `/customers/{id}` | Retrieve a specific customer by ID |
| POST   | `/customers`      | Create a new customer              |
| PUT    | `/customers/{id}` | Update an existing customer        |
| DELETE | `/customers/{id}` | Delete a customer                  |

## Customer Data Structure

```json
{
  "id": number,
  "name": string,
  "role": string,
  "email": string,
  "phone": string,
  "contacted": boolean
}
```

## Prerequisites

- Go 1.16 or higher
- Git

## Installation & Setup

1. **Clone the repository** (if not already done):

   ```bash
   git clone <repository-url>
   cd go-fundamentals/CRM_Backend
   ```

2. **Install dependencies**:

   ```bash
   go get github.com/gorilla/mux
   ```

3. **Run the application**:

   ```bash
   go run main.go
   ```

4. **Access the application**:
   - Web Interface: http://localhost:3000
   - API Base URL: http://localhost:3000

## Usage

### Web Interface

Visit `http://localhost:3000` to access the interactive web interface that allows you to:

- View all customers
- Get customer by ID
- Create new customers
- Update existing customers
- Delete customers

### API Testing

You can test the API endpoints using curl or any API client:

```bash
# Get all customers
curl http://localhost:3000/customers

# Get customer by ID
curl http://localhost:3000/customers/1

# Create a new customer
curl -X POST http://localhost:3000/customers \
  -H "Content-Type: application/json" \
  -d '{"name":"John Doe","role":"Manager","email":"john@example.com","phone":"123-456-7890","contacted":false}'

# Update a customer
curl -X PUT http://localhost:3000/customers/1 \
  -H "Content-Type: application/json" \
  -d '{"id":1,"name":"John Doe","role":"Senior Manager","email":"john@example.com","phone":"123-456-7890","contacted":true}'

# Delete a customer
curl -X DELETE http://localhost:3000/customers/1
```

## Project Structure

```
CRM_Backend/
├── main.go  # Main application file with API handlers
├── static/
│   └── index.html   # Web interface for testing API
└── README.md        # This file
```

## Dependencies

- `github.com/gorilla/mux`: HTTP router and URL matcher
- Standard Go packages: `encoding/json`, `net/http`, `strconv`

## Default Data

The application comes with three sample customers pre-loaded:

- John Doe (CEO)
- Jane Smith (CTO)
- Jim Beam (CFO)
