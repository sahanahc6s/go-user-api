1. Go User API

A simple RESTful backend service built with Go to manage users and dynamically calculate age from date of birth.
This project demonstrates clean backend architecture, database integration using SQLC, and REST API development using GoFiber.

2. Tech Stack

-> Go (Golang)
-> GoFiber – Web framework
-> PostgreSQL – Database
-> SQLC – Type-safe SQL query generation
-> pgx – PostgreSQL driver
-> Zap – Structured logging
-> go-playground/validator – Request validation

3. Database Schema

*users*

| Column | Type | Description |
|------|------|------------|
| id | SERIAL | Primary key |
| name | TEXT | User name |
| dob | DATE | Date of birth |

Age is not stored in the database.
It is calculated dynamically using Go’s time package.

4. Setup and run:

-> Create a PostgreSQL database.
-> Run the SQL migration to create the users table.
-> Set the DATABASE_URL environment variable with database credentials.
-> Run go mod tidy.
-> Start the server using go run cmd/server/main.go.

The server runs on http://localhost:3000.

6. API endpoints:

-> POST /users to create a user.
-> GET /users/{id} to fetch a user with calculated age.
-> GET /users to list all users.
-> PUT /users/{id} to update user details.
-> DELETE /users/{id} to delete a user.


7. Testing

All endpoints were tested using Thunder Client in VS Code:

-> Verified CRUD operations
-> Verified dynamic age calculation
-> Verified database persistence

8. Notes

-> Clean separation of concerns using handler → service → repository
-> SQLC ensures compile-time safety for database queries
-> Request logging includes request ID and duration
-> Environment variables are used for configuration

#Author
Sahana HC