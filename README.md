🍱 Canteen Menu App
A full-stack web application for a school canteen. Parents can view this
week's lunch menu, and the canteen manager can add, edit, or delete
items directly from the UI without calling the office.


🛠️ Tech Stack
- Frontend: React + Vite (CSS)
- Backend: Go (Standard Library + chi router)
- Database: PostgreSQL 16+ (using pgx driver)
- Architecture: Monorepo (Frontend and Backend in one repository)


📂 Project Structure
canteen-menu/
├── README.md               # This file
├── docs/
│   └── API.md              # API Contract (endpoints, JSON shapes, error codes)
├── frontend/               # React + Vite frontend app
└── backend/                # Go + PostgreSQL REST API
    ├── cmd/server/         # Entry point (main.go)
    ├── internal/           # Private application code (domain, repo, handlers)
    └── migrations/         # SQL schema files


🚀 How to Run Locally
You need Go (1.22+), Node.js (18+), and PostgreSQL
installed.

1. Database Setup
Open your terminal (PowerShell or Bash) and run:
# Create the development and test databases
createdb -U postgres canteen
createdb -U postgres canteen_test
(You will be prompted for your postgres password.)

2. Backend Setup (Go)
Open a terminal and go to the backend folder:
cd backend

# Set the database URL (Replace YOUR_PASSWORD with your actual postgres password)
$env:DATABASE_URL = "postgres://postgres:YOUR_PASSWORD@localhost:5432/canteen?sslmode=disable"
$env:PORT = "8080"
$env:FRONTEND_ORIGIN = "http://localhost:5173,http://192.168.3.248:5173"

# Run the server (This will auto-apply the migration SQL on startup)
go run ./cmd/server
The API is now running at http://localhost:8080/api/menu.
3. Frontend Setup (React)
Open a second terminal and go to the frontend folder:
cd frontend

# Install dependencies
npm install

# Start the Vite development server
npm run dev
The app is now running at http://localhost:5173.
🧪 Running Backend Tests
To run the automated tests (including the 409 Duplicate logic), go to
the backend/ folder:


# Run all handler tests
go test ./...

# Run integration tests against the real database (Windows)
$env:TEST_DATABASE_URL = "postgres://postgres:YOUR_PASSWORD@localhost:5432/canteen_test?sslmode=disable"
go test ./internal/repo/postgres/ -v


📖 API Documentation
For details on all endpoints (GET, POST, PUT, DELETE), expected JSON
request bodies, and error codes (like 409 Conflict for duplicates),
please read the [**API Contract**](docs/API.md).


✨ Features Implemented
- ☑ View weekly menu (7 columns/cards)
- ☑ Add new menu item
- ☑ Edit existing menu item
- ☑ Delete menu item
- ☑ VEG / NON-VEG badges
- ☑ Stretch Goal: Duplicate item on the same day is blocked with
  HTTP 409 Conflict
- ☑ Stretch Goal: "Today" filter (frontend)
