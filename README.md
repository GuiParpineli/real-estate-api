# Real Estate API

A RESTful API for managing real estate-related data, built with Go and the Gin framework.

## Description

Real Estate API is a comprehensive solution for managing real estate-related data, including properties, addresses, real estate proposals, agencies, and customer information. The API provides endpoints for creating, reading, updating, and deleting various real estate-related entities.

## Features

- User authentication with JWT
- Property management
- Address management
- Real Estate proposal management
- Agency management
- Person/customer management
- Text data management
- Home image management
- Swagger API documentation

## Technologies

- Go 1.25.5
- Gin Web Framework
- GORM (ORM for Go)
- MySQL 8.0
- Docker & Docker Compose
- Swagger for API documentation

## Prerequisites

- Docker and Docker Compose
- Go 1.24 (for local development)
- MySQL 8.0 (if running without Docker)

## Installation and Setup

### Using Docker (Recommended)

1. Clone the repository:
   ```bash
   git clone https://github.com/guiparpineli/real-estate-api.git
   cd real-estate-api
   ```

2. Create a `.env` file in the project root with the following variables:
   ```
   DB_DRIVER=mysql
   DB_HOST=mysql
   DB_USER=your_mysql_user
   DB_PASSWORD=your_mysql_password
   DB_NAME=real-estate_db
   DB_PORT=3306
   
   MYSQL_ROOT_PASSWORD=your_mysql_root_password
   MYSQL_DATABASE=real-estate_db
   MYSQL_USER=your_mysql_user
   MYSQL_PASSWORD=your_mysql_password
   ```

3. Build and start the containers:
   ```bash
   docker-compose up -d
   ```

4. The API will be available at `http://localhost:8080`

### Local Development

1. Clone the repository:
   ```bash
   git clone https://github.com/guiparpineli/real-estate-api.git
   cd real-estate-api
   ```

2. Install dependencies:
   ```bash
   go mod download
   ```

3. Set up MySQL database and create a `.env` file with your database configuration.

4. Generate Swagger documentation:
   ```bash
   go install github.com/swaggo/swag/cmd/swag@latest
   swag init -g cmd/app/main.go
   ```

5. Run the application:
   ```bash
   go run cmd/app/main.go
   ```

## API Documentation

The API documentation is available via Swagger UI at:
```
http://localhost:8080/api/v1/public/swagger/index.html
```

## API Endpoints

### Authentication
- `POST /api/v1/public/login/` - User login
- `POST /api/v1/public/register/` - User registration
- `GET /api/v1/user/me/` - Get current user information (protected)
- `POST /api/v1/changePassword/` - Change user password (protected)
- `GET /api/v1/verifyToken/` - Verify JWT token (protected)

### Properties
- `GET /api/v1/public/properties/` - Get all properties
- `GET /api/v1/public/property/:id` - Get property by ID
- `POST /api/v1/public/property/` - Create a new property
- `PUT /api/v1/public/property/` - Update a property

### Addresses
- `GET /api/v1/public/addresses/` - Get all addresses
- `GET /api/v1/public/address/:name` - Get address by name
- `POST /api/v1/public/address/` - Create a new address
- `PUT /api/v1/public/address/` - Update an address

### Proposals
- `GET /api/v1/proposals/` - Get all proposals (protected)
- `GET /api/v1/public/proposal/:id` - Get proposal by ID
- `POST /api/v1/public/proposal/` - Create a new proposal
- `PUT /api/v1/public/proposal/` - Update a proposal

### Agencies
- `GET /api/v1/public/agencies/` - Get all agencies
- `GET /api/v1/public/agency/:id` - Get agency by ID
- `POST /api/v1/public/agency/` - Create a new agency
- `PUT /api/v1/public/agency/` - Update an agency
- `DELETE /api/v1/public/agency/:id` - Delete an agency

### Text Data
- `GET /api/v1/public/textdatas/` - Get all text data
- `GET /api/v1/public/textdata/:id` - Get text data by ID
- `POST /api/v1/public/textdata/` - Create new text data
- `PUT /api/v1/public/textdata/` - Update text data

### Persons
- `GET /api/v1/public/persons/` - Get all persons
- `GET /api/v1/public/person/:id` - Get person by ID
- `POST /api/v1/public/person/` - Create a new person
- `PUT /api/v1/public/person/` - Update a person

### Home Images
- `GET /api/v1/public/homeimage/` - Get home image
- `POST /api/v1/public/homeimage/` - Save home image
- `PUT /api/v1/public/homeimage/` - Update home image

## Project Structure

```
real-estate-api/
├── cmd/
│   └── app/
│       └── main.go           # Application entry point
├── docs/                     # Swagger documentation
├── internal/
│   ├── data/
│   │   └── db_config.go      # Database configuration
│   ├── handler/
│   │   ├── middlewares/      # Authentication middleware
│   │   └── routes.go         # API routes definition
│   ├── model/                # Data models
│   ├── repository/           # Data access layer
│   └── service/              # Business logic
│       └── utils/            # Utility functions
├── .env                      # Environment variables
├── Dockerfile                # Docker configuration
├── docker-compose.yml        # Docker Compose configuration
├── go.mod                    # Go module definition
├── go.sum                    # Go module checksums
└── property_insertion_script.sql # Initial database script
```

## Database Setup

The application uses MySQL 8.0 as its database. When running with Docker Compose, the database is automatically set up with the environment variables specified in the `.env` file.

The application uses GORM for database migrations, which automatically creates the necessary tables based on the model definitions.

## License

[MIT License](LICENSE)
