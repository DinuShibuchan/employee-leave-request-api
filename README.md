# Employee Leave Request Management API (Go + Gin)

A RESTful backend API built with **Go** and **Gin** for managing employee leave requests using an in-memory slice store.

## Project Structure

- `main.go` – Application entry point; initializes the in-memory store, configures routes, and starts the HTTP server on `:8080`.
- `models/leave_request.go` – Request/response structs (`CreateLeaveRequestInput`, `LeaveRequest`, `ErrorResponse`) and status constants/helpers.
- `storage/memory.go` – Thread-safe in-memory slice storage (`LeaveStore`) protected by `sync.RWMutex`.
- `handlers/leave_handler.go` – Gin handler functions implementing JSON binding, struct tag validation, business-rule validation, and error responses.
- `handlers/leave_handler_test.go` – Automated HTTP tests covering all endpoints and validation edge cases.
- `routes/routes.go` – Route registration under `/leave-requests`.
- `postman_collection.json` – Postman v2.1 collection covering all valid and error scenarios.

## API Endpoints

| Method | Endpoint | Description | Success Status |
| :--- | :--- | :--- | :--- |
| `POST` | `/leave-requests` | Submit a new leave request (`Pending` initial status) | `201 Created` |
| `GET` | `/leave-requests` | Retrieve all submitted leave requests | `200 OK` |
| `GET` | `/leave-requests/:id` | Retrieve a specific leave request by ID | `200 OK` / `404 Not Found` |
| `GET` | `/leave-requests/status/:status` | Filter leave requests by status (`Pending`, `Approved`, `Rejected`, `Cancelled`) | `200 OK` / `400 Bad Request` |

### Sample `POST /leave-requests` Payload

```json
{
  "employee_id": "EMP-101",
  "employee_name": "Aarav Sharma",
  "employee_email": "aarav.sharma@company.com",
  "department": "Engineering",
  "leave_type": "Annual",
  "start_date": "2026-12-10",
  "end_date": "2026-12-12",
  "reason": "Family vacation out of town"
}
```

## Implementation Explanation: Binding & Validation

1. **JSON Request Binding (`ShouldBindJSON`)**:
   - The `CreateLeaveRequest` handler binds incoming JSON payloads into `models.CreateLeaveRequestInput` using Gin's `c.ShouldBindJSON(&input)`.
   - Unlike `BindJSON`, `ShouldBindJSON` does not automatically write a `400` response or abort the context with a generic message; instead, it returns the error so the handler can format structured, field-level JSON error details.

2. **Struct Tag Validation (`validator/v10`)**:
   - Required fields use `binding:"required"` (`employee_id`, `employee_name`, `employee_email`, `department`, `leave_type`, `start_date`, `end_date`, `reason`).
   - Email format is enforced with `email`.
   - String length constraints use `min` and `max`.
   - Allowed leave types are enforced via `oneof=Annual Sick Casual Maternity Paternity Unpaid`.
   - Date format (`YYYY-MM-DD`) is enforced via `datetime=2006-01-02`.
   - `formatBindingErrors()` inspects `validator.ValidationErrors` and maps each failed field to a readable message.

3. **Additional Business-Rule Validation**:
   - `validateBusinessRules()` trims whitespace from text fields and re-checks minimum non-whitespace lengths so blank/space-only strings are rejected.
   - It parses `start_date` and `end_date` to verify:
     - `start_date` is not in the past.
     - `end_date` is on or after `start_date`.
   - On success, `total_days` is computed, a UUID is generated via `github.com/google/uuid`, `status` is initialized to `"Pending"`, and the record is appended to the in-memory slice.

4. **Path Parameter Validation**:
   - `GET /leave-requests/status/:status` validates `:status` case-insensitively via `models.NormalizeStatus()` and returns `400 Bad Request` for unsupported statuses.

## Running Locally & Testing

```powershell
# Run automated tests
go test -v ./...

# Run the server (defaults to port 8080)
go run .

# Or specify a custom port if 8080 is in use
$env:PORT="8081"; go run .
```

Import `postman_collection.json` into Postman and run the collection against `http://localhost:8080` (or `http://localhost:8081` if using a custom `PORT`).

## Output Screenshots

All Postman API test screenshots and Go unit test output screenshots are stored in the `Output/` folder:

### Postman API Scenarios
| # | Scenario | Status | Screenshot |
| :--- | :--- | :--- | :--- |
| 1 | `POST /leave-requests` – Submit valid leave request | `201 Created` | [01_post_submit_leave_request_valid.png](Output/01_post_submit_leave_request_valid.png) |
| 2 | `POST /leave-requests` – Missing required fields | `400 Bad Request` | [02_post_missing_required_fields.png](Output/02_post_missing_required_fields.png) |
| 3 | `POST /leave-requests` – Invalid leave type | `400 Bad Request` | [03_post_invalid_leave_type.png](Output/03_post_invalid_leave_type.png) |
| 4 | `POST /leave-requests` – Invalid date range (`end_date` before `start_date`) | `400 Bad Request` | [04_post_invalid_date_range.png](Output/04_post_invalid_date_range.png) |
| 5 | `POST /leave-requests` – Invalid date format | `400 Bad Request` | [05_post_invalid_date_format.png](Output/05_post_invalid_date_format.png) |
| 6 | `GET /leave-requests` – Retrieve all leave requests | `200 OK` | [06_get_all_leave_requests.png](Output/06_get_all_leave_requests.png) |
| 7 | `GET /leave-requests/:id` – Retrieve leave request by valid ID | `200 OK` | [07_get_leave_request_by_id_valid.png](Output/07_get_leave_request_by_id_valid.png) |
| 8 | `GET /leave-requests/:id` – Non-existent ID | `404 Not Found` | [08_get_leave_request_by_id_not_found.png](Output/08_get_leave_request_by_id_not_found.png) |
| 9 | `GET /leave-requests/status/:status` – Filter by `Pending` | `200 OK` | [09_get_leave_requests_by_status_pending.png](Output/09_get_leave_requests_by_status_pending.png) |
| 10 | `GET /leave-requests/status/:status` – Invalid status | `400 Bad Request` | [10_get_leave_requests_by_status_invalid.png](Output/10_get_leave_requests_by_status_invalid.png) |

### Automated Go Unit Tests
- [go_test_results_1.png](Output/go_test_results_1.png) — `TestCreateLeaveRequest_Success` and `TestCreateLeaveRequest_ValidationErrors`
- [go_test_results_2.png](Output/go_test_results_2.png) — `TestGetAllLeaveRequests`, `TestGetLeaveRequestByID`, and `TestGetLeaveRequestsByStatus`
