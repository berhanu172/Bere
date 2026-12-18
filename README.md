# EOTC Registration

## Backend (Go 1.22+)
    cd backend
    go run .
Runs on http://localhost:8080

Endpoints:
- POST /api/register
- GET  /api/members
- GET  /api/members/{id}
- GET  /api/health

## Frontend
Open frontend/index.html in a browser (or serve with `python3 -m http.server`).
The form posts to http://localhost:8080/api/register.
