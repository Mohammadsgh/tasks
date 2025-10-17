# 🧱 Tasks Service

This project is a **Task Management Service** built using **Hexagonal Architecture** (Ports and Adapters).  
It exposes a set of **RESFull APIs** for creating, retrieving, updating, and deleting tasks, and includes advanced features like caching, pagination, observability, and benchmarking.

---

## 🏗️ Architecture Overview

The project follows the **Hexagonal (Clean) Architecture** pattern, ensuring a clean separation between business logic and infrastructure layers.

### ✅ Benefits:
- High modularity and testability
- Easy maintenance and extension
- Clear separation of concerns

---

## 🌐 RESTful APIs

All endpoints are prefixed with `/api/v1/tasks`.

### **1️⃣ Create a Task**
**Endpoint:**
```
POST /api/v1/tasks
```

**Description:**  
Creates a new task.

**Request Example:**
```json
{
  "title": "Implement Redis Cache",
  "description": "Add caching layer for task retrieval",
  "assignee": "nima",
  "status": "pending"
}
```

---

### **2️⃣ Get All Tasks**
**Endpoint:**
```
GET /api/v1/tasks
```

**Description:**  
Retrieves all tasks with support for filtering and pagination.

**Query Parameters:**
| Parameter | Type | Description |
|------------|------|-------------|
| `status` | string | Filter by task status (`pending`, `done`) |
| `assignee` | string | Filter by assignee name |
| `page` | int | Page number (default: 1) |
| `limit` | int | Number of tasks per page (default: 10) |

**Example:**
```
GET /api/v1/tasks?status=pending&assignee=John&page=1&limit=5
```

---

### **3️⃣ Delete a Task**
**Endpoint:**
```
DELETE /api/v1/tasks/{id}
```

**Description:**  
Deletes a task by its unique ID.

**Example:**
```
DELETE /api/v1/tasks/1
```

---

### **4️⃣ Update a Task**
**Endpoint:**
```
PUT /api/v1/tasks/{id}
```

**Description:**  
Updates a task by its unique ID.

**Example Request:**
```json
{
  "title": "Update Redis Caching Layer",
  "status": "done"
}
```

---

## 📘 API Documentation (Swagger)

- **Swagger Files Path:**
  ```
  ./docs
  ```

- **Swagger UI:**  
  Visit:
  ```
  http://localhost:8080/swagger/index.html
  ```

---

## ⚙️ Features

✅ **Hexagonal Architecture**  
✅ **RESTful APIs**  
✅ **Unit Tests & Integration Tests**  
✅ **Docker Multi-Stage Build**  
✅ **Observability & pprof Integration**  
✅ **Cache-Aside Pattern with Redis**  
✅ **Pagination & Filtering**  
✅ **Benchmark Tests**

---

## 🐳 Docker Support

The project includes both `Dockerfile` (multi-stage build) and `docker-compose.yml`.

### **Run the Project**
```bash
docker compose up
```

That’s it — all dependencies (database, cache, and app) will start automatically.

---

## 🧩 Observability (pprof Results)

The project integrates **pprof** for performance profiling.

### **CPU Profile**
![CPU Profile](./Screenshot%20from%202025-10-17%2022-57-31.png)

---

### **Memory Profile**
![Memory Profile](./Screenshot%20from%202025-10-17%2022-59-22.png)

---

## 🧪 Benchmark Results

The benchmarking tests were implemented to measure service performance, cache efficiency, and memory usage.

Example benchmark run:
```bash
go test -bench=. -benchmem ./...
```

---

## 🧑‍💻 Author

**Mohammad Sabbagh**  
Task Management Service — Built with ❤️ using Go and Hexagonal Architecture.

---
