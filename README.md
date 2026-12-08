# 🍱 Canteen Menu App

A full-stack web application for a school canteen. Students and parents can view the weekly breakfast, lunch, and dinner menus. The canteen manager (Admin) can securely log in to add, edit, or delete items (with images) directly from the UI.

## 🛠️ Tech Stack

- **Frontend:** React + Vite (CSS)
- **Backend:** Go (Standard Library + `chi` router)
- **Database:** PostgreSQL 16+ (using `pgx` driver)
- **Auth:** JWT (JSON Web Tokens) + Bcrypt Password Hashing
- **Architecture:** Monorepo (Frontend and Backend in one repository)

## 📂 Project Structure

```text
canteen-menu/
├── README.md               # This file
├── docs/
│   └── API.md              # API Contract (endpoints, JSON shapes, error codes)
├── frontend/               # React + Vite frontend app
└── backend/                # Go + PostgreSQL REST API
    ├── cmd/server/         # Entry point (main.go)
    ├── internal/           # Private application code (domain, repo, handlers)
    ├── migrations/         # SQL schema files
    └── uploads/            # (Generated) Local folder for uploaded images
🚀 How to Run Locally
You need Go (1.22+), Node.js (18+), and PostgreSQL installed.

1. Database Setup
Open your terminal (PowerShell or Bash) and run:

bash
# Create the development and test databases
createdb -U postgres canteen
createdb -U postgres canteen_test
(You will be prompted for your postgres password).

2. Backend Setup (Go)
Open a terminal and go to the backend folder:

bash
cd backend
Create a .env file in the backend/ folder with the following variables:

env
PORT=8080
DATABASE_URL=postgres://postgres:YOUR_PASSWORD@localhost:5432/canteen?sslmode=disable
FRONTEND_ORIGIN=http://localhost:5173
JWT_SECRET=super_secret_canteen_key
ADMIN_EMAIL=admin@canteen.com
ADMIN_PASSWORD=admin123
Run the server (This will auto-apply the migration SQL on startup):

bash
go run ./cmd/server
The API is now running at http://localhost:8080.

3. Frontend Setup (React)
Open a second terminal and go to the frontend folder:

bash
cd frontend
npm install
npm run dev
The app is now running at http://localhost:5173.

🔐 Authentication & Roles
Student (Public): Anyone can view the menu (GET /api/menu). Students can create an account using the /api/register endpoint.

Admin (Protected): Only the Admin can Add, Edit, Delete, or Upload Images.

Default Admin Credentials: Email: admin@canteen.com | Password: admin123 (Configured via .env).

When logged in, the backend returns a JWT Token. The frontend must save this token and send it in the Authorization: Bearer <token> header for all write operations.

🧪 Running Backend Tests
To run the automated tests (including the 409 Duplicate logic and Role protection), go to the backend/ folder:

bash
# Run all handler and domain tests
go test ./...

# Run integration tests against the real database (Windows)
$env:TEST_DATABASE_URL = "postgres://postgres:YOUR_PASSWORD@localhost:5432/canteen_test?sslmode=disable"
go test ./internal/repo/postgres/ -v