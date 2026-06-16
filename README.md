# AINYX Go User API

A RESTful User Management API built with Go, Fiber, PostgreSQL, and clean architecture principles.

## Features

* Create User API
* Get User By ID API
* Dynamic Age Calculation from DOB
* PostgreSQL Integration
* Repository Pattern
* Service Layer Architecture
* Request Validation
* Structured Logging using Uber Zap
* Professional Error Handling

## Tech Stack

* Go
* Fiber
* PostgreSQL
* pgx
* Validator v10
* Uber Zap

## Project Structure

```text
cmd/server
config
db
internal/
├── handler
├── logger
├── models
├── repository
├── routes
└── service
```

## API Endpoints

### Health Check

GET /

Response:

```json
"API is running..."
```

### Create User

POST /users

Request:

```json
{
  "name": "Shivam",
  "dob": "2002-05-10"
}
```

Response:

```json
{
  "id": 1,
  "name": "Shivam",
  "dob": "2002-05-10T00:00:00Z"
}
```

### Get User By ID

GET /users/{id}

Response:

```json
{
  "id": 1,
  "name": "Shivam",
  "dob": "2002-05-10",
  "age": 24
}
```

## Setup Instructions

### Clone Repository

```bash
git clone <repository-url>
cd ainyx-go-user-api
```

### Configure Environment

Copy:

```bash
.env.example
```

to:

```bash
.env
```

and update database credentials.

### Create Database

```sql
CREATE DATABASE userdb;
```

### Run Application

```bash
go mod tidy
go run cmd/server/main.go
```

Server starts at:

```text
http://localhost:3000
```

## Architecture

The project follows a layered architecture:

* Handler Layer → HTTP Request/Response
* Service Layer → Business Logic
* Repository Layer → Database Access

Benefits:

* Separation of Concerns
* Better Maintainability
* Easier Testing
* Scalable Structure

## Logging

Structured logging is implemented using Uber Zap.

Example:

```json
{
  "level": "info",
  "msg": "server starting",
  "port": "3000"
}
```

## Validation

Request validation is implemented using Validator v10.

Example:

```json
{
  "error": "name is required"
}
```

## Author

Shivam Prajapati