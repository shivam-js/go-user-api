# Go User API

A RESTful User Management API built with **Go**, **Fiber**, **PostgreSQL**, and **Clean Architecture** principles.

The project demonstrates backend engineering best practices including:

* Layered Architecture
* Repository Pattern
* Service Layer
* Dependency Injection
* Request Validation
* Structured Logging (Uber Zap)
* PostgreSQL Integration
* Dynamic Age Calculation
* Professional Error Handling

---

# Features

✅ Health Check API

✅ Create User API

✅ Get User By ID API

✅ Dynamic Age Calculation from DOB

✅ PostgreSQL Database Integration

✅ Request Validation using Validator v10

✅ Structured Logging using Uber Zap

✅ Professional Error Handling

---

# Tech Stack

| Technology    | Purpose              |
| ------------- | -------------------- |
| Go            | Programming Language |
| Fiber         | Web Framework        |
| PostgreSQL    | Database             |
| pgx           | PostgreSQL Driver    |
| Validator v10 | Request Validation   |
| Uber Zap      | Structured Logging   |

---

# Project Structure

```text
go-user-api/
│
├── cmd/
│   └── server/
│       └── main.go
│
├── config/
│   └── config.go
│
├── db/
│   ├── db.go
│   └── migrations/
│
├── internal/
│   ├── handler/
│   ├── logger/
│   ├── models/
│   ├── repository/
│   ├── routes/
│   └── service/
│
├── .env.example
├── .gitignore
├── go.mod
├── go.sum
└── README.md
```

---

# Architecture

```text
Client
  │
  ▼
Fiber Router
  │
  ▼
Handler Layer
  │
  ▼
Service Layer
  │
  ▼
Repository Layer
  │
  ▼
PostgreSQL
```

## Layer Responsibilities

### Handler Layer

Responsible for:

* Parsing requests
* Validating input
* Returning HTTP responses

### Service Layer

Responsible for:

* Business logic
* Dynamic age calculation
* Coordinating repositories

### Repository Layer

Responsible for:

* Database operations
* PostgreSQL queries
* Data persistence

---

# Database Schema

```sql
CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    name TEXT NOT NULL,
    dob DATE NOT NULL
);
```

---

# API Endpoints

## Health Check

### Request

```http
GET /
```

### Response

```text
API is running...
```

---

## Create User

### Request

```http
POST /users
```

### Request Body

```json
{
  "name": "Shivam",
  "dob": "2002-05-10"
}
```

### Success Response

```json
{
  "id": 1,
  "name": "Shivam",
  "dob": "2002-05-10T00:00:00Z"
}
```

### Validation Error Response

```json
{
  "error": "name is required"
}
```

---

## Get User By ID

### Request

```http
GET /users/1
```

### Success Response

```json
{
  "id": 1,
  "name": "Shivam",
  "dob": "2002-05-10",
  "age": 24
}
```

### User Not Found

```json
{
  "error": "user not found"
}
```

---

# Dynamic Age Calculation

Age is calculated dynamically from the user's date of birth instead of being stored in the database.

### Why?

Storing age directly can lead to stale data because age changes every year.

By storing only the date of birth and calculating age at runtime, the application always returns the correct age.

---

# Validation

Request validation is implemented using **Validator v10**.

Example validation rules:

```go
type CreateUserRequest struct {
    Name string `json:"name" validate:"required,min=2,max=100"`
    DOB  string `json:"dob" validate:"required"`
}
```

Example validation response:

```json
{
  "error": "name must be at least 2 characters"
}
```

---

# Logging

Structured logging is implemented using **Uber Zap**.

Example:

```json
{
  "level": "info",
  "msg": "server starting",
  "port": "3000"
}
```

Benefits:

* Structured logs
* Production-ready
* Machine-readable
* Easy debugging and monitoring

---

# Error Handling

The API distinguishes between:

### Invalid Request

```http
400 Bad Request
```

### Resource Not Found

```http
404 Not Found
```

### Internal Server Error

```http
500 Internal Server Error
```

Example:

```json
{
  "error": "user not found"
}
```

---

# Environment Variables

Create a `.env` file:

```env
PORT=3000

DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=your_password
DB_NAME=userdb
DB_SSLMODE=disable
```

---

# Setup Instructions

## Clone Repository

```bash
git clone https://github.com/shivam-js/go-user-api.git

cd go-user-api
```

---

## Install Dependencies

```bash
go mod tidy
```

---

## Create PostgreSQL Database

```sql
CREATE DATABASE userdb;
```

---

## Run Application

```bash
go run cmd/server/main.go
```

Server starts on:

```text
http://localhost:3000
```

---

# Design Decisions

### Why Repository Pattern?

Separates database access logic from business logic, making the codebase more maintainable and testable.

### Why Service Layer?

Encapsulates business rules and keeps handlers focused on HTTP concerns.

### Why Dynamic Age Calculation?

Ensures age is always accurate without requiring database updates.

### Why Uber Zap?

Provides high-performance structured logging suitable for production systems.

### Why PostgreSQL?

Reliable relational database with strong consistency and excellent Go ecosystem support.

---

# Future Improvements

* Update User API
* Delete User API
* Pagination
* Unit Tests
* Docker Support
* CI/CD Pipeline
* JWT Authentication

---

# Author

**Shivam Prajapati**

GitHub: https://github.com/shivam-js
