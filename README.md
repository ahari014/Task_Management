
# Task Management API

## Project Description

This project is a Task Management REST API developed using Golang.

It allows users to create, retrieve, update, and delete tasks.

## Technologies Used

- Golang
- REST API
- HTTP
- JSON
- Go Testing Package
- Mutex for thread safety

## Features

1. Create a new task.
2. Retrieve all tasks.
3. Update task status.
4. Delete a task.
5. Validate user inputs.
6. Handle invalid requests.
7. Protect shared data using mutex.

## API Endpoints

### 1. Create Task

POST /tasks

Request Body:

{
  "title": "Learn Golang"
}

Expected Status: 201 Created

### 2. Get All Tasks

GET /tasks

Expected Status: 200 OK

### 3. Update Task Status

PATCH /tasks/1/status

Request Body:

{
  "status": "completed"
}

Expected Status: 200 OK

Supported statuses:
- pending
- in_progress
- completed

### 4. Delete Task

DELETE /tasks/1

Expected Status: 200 OK

## HTTP Status Codes

- 200: Successful operation
- 201: Task created successfully
- 400: Invalid request
- 404: Task not found
- 405: Method not allowed

## How to Run

1. Clone the repository.
2. Open the project folder.
3. Run the following command:

go mod tidy

4. Start the application:

go run main.go

The server runs on port 8080.

## How to Run Tests

Execute:

go test -v

## Project Structure

task-management-api/
    main.go
    main_test.go
    go.mod
    README.md
