# school-app (simple version)

A small student management app in Go. You log in as admin or staff, manage students, and call the same data through a JSON API.

This version keeps the code short and plain. It follows Session 12 (Relational CRUD and User Management) and adds a basic JSON API from Session 13 by Agus Budi Raharjo.

## What it does

- Add, edit, and delete students. Each student links to a major through a foreign key, and a JOIN shows the major name.
- Log in with a password. The database stores a bcrypt hash, and the server remembers you with a session cookie.
- Two roles: admin and staff. Staff can view, add, and edit. Admins can also delete students and add users.
- Show friendly messages for a duplicate username or an unknown major.
- Offer a JSON API under `/api/students`.

## What you need

- Go 1.22 or newer
- XAMPP with MySQL

## Setup

1. Start **MySQL** in the XAMPP Control Panel.
2. Open phpMyAdmin, choose the **Import** tab, select `schema.sql`, and click **Go**.
3. Open a terminal in this folder and download the packages:
   ```
   go mod tidy
   ```
4. Start the server:
   ```
   go run .
   ```
5. Open <http://localhost:8080> and log in with `admin` and `admin123`.

The first start creates the admin account when the `users` table is empty.

## Files

| File | Job |
|------|-----|
| `main.go` | Types, database connection, routes |
| `auth.go` | Login, logout, sessions, role checks |
| `students.go` | Student pages and database queries |
| `users.go` | The admin page that adds users |
| `api.go` | JSON API |
| `schema.sql` | Database and sample data |
| `templates/` | HTML pages |

## JSON API

Log in first. Use Command Prompt on Windows, because PowerShell changes the quotes.

```
curl -i -c cookies.txt -d "{\"username\":\"admin\",\"password\":\"admin123\"}" http://localhost:8080/api/login
curl -b cookies.txt http://localhost:8080/api/students
curl -i -b cookies.txt -d "{\"nim\":\"2301009\",\"name\":\"Rina\",\"major_id\":2}" http://localhost:8080/api/students
curl -i -b cookies.txt -X DELETE http://localhost:8080/api/students/5
```

| Request | Success | Errors |
|---------|---------|--------|
| `POST /api/login` | 200 | 400, 401 |
| `GET /api/students` | 200 | 401 |
| `GET /api/students/{id}` | 200 | 400, 401, 404 |
| `POST /api/students` | 201 | 400, 401, 422 |
| `PUT /api/students/{id}` | 200 | 400, 401, 404, 422 |
| `DELETE /api/students/{id}` | 204 | 400, 401, 403, 404 |

- 401 means nobody is logged in.
- 403 means the user is logged in but lacks the role.
- 422 means the JSON is valid and the data is wrong, such as a NIM with letters.

## This version skips these parts to stay easy to read:

The first `school-app.zip` has the hardened version. This one skips these parts to stay easy to read:

- CSRF tokens
- A login rate limit
- Session timeout
- Security headers and request size limits

Do not put this version on a public server. Sessions live in memory, so a restart logs everyone out. Change the `admin123` password before you share the repo.

## Change the database settings

The connection string sits in `main.go`, in the `sql.Open` line. It assumes user `root`, no password, port 3306. Edit that line if your MySQL differs.
