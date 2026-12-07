# Canteen Menu - API Contract

**Base URL (Local):** `http://localhost:8080/api/menu`  
**CORS Policy:** Allows `http://localhost:5173` (React Frontend)

---

## Data Models

### 1. Menu Item Object
```json
{
  "id": 1,
  "day": "monday",
  "name": "Paneer Tikka",
  "type": "veg"
}
Field Rules:

id: Auto-generated integer.

day: Must be lowercase. Valid values: monday, tuesday, wednesday, thursday, friday, saturday, sunday.

name: String, 1 to 80 characters.

type: Must be lowercase. Valid values: veg, non-veg.

### 2. Error Object
All error responses (400, 404, 409, 500) return this exact JSON shape:

json
{
  "error": "ERROR_CODE",
  "message": "Human readable message here"
}
Error Codes:

VALIDATION: Missing or invalid data (HTTP 400).

NOT_FOUND: Item does not exist (HTTP 404).

DUPLICATE_ITEM: The exact same item name already exists on that specific day (HTTP 409).

INTERNAL: Server error (HTTP 500).

Endpoints
1. Get All Menu Items
Returns a list of all items. Can be filtered by day.

Endpoint: GET /api/menu
Query Params (Optional): ?day=monday

Success Response (200 OK)
Note: If the database is empty, it returns an empty array [], never null.

json
{
  "items": [
    {
      "id": 1,
      "day": "monday",
      "name": "Paneer Tikka",
      "type": "veg"
    }
  ]
}
Error Response (400 Bad Request)
If an invalid day is passed (e.g., ?day=funday).

json
{
  "error": "VALIDATION",
  "message": "invalid day"
}
2. Create a Menu Item
Adds a new item to the menu.

Endpoint: POST /api/menu
Headers: Content-Type: application/json

Request Body
json
{
  "day": "monday",
  "name": "Paneer Tikka",
  "type": "veg"
}
Success Response (201 Created)
Returns the newly created item (including the auto-generated id).

json
{
  "id": 1,
  "day": "monday",
  "name": "Paneer Tikka",
  "type": "veg"
}
Error Responses
400 Bad Request (Missing fields or invalid values):

json
{
  "error": "VALIDATION",
  "message": "type must be veg or non-veg"
}
409 Conflict (Duplicate rule: same name on same day):

json
{
  "error": "DUPLICATE_ITEM",
  "message": "item already exists on this day"
}
3. Update a Menu Item
Updates an existing item.

Endpoint: PUT /api/menu/{id}
Headers: Content-Type: application/json

Request Body
json
{
  "day": "monday",
  "name": "Dal Tadka",
  "type": "veg"
}
Success Response (200 OK)
Returns the updated item.

json
{
  "id": 1,
  "day": "monday",
  "name": "Dal Tadka",
  "type": "veg"
}
Error Responses
400 Bad Request (Invalid ID or invalid body):

json
{
  "error": "VALIDATION",
  "message": "invalid id"
}
404 Not Found (ID does not exist):

json
{
  "error": "NOT_FOUND",
  "message": "menu item not found"
}
409 Conflict (Renaming an item to a name that already exists on that day):

json
{
  "error": "DUPLICATE_ITEM",
  "message": "item already exists on this day"
}
4. Delete a Menu Item
Deletes an item from the menu.

Endpoint: DELETE /api/menu/{id}

Success Response (204 No Content)
The body is completely empty. (Do not attempt to parse JSON from this response).

Error Response
404 Not Found (ID does not exist):

json
{
  "error": "NOT_FOUND",
  "message": "menu item not found"
}
text

---


