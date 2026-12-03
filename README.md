# School App — Go (Tutorial Sections 12 & 13)

A Go + MySQL student management system built around the two supplied tutorials:
relational CRUD/JOIN/FOREIGN KEY, SQL-injection-safe queries, bcrypt login, server-side
sessions, admin/staff roles, user management, JSON REST API, CSRF protection, login
rate limiting, idle session expiry, security headers, request-size limits and server timeouts.

## Requirements

- Go 1.22+
- XAMPP with MySQL/MariaDB running
- VS Code or another editor
- Git (for the public GitHub repository)

## 1. Create the database

1. Start **MySQL** in XAMPP.
2. Open phpMyAdmin (`http://localhost/phpmyadmin`).
3. Select the **SQL** tab.
4. Open `database.sql`, copy its contents into the SQL box and run it.
5. The script creates `db_school`, `majors`, `students` and `users`, plus four sample students.

> If you already have important data in `db_school`, back it up before running the script.
> This project script is designed for a fresh tutorial database.

## 2. Configure the database connection

The default connection matches a typical local XAMPP setup:

```text
root:@tcp(127.0.0.1:3306)/db_school?charset=utf8mb4&parseTime=true
```

If your MySQL username/password/port differs, set `DB_DSN` before running.

**Windows PowerShell:**

```powershell
$env:DB_DSN="root:YOUR_PASSWORD@tcp(127.0.0.1:3306)/db_school?charset=utf8mb4&parseTime=true"
```

Do not commit real credentials to GitHub.

## 3. Install dependencies

Open a terminal in this folder:

```bash
go mod tidy
```

## 4. Create the first admin account

The seed tool reads credentials from environment variables; it does not hard-code a known
default password.

**Windows PowerShell:**

```powershell
$env:ADMIN_USERNAME="admin"
$env:ADMIN_PASSWORD="Choose-A-Strong-Password"
go run ./cmd/seedadmin
```

Use a password of at least 12 characters. The password is stored as a bcrypt hash.
Run the seed command once. If the username already exists, it reports that and makes no change.

## 5. Run the application

```bash
go run .
```

Open [http://localhost:8080](http://localhost:8080) and sign in using the admin username
and password you just created.

## Features

- Dashboard lists students and their major names through an SQL `JOIN`.
- Create/edit student forms populate the major dropdown from MySQL.
- All SQL user values use `?` placeholders; there is no unsafe SQL-injection demo route.
- Admin can delete students and manage users.
- Staff can view, add and edit students but cannot delete or manage users.
- User passwords are hashed with bcrypt.
- Random server-side sessions use HttpOnly cookies and CSRF tokens.
- HTML state-changing forms include hidden CSRF tokens; API writes use `X-CSRF-Token`.
- Login is limited to five failed attempts per IP address per minute (429 + `Retry-After`).
- Idle sessions expire after 30 minutes.
- JSON API returns appropriate status codes and rejects unknown JSON fields.
- API request bodies are limited to 1 MB.
- Security headers and HTTP server timeouts are enabled.

## JSON API endpoints

| Method | Endpoint | Access |
|---|---|---|
| POST | `/api/login` | Public |
| GET | `/api/me` | Logged-in |
| POST | `/api/logout` | Logged-in + CSRF |
| GET | `/api/majors` | Logged-in |
| GET | `/api/students` | Logged-in |
| GET | `/api/students/{id}` | Logged-in |
| POST | `/api/students` | Logged-in + CSRF |
| PUT | `/api/students/{id}` | Logged-in + CSRF |
| DELETE | `/api/students/{id}` | Admin + CSRF |

The `/api-demo` page exercises the API from the browser.

### Example API flow (PowerShell)

```powershell
# Login and save the session cookie.
curl.exe -i -c cookies.txt -H "Content-Type: application/json" `
  -d '{"username":"admin","password":"YOUR_ADMIN_PASSWORD"}' `
  http://localhost:8080/api/login
```

Copy `csrf_token` from the JSON response, then:

```powershell
curl.exe -i -b cookies.txt -H "Content-Type: application/json" `
  -H "X-CSRF-Token: PASTE_TOKEN_HERE" `
  -d '{"nim":"2301010","name":"Rina Putri","major_id":2}' `
  http://localhost:8080/api/students
```

## Security / deployment notes

- For HTTPS deployment, set `SECURE_COOKIES=1` and terminate TLS at a trusted HTTPS server.
- Sessions and rate-limit counters are in memory as in the tutorial; restarting the server clears them.
- The rate limiter is per IP, so production systems should also consider per-account controls.
- The Content Security Policy retains `unsafe-inline` because the tutorial pages contain inline
  JavaScript. Moving scripts to separate files would allow a stricter policy.
- Use a dedicated least-privilege MySQL account instead of the XAMPP root account in production.

## Test checklist (Sections 12 & 13)

1. Without login, `/` redirects to `/login`.
2. Wrong username and wrong password show the same message.
3. Admin sees Users and Delete controls.
4. Add a staff user; duplicate username is rejected.
5. Staff can add/edit but gets 403 on `/users` and cannot delete.
6. Invalid NIM and invalid major are rejected.
7. `/delete?id=1` is not a delete action; only `POST /delete` is registered.
8. API without a session returns 401 JSON.
9. API write without CSRF token returns 403; with token succeeds.
10. Unknown JSON fields return 400; invalid student data returns 422.
11. Staff API delete returns 403; admin API delete returns 204.
12. Six failed logins trigger 429 on the blocked attempt.
13. An idle session expires after 30 minutes.
14. `/login` responses include the four security headers.
15. Oversized API request bodies return 413.

## GitHub submission

See `GITHUB_SUBMISSION.md` for the exact commands to create a **public** repository and push it.
