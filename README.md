# To-Do List API in Golang

A lightweight, production-minded REST API for managing a single to-do list, implemented in **Golang** using the **Huma web framework**.  
This project was completed as a technical assessment and focuses on correctness, clarity, and safe concurrent data mutation.

## Overview

The API supports basic CRUD operations for tasks:

- Create a new task
- Retrieve all tasks
- Update task completion state
- Delete a task

Although intentionally simple in scope, the implementation follows good backend practices such as **thread-safe state mutation**, **clear API contracts**, and **explicit trade-off documentation**.

## Technology & Design Decisions

### Language
- **Go (Golang)**: chosen for its strong concurrency model, performance, and simplicity for backend services.

### Web Framework
- **[Huma](https://github.com/danielgtaylor/huma)**
  - Strongly typed request/response schemas
  - Automatic OpenAPI (Swagger) generation
  - Minimal boilerplate with explicit API contracts

### Data Persistence and Storage Model
- Local JSON file (`data.json`)
- Tasks are stored as a **hash map keyed by task ID**, rather than a slice/array.

**Rationale:**
- O(1) lookup, update, and deletion
- Avoids iteration over collections for common mutations
- Clearer semantics when treating tasks as uniquely identifiable resources

This approach is suitable for the scale of the assessment while keeping the design extensible.

## Concurrency & Data Safety

- A **mutex (`sync.Mutex`)** is used to guard all read/write access to:
  - In-memory task state
  - JSON file persistence
- This ensures:
  - Safe handling of **concurrent HTTP requests**
  - No race conditions during file I/O
  - Deterministic state updates

This design mirrors patterns commonly used when replacing file storage with a database-backed repository.

## 📂 Project Structure
```
.
├── README.md
├── config
│   └── config.go
├── data.json
├── db
│   └── db.go
├── go.mod
├── go.sum
├── main.go
├── model
│   ├── cli.go
│   ├── response.go
│   └── task.go
└── router
    ├── base.go
    └── task.go
```

## 🚀 Running the Application

### Steps

```bash
git clone https://github.com/zyqhpz/go-todo-list.git
cd go-todo-list
go mod tidy
go run main.go
```

The server will start on http://localhost:8888 by default.

Run with argument to specify the port. For example:
```bash
go run main.go --port 8080
```

## 📘 API Documentation (Swagger / OpenAPI)

Huma automatically generates interactive API documentation.

Swagger UI:
```
http://localhost:8888/docs
```

This allows:
- Endpoint discovery
- Schema inspection
- Manual testing without external tools like Postman/**Insomnia**

##  🔗 API Endpoints

### Create Task

The new created task will had is_completed by default.

POST `/tasks`

```json
{
  "title": "Buy groceries",
}
```

```bash
curl -X POST http://localhost:8888/tasks \
  -H "Content-Type: application/json" \
  -d '{"title":"Buy groceries"}'
```

### Retrieve All Tasks

GET `/tasks`

```bash
curl http://localhost:8888/tasks
```

We can also filter by the completion status.

```bash
curl 'http://localhost:8888/tasks?is_completed=true'
```

### Retrieve Task By Id

GET `/tasks/{id}`

```bash
curl http://localhost:8888/tasks/id
```

### Update Task

We can update the task's title or completion status.

PUT `/tasks`

```json
{
  "title": "Buy meat",
  "is_completed": true
}
```

`title` and `is_completed` are not required to be present at the same time.

```bash
curl -X PUT http://localhost:8888/tasks/{id} \
  -H "Content-Type: application/json" \
  -d '{"is_completed":true}'
```

### Delete Task

DELETE `/tasks/{id}`

```bash
curl -X DELETE http://localhost:8888/tasks/{id}
```

## 💾 Persistence Details
- Task data is:
  - Loaded into memory on startup
  - Persisted to data.json on every mutation
- File format example:
    ```json
    {
        "1": {
            "id": 1,
            "title": "Buy groceries",
            "is_completed": false,
            "created_at": "2025-12-18T11:11:16+08:00",
            "updated_at": "2025-12-18T11:11:16+08:00",
            "deleted_at": "2025-12-18T11:12:38+08:00"
        },
    }
    ```
This mirrors a simple key-value store pattern and keeps serialization logic explicit and debuggable.