# Reimbursement System

A full-stack reimbursement management system with a Go (Fiber) backend and a SvelteKit frontend.

## Tech Stack

- **Backend**: Go with the Fiber web framework
- **Database**: SQLite
- **ORM**: GORM
- **Authentication**: JWT-based authentication
- **Frontend**: SvelteKit
- **Styling**: Tailwind CSS

## Features

- **User Management**: User registration and login.
- **Role-Based Access Control**: Different roles for users (e.g., admin).
- **Claim Management**: Create, view, and manage reimbursement claims.
- **Vendor Management**: Manage vendors for payments.

## Getting Started

### Prerequisites

- Go 1.18+
- Node.js 20+

### Setup

1.  **Clone the repository**

2.  **Backend Setup**:
    ```bash
    cd backend
    go mod tidy
    export JWT_SECRET="your-super-secret-key"
    go run main.go
    ```
    The backend will be running on `http://localhost:3000`.

3.  **Frontend Setup**:
    ```bash
    cd frontend
    npm install
    npm run dev
    ```
    The frontend will be running on `http://localhost:5173`.

## Project Structure

- `backend`: Go backend application
  - `main.go`: Application entry point
  - `internal`: Internal packages
    - `api`: API handlers
    - `auth`: Authentication logic
    - `database`: Database initialization and migrations
    - `middleware`: HTTP middleware
    - `models`: GORM data models
    - `storage`: File storage logic
- `frontend`: SvelteKit frontend application
  - `src`: Frontend source code
    - `routes`: SvelteKit routes
    - `lib`: Library files
- `scripts`: Various utility scripts

## Contributing

Please ensure that your code is formatted and that you follow the existing code style.