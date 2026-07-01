# User CRUD REST API with Panic Recovery & Graceful Shutdown

A RESTful User Management API built using **Go (Golang)** and the **Gin Framework**. This project demonstrates CRUD operations, custom panic recovery middleware, and graceful server shutdown.

---

## Features

- Create, Read, Update, Delete (CRUD) operations
- RESTful API
- Custom Panic Recovery Middleware
- Graceful Shutdown
- JSON Request & Response
- Beginner-friendly Go project

---

## Tech Stack

- Go (Golang)
- Gin Framework
- net/http
- context
- os/signal

---

## Project Structure

```
user-api/
│── main.go
│── handlers.go
│── middleware.go
│── models.go
│── go.mod
│── README.md
```

---

## Installation

Clone the repository

```bash
git clone https://github.com/yourusername/user-api.git
cd user-api
```

Initialize Go Module

```bash
go mod init user-api
```

Install Dependencies

```bash
go get github.com/gin-gonic/gin
```

---

## Run the Project

```bash
go run .
```

Server starts at

```
http://localhost:8080
```

---

# API Endpoints

| Method | Endpoint | Description |
|---------|----------|-------------|
| GET | /users | Get all users |
| GET | /users/:id | Get user by ID |
| POST | /users | Create new user |
| PUT | /users/:id | Update user |
| DELETE | /users/:id | Delete user |

---

## Sample API Calls

### Get All Users

```http
GET /users
```

Response

```json
[
  {
    "id": 1,
    "name": "Sneha",
    "email": "sneha@gmail.com"
  },
  {
    "id": 2,
    "name": "Rahul",
    "email": "rahul@gmail.com"
  }
]
```

---

### Get User By ID

```http
GET /users/1
```

---

### Create User

```http
POST /users
Content-Type: application/json
```

```json
{
    "id":3,
    "name":"Aman",
    "email":"aman@gmail.com"
}
```

---

### Update User

```http
PUT /users/3
Content-Type: application/json
```

```json
{
    "name":"Aman Sharma",
    "email":"aman@gmail.com"
}
```

---

### Delete User

```http
DELETE /users/3
```

---

## Panic Recovery Middleware

The custom middleware prevents the application from crashing due to unexpected panics.

```go
func RecoveryMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        defer func() {
            if err := recover(); err != nil {
                c.JSON(http.StatusInternalServerError, gin.H{
                    "error": "Internal Server Error",
                })
                c.Abort()
            }
        }()

        c.Next()
    }
}
```

---

## Graceful Shutdown

The application listens for system interrupt signals and shuts down gracefully.

```go
quit := make(chan os.Signal, 1)
signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

<-quit

ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()

if err := server.Shutdown(ctx); err != nil {
    log.Fatal(err)
}
```

---

## Learning Outcomes

This project demonstrates

- REST API Development
- Gin Framework Routing
- CRUD Operations
- Middleware in Go
- Panic Recovery
- Graceful Shutdown
- JSON Handling
- HTTP Status Codes
- Clean Project Structure

---

## Future Improvements

- MySQL/PostgreSQL Integration
- MongoDB Support
- JWT Authentication
- Docker Support
- Unit Testing
- Logging Middleware
- Swagger Documentation

---

