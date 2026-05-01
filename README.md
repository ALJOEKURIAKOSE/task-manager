# 🚀 Task Management API (Golang)

A clean, testable REST API for managing tasks, built using **Golang** with a focus on **Domain-Driven Design (DDD)** and **Test-Driven Development (TDD)**.

---

## 📌 Overview

This project implements a task management backend supporting full CRUD operations with proper validation, error handling, and layered architecture.

---

## ✨ Features

- ✅ Create, Update, Delete, Retrieve Tasks
- ✅ Pagination & filtering by status
- ✅ Sorting by due date
- ✅ Input validation (required fields, future dates)
- ✅ Proper HTTP status codes (400, 404, etc.)
- ✅ In-memory data storage
- ✅ Clean architecture (DDD)
- ✅ Fully tested (unit + integration)

---

## 🧱 Architecture (DDD)

The project is structured into clearly separated layers:

cmd/ # Entry point
internal/
domain/ # Entities + domain errors
repository/ # Data persistence (in-memory)
service/ # Business logic
handler/ # HTTP layer
tests/ # Unit + integration tests

---

## 🧠 Design Principles

- **Separation of Concerns**: Each layer has a single responsibility
- **Dependency Injection**: Interfaces used for testability
- **Error Handling**: Sentinel errors with `errors.Is()`
- **Testability**: Mock-based unit tests + integration tests

---

## ⚙️ Setup & Run

### 1. Install dependencies

go mod tidy 2. Run the server
go run cmd/main.go

Server starts at:
http://localhost:8080

### 🧪 Running Tests

Run all tests
go test ./...
Run with coverage
go test -cover ./...

### 📡 API Endpoints

🔹 Create Task
POST /tasks
🔹 Get Task
GET /tasks/{id}
🔹 Update Task
PUT /tasks/{id}
🔹 Delete Task
DELETE /tasks/{id}
🔹 List Tasks
GET /tasks?status=PENDING&page=1&limit=10

📦 Example Request
{
"title": "Finish assignment",
"description": "Complete backend task",
"due_date": "2026-12-01T00:00:00Z"
}

### 📄 Task Model

{
"id": "string",
"title": "string",
"description": "string",
"status": "PENDING | IN_PROGRESS | DONE",
"due_date": "RFC3339 timestamp"
}

### ⚠️ Error Handling

Scenario Status Code
Invalid input 400
Task not found 404
Success 200 / 201 / 204

### 🧪 Testing Strategy

Unit Tests
Service layer (mock repository)
Handler layer (mock service)
Integration Tests
Full API flow
Error scenarios (400, 404)
