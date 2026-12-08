# Canteen Menu - API Contract

**Base URL (Local):** `http://localhost:8080/api/menu`  
**CORS Policy:** Allows `http://localhost:5173` (React Frontend)

---



## Authentication

All **write** operations (POST, PUT, DELETE) and **image uploads** require a Bearer Token in the header:
`Authorization: Bearer <YOUR_JWT_TOKEN>`

- **Admin:** Full access. (Hardcoded via `.env`)
- **Student:** Read-only access to the menu. Can register an account.

---

## Data Models

### 1. Menu Item Object
```json
{
  "id": 1,
  "days": ["monday", "friday"],
  "meal": "breakfast",
  "name": "Pancakes",
  "type": "veg",
  "image_url": "/uploads/171234567.jpg"
}
Field Rules:

days: one or more of monday, tuesday, wednesday, thursday, friday, saturday, sunday.

meal: breakfast, lunch, dinner.

type: veg, non-veg.

image_url: Optional. Can be "" if no image.

2. Error Object
All error responses (400, 401, 404, 409, 500) return this shape:

json
{
  "error": "ERROR_CODE",
  "message": "Human readable message here"
}
Error Codes:

VALIDATION: Missing/invalid data (400).

UNAUTHORIZED: Missing or invalid token (401).

NOT_FOUND: Item does not exist (404).

DUPLICATE_ITEM: Same name and meal (409).

INTERNAL: Server error (500).

Endpoints
1. Register a Student (Public)
Creates a new student account. Password is hashed via Bcrypt.

Endpoint: POST /api/register
Headers: Content-Type: application/json

Request Body
json
{
  "full_name": "John Doe",
  "email": "john@student.com",
  "student_id": "STU-101",
  "password": "mypassword123"
}
Success Response (201 Created)
json
{
  "message": "Account created successfully",
  "email": "john@student.com"
}
2. Login (Public)
Authenticates a user (Admin or Student) and returns a JWT token.

Endpoint: POST /api/login
Headers: Content-Type: application/json

Request Body
json
{
  "email": "admin@canteen.com",
  "password": "admin123"
}
Success Response (200 OK)
json
{
  "message": "Login successful",
  "token": "eyJhbGciOiJIUzI1Ni...",
  "email": "admin@canteen.com",
  "role": "admin" 
}
(Note: role will be either "admin" or "student")

3. Get All Menu Items (Public)
Returns a list of all items. No token required.

Endpoint: GET /api/menu
Query Params (Optional): ?day=monday

Success Response (200 OK)
json
{
  "items": [
    {
      "id": 1,
      "days": ["monday", "friday"],
      "meal": "breakfast",
      "name": "Pancakes",
      "type": "veg",
      "image_url": ""
    }
  ]
}
4. Upload an Image (Admin Only)
Uploads a file and returns the URL to be used when creating a menu item.
Requires: Authorization: Bearer <TOKEN>
Headers: multipart/form-data (NOT JSON)

Endpoint: POST /api/upload
Form Field: image (The file)

Success Response (200 OK)
json
{
  "image_url": "/uploads/171234567.jpg"
}
5. Create a Menu Item (Admin Only)
Adds a new item to the menu.
Requires: Authorization: Bearer <TOKEN>
Headers: Content-Type: application/json

Endpoint: POST /api/menu

Request Body
json
{
  "days": ["monday", "friday"],
  "meal": "lunch",
  "name": "Paneer Tikka",
  "type": "veg",
  "image_url": "/uploads/171234567.jpg"
}
Success Response (201 Created)
Returns the newly created item (including the auto-generated id).

Error Responses
400 Bad Request (Invalid meal or days)
409 Conflict (Duplicate rule: same name and meal)

json
{
  "error": "DUPLICATE_ITEM",
  "message": "item already exists for this meal"
}
6. Update a Menu Item (Admin Only)
Updates an existing item.
Requires: Authorization: Bearer <TOKEN>
Headers: Content-Type: application/json

Endpoint: PUT /api/menu/{id}

Request Body
Same as Create.

Success Response (200 OK)
Returns the updated item.

7. Delete a Menu Item (Admin Only)
Deletes an item from the menu.
Requires: Authorization: Bearer <TOKEN>

Endpoint: DELETE /api/menu/{id}

Success Response (204 No Content)
The body is completely empty.


