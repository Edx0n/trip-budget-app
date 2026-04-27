# Trip Budget

![badge0](https://img.shields.io/badge/Go-1.22-00ADD8?logo=go&logoColor=white)
![badge1](https://img.shields.io/badge/Echo-4-007D9C)

## Overview
A group trip budget manager designed to track expenses, manage members, and calculate debt settlements between travelers.

## Features
- Manage trip members
- Track expenses by category and payer
- Automatic debt settlement calculations
- RESTful API for integration

## Tech Stack
- Go 1.22
- Echo Framework

## Getting Started
### Prerequisites
- Go 1.22 installed

### Installation
1. Clone the repository
2. cd into `backend/`
3. `go mod download`

### Run
`go run main.go`

## Project Structure
- `main.go`: Entry point
- `internal/handlers/`: HTTP request handlers
- `internal/services/`: Business logic
- `internal/models/`: Data structures
- `internal/store/`: In-memory storage

## Available Scripts
- `go run main.go`: Start the API server

## License
MIT

## Author
Built by [@Edx0n](https://github.com/Edx0n)